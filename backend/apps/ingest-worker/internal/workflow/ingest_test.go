package workflow_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"

	"github.com/cinema/contracts"
	"github.com/cinema/ingest-worker/internal/activities"
	"github.com/cinema/ingest-worker/internal/workflow"
)

const testSubmissionID = "11111111-1111-1111-1111-111111111111"
const testTxID = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMN012"

// newEnv registers fallback stubs for every activity the workflow uses.
// Individual tests override specific expectations via env.OnActivity.
// Stub signatures must match the real activities — the Temporal test
// harness routes by function type, not by name.
func newEnv(t *testing.T) *testsuite.TestWorkflowEnvironment {
	t.Helper()
	var ts testsuite.WorkflowTestSuite
	env := ts.NewTestWorkflowEnvironment()

	// Status activities
	env.RegisterActivityWithOptions(
		func(context.Context, string, string) error { return nil },
		stubOpts("SetStatus"),
	)
	env.RegisterActivityWithOptions(
		func(context.Context, string, string) error { return nil },
		stubOpts("MarkInvalidMedia"),
	)
	env.RegisterActivityWithOptions(
		func(context.Context, string, string) error { return nil },
		stubOpts("MarkFailed"),
	)
	env.RegisterActivityWithOptions(
		func(context.Context, string, string) error { return nil },
		stubOpts("MarkRejected"),
	)

	// Phase 2a
	env.RegisterActivityWithOptions(
		func(context.Context, string, string) (activities.DownloadResult, error) {
			return activities.DownloadResult{Bucket: "cinema-staging", StorageKey: "masters/k"}, nil
		},
		stubOpts("DownloadMaster"),
	)
	env.RegisterActivityWithOptions(
		func(context.Context, string, string, string) (activities.ProbeResult, error) {
			return activities.ProbeResult{HasVideo: true, Width: 1920, Height: 1080, DurationSec: 10}, nil
		},
		stubOpts("Probe"),
	)
	env.RegisterActivityWithOptions(
		func(context.Context, string, string, string, activities.ProbeResult) (activities.PreviewResult, error) {
			return activities.PreviewResult{}, nil
		},
		stubOpts("GeneratePreview"),
	)

	// Phase 2b
	env.RegisterActivityWithOptions(
		func(context.Context, string, string, string, activities.RenditionInput) (activities.RenditionResult, error) {
			return activities.RenditionResult{Label: "stub"}, nil
		},
		stubOpts("TranscodeRendition"),
	)
	env.RegisterActivityWithOptions(
		func(context.Context, string, activities.MasterPlaylistInput) (activities.MasterPlaylistResult, error) {
			return activities.MasterPlaylistResult{}, nil
		},
		stubOpts("GenerateMasterPlaylist"),
	)
	env.RegisterActivityWithOptions(
		func(context.Context, string, string, string, activities.ProbeResult) (activities.ThumbnailsResult, error) {
			return activities.ThumbnailsResult{}, nil
		},
		stubOpts("GenerateThumbnails"),
	)

	// Phase 4b TVA stubs — happy path by default; tests override via OnActivity.
	env.RegisterActivityWithOptions(
		func(context.Context, string, string, string) (activities.UploadToTVAResult, error) {
			return activities.UploadToTVAResult{UploadID: "upl", VideoID: "vid"}, nil
		},
		stubOpts("UploadToTVA"),
	)
	env.RegisterActivityWithOptions(
		func(context.Context, string) error { return nil },
		stubOpts("WaitForTVATranscode"),
	)
	env.RegisterActivityWithOptions(
		func(context.Context, string, string) error { return nil },
		stubOpts("RecordTVAArtifact"),
	)

	return env
}

func stubOpts(name string) activity.RegisterOptions {
	return activity.RegisterOptions{Name: name}
}

// scheduleDecision arranges the moderation signal to arrive after the ingest
// phase has completed. In the test environment time is virtual, so we wait a
// tiny "real" delay to let awaiting_review happen before delivering.
func scheduleDecision(env *testsuite.TestWorkflowEnvironment, d contracts.ModerationDecision) {
	env.RegisterDelayedCallback(func() {
		env.SignalWorkflow(contracts.ModerationDecisionSignal, d)
	}, time.Second) // virtual time — arrives after all prior activities resolve
}

func executeDefault(env *testsuite.TestWorkflowEnvironment) {
	env.ExecuteWorkflow(workflow.IngestSubmission, contracts.IngestSubmissionInput{
		SubmissionID: testSubmissionID,
		ArweaveTxID:  testTxID,
	})
}

func TestWorkflow_Rejected_SkipsTranscodeAndMarksRejected(t *testing.T) {
	env := newEnv(t)

	env.OnActivity("SetStatus", mock.Anything, mock.Anything, mock.Anything).Return(nil)

	rejected := false
	env.OnActivity("MarkRejected", mock.Anything, mock.Anything, "explicit: content violates policy").
		Run(func(args mock.Arguments) { rejected = true }).
		Return(nil).Once()

	// If the workflow incorrectly continues into transcode on reject, the
	// test fails because we AssertNotCalled them.
	scheduleDecision(env, contracts.ModerationDecision{
		Approved: false,
		Reason:   "explicit: content violates policy",
	})

	executeDefault(env)

	if !env.IsWorkflowCompleted() {
		t.Fatalf("workflow did not complete")
	}
	if err := env.GetWorkflowError(); err != nil {
		t.Fatalf("workflow error: %v", err)
	}
	if !rejected {
		t.Fatalf("MarkRejected not invoked")
	}
	env.AssertNotCalled(t, "TranscodeRendition", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	env.AssertNotCalled(t, "GenerateMasterPlaylist", mock.Anything, mock.Anything, mock.Anything)
}

func TestWorkflow_Approved_TranscodesAndPublishes(t *testing.T) {
	env := newEnv(t)

	env.OnActivity("SetStatus", mock.Anything, mock.Anything, mock.Anything).Return(nil)

	// Transcode must be called once per ladder rung. Probe stub returns
	// height=1080 → ladder [360p, 720p, 1080p] = 3 rungs.
	transcodeCalls := 0
	env.OnActivity("TranscodeRendition", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Run(func(args mock.Arguments) { transcodeCalls++ }).
		Return(activities.RenditionResult{Label: "var"}, nil).
		Times(3)

	masterCalled := false
	env.OnActivity("GenerateMasterPlaylist", mock.Anything, mock.Anything, mock.Anything).
		Run(func(args mock.Arguments) { masterCalled = true }).
		Return(activities.MasterPlaylistResult{}, nil).Once()

	thumbCalled := false
	env.OnActivity("GenerateThumbnails", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Run(func(args mock.Arguments) { thumbCalled = true }).
		Return(activities.ThumbnailsResult{}, nil).Once()

	scheduleDecision(env, contracts.ModerationDecision{
		Approved:    true,
		ModeratorID: "test-mod",
	})

	executeDefault(env)

	if !env.IsWorkflowCompleted() {
		t.Fatalf("workflow did not complete")
	}
	if err := env.GetWorkflowError(); err != nil {
		t.Fatalf("workflow error: %v", err)
	}
	if transcodeCalls != 3 {
		t.Fatalf("expected 3 ladder rungs, got %d", transcodeCalls)
	}
	if !masterCalled {
		t.Fatalf("GenerateMasterPlaylist not invoked")
	}
	if !thumbCalled {
		t.Fatalf("GenerateThumbnails not invoked")
	}
}

func TestWorkflow_ThumbnailFailure_StillPublishes(t *testing.T) {
	env := newEnv(t)

	env.OnActivity("SetStatus", mock.Anything, mock.Anything, mock.Anything).Return(nil)
	env.OnActivity("TranscodeRendition", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(activities.RenditionResult{Label: "var"}, nil)
	env.OnActivity("GenerateMasterPlaylist", mock.Anything, mock.Anything, mock.Anything).
		Return(activities.MasterPlaylistResult{}, nil)

	// Thumbnails intentionally fail after retries — the workflow should log
	// a warning and still land in "published", because posters are a
	// UX-degraded but non-critical artifact.
	env.OnActivity("GenerateThumbnails", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(activities.ThumbnailsResult{}, errors.New("ffmpeg thumbnail failed"))

	scheduleDecision(env, contracts.ModerationDecision{Approved: true})

	executeDefault(env)

	if !env.IsWorkflowCompleted() {
		t.Fatalf("workflow did not complete")
	}
	if err := env.GetWorkflowError(); err != nil {
		t.Fatalf("workflow error: %v", err)
	}
	// Use AssertCalled instead of a counter: the earlier OnActivity(mock.Anything)
	// matches everything, so a specific-status expectation would be shadowed.
	env.AssertCalled(t, "SetStatus", mock.Anything, mock.Anything, "published")
}

// --- earlier scenarios (Phase 2a) — kept and adjusted ---------------------

func TestWorkflow_ProbeInvalidMedia_TransitionsToInvalid(t *testing.T) {
	env := newEnv(t)

	env.OnActivity("SetStatus", mock.Anything, mock.Anything, mock.Anything).Return(nil)

	env.OnActivity("Probe", mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(activities.ProbeResult{}, temporal.NewNonRetryableApplicationError(
			"invalid media: no video stream", "InvalidMedia", errors.New("no video stream"))).
		Once()

	called := false
	env.OnActivity("MarkInvalidMedia", mock.Anything, mock.Anything, mock.Anything).
		Run(func(args mock.Arguments) { called = true }).
		Return(nil).Once()

	// No moderator signal is sent — the workflow should NOT wait for one
	// because invalid_media terminates before awaiting_review.
	executeDefault(env)

	if !env.IsWorkflowCompleted() {
		t.Fatalf("workflow did not complete")
	}
	if err := env.GetWorkflowError(); err != nil {
		t.Fatalf("expected nil workflow error for invalid media, got %v", err)
	}
	if !called {
		t.Fatalf("MarkInvalidMedia not invoked")
	}
	env.AssertNotCalled(t, "TranscodeRendition", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestWorkflow_DownloadUnrecoverable_MarksFailed(t *testing.T) {
	env := newEnv(t)

	env.OnActivity("SetStatus", mock.Anything, mock.Anything, mock.Anything).Return(nil)

	env.OnActivity("DownloadMaster", mock.Anything, mock.Anything, mock.Anything).
		Return(activities.DownloadResult{}, temporal.NewNonRetryableApplicationError(
			"arweave gateway status 500", "GatewayFailure", nil)).
		Once()

	markFailedCalled := false
	env.OnActivity("MarkFailed", mock.Anything, mock.Anything, mock.Anything).
		Run(func(args mock.Arguments) { markFailedCalled = true }).
		Return(nil).Once()

	executeDefault(env)

	if !env.IsWorkflowCompleted() {
		t.Fatalf("workflow did not complete")
	}
	if err := env.GetWorkflowError(); err == nil {
		t.Fatalf("expected workflow error")
	}
	if !markFailedCalled {
		t.Fatalf("MarkFailed not invoked")
	}
}

// --- Phase 4b: TVA delivery branch ---------------------------------------

func TestWorkflow_TVAApproved_UploadsAndPublishes(t *testing.T) {
	env := newEnv(t)

	env.OnActivity("SetStatus", mock.Anything, mock.Anything, mock.Anything).Return(nil)

	uploadCalled := false
	env.OnActivity("UploadToTVA", mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Run(func(mock.Arguments) { uploadCalled = true }).
		Return(activities.UploadToTVAResult{UploadID: "upl", VideoID: "vid-42"}, nil).Once()

	waitCalled := false
	env.OnActivity("WaitForTVATranscode", mock.Anything, "vid-42").
		Run(func(mock.Arguments) { waitCalled = true }).
		Return(nil).Once()

	recordCalled := false
	env.OnActivity("RecordTVAArtifact", mock.Anything, mock.Anything, "vid-42").
		Run(func(mock.Arguments) { recordCalled = true }).
		Return(nil).Once()

	scheduleDecision(env, contracts.ModerationDecision{Approved: true})

	env.ExecuteWorkflow(workflow.IngestSubmission, contracts.IngestSubmissionInput{
		SubmissionID:    testSubmissionID,
		ArweaveTxID:     testTxID,
		DeliveryBackend: "tva",
	})

	if err := env.GetWorkflowError(); err != nil {
		t.Fatalf("workflow error: %v", err)
	}
	if !uploadCalled || !waitCalled || !recordCalled {
		t.Fatalf("chain incomplete: upload=%v wait=%v record=%v",
			uploadCalled, waitCalled, recordCalled)
	}
	// Local ladder MUST NOT run on the TVA path.
	env.AssertNotCalled(t, "TranscodeRendition", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	env.AssertNotCalled(t, "GenerateMasterPlaylist", mock.Anything, mock.Anything, mock.Anything)
	env.AssertNotCalled(t, "GenerateThumbnails", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	// Final state MUST reach published.
	env.AssertCalled(t, "SetStatus", mock.Anything, mock.Anything, "published")
}

func TestWorkflow_TVATranscodeFails_MarksInvalidMedia(t *testing.T) {
	env := newEnv(t)

	env.OnActivity("SetStatus", mock.Anything, mock.Anything, mock.Anything).Return(nil)
	env.OnActivity("UploadToTVA", mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(activities.UploadToTVAResult{UploadID: "upl", VideoID: "vid-bad"}, nil).Once()

	// Simulate Theta rejecting the master. The workflow must map this to
	// invalid_media, not to the generic "failed" bucket — user-facing UX.
	env.OnActivity("WaitForTVATranscode", mock.Anything, "vid-bad").
		Return(errors.New("tva: transcoding failed: video vid-bad")).Once()

	markInvalid := false
	env.OnActivity("MarkInvalidMedia", mock.Anything, mock.Anything, mock.Anything).
		Run(func(mock.Arguments) { markInvalid = true }).
		Return(nil).Once()

	scheduleDecision(env, contracts.ModerationDecision{Approved: true})

	env.ExecuteWorkflow(workflow.IngestSubmission, contracts.IngestSubmissionInput{
		SubmissionID:    testSubmissionID,
		ArweaveTxID:     testTxID,
		DeliveryBackend: "tva",
	})

	if err := env.GetWorkflowError(); err != nil {
		t.Fatalf("workflow should succeed (business-terminal); got %v", err)
	}
	if !markInvalid {
		t.Fatalf("MarkInvalidMedia was not called on TVA failure")
	}
	env.AssertNotCalled(t, "RecordTVAArtifact", mock.Anything, mock.Anything, mock.Anything)
}

func TestWorkflow_UnknownBackend_MarksFailed(t *testing.T) {
	env := newEnv(t)

	env.OnActivity("SetStatus", mock.Anything, mock.Anything, mock.Anything).Return(nil)

	markFailed := false
	env.OnActivity("MarkFailed", mock.Anything, mock.Anything, mock.Anything).
		Run(func(mock.Arguments) { markFailed = true }).
		Return(nil).Once()

	scheduleDecision(env, contracts.ModerationDecision{Approved: true})

	env.ExecuteWorkflow(workflow.IngestSubmission, contracts.IngestSubmissionInput{
		SubmissionID:    testSubmissionID,
		ArweaveTxID:     testTxID,
		DeliveryBackend: "s3-compatible-but-unknown",
	})

	if err := env.GetWorkflowError(); err == nil {
		t.Fatalf("expected workflow error for unknown backend")
	}
	if !markFailed {
		t.Fatalf("MarkFailed was not called")
	}
}
