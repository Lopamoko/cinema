// Package workflow holds the durable orchestration for submission ingest.
//
// One workflow per submission, identified by contracts.WorkflowIDFor.
//
// Phase 2a steps: download, probe, preview — produce a moderator-ready
// submission that lands in `awaiting_review`.
// Phase 2b steps: block on `moderation.decision` signal; on approve,
// transcode into an HLS ladder, build thumbnails + sprite, write the master
// playlist, transition to `published`. On reject, mark rejected with reason.
package workflow

import (
	"errors"
	"time"

	"go.temporal.io/sdk/log"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"

	"github.com/cinema/contracts"
	"github.com/cinema/ingest-worker/internal/activities"
)

// Activity type names. Keeping them as constants lets both registration and
// ExecuteActivity calls point at the same symbol — typo here would not
// compile.
const (
	actSetStatus           = "SetStatus"
	actMarkInvalid         = "MarkInvalidMedia"
	actMarkFailed          = "MarkFailed"
	actMarkRejected        = "MarkRejected"
	actDownloadMaster      = "DownloadMaster"
	actProbe               = "Probe"
	actGeneratePreview     = "GeneratePreview"
	actTranscodeRendition  = "TranscodeRendition"
	actGenerateMasterPlay  = "GenerateMasterPlaylist"
	actGenerateThumbnails  = "GenerateThumbnails"

	// Phase 4b — Theta Video API delivery path.
	actUploadToTVA        = "UploadToTVA"
	actWaitForTVA         = "WaitForTVATranscode"
	actRecordTVAArtifact  = "RecordTVAArtifact"
)

// Delivery backend values. The workflow branches on the input backend
// rather than consulting config, so workflow replay stays deterministic
// across config changes.
const (
	backendMinIO = "minio"
	backendTVA   = "tva"
)

// moderationTimeout caps how long a submission waits in `awaiting_review`.
// If no moderator signal arrives within this window the workflow transitions
// to `failed` (not `rejected` — no human decision was made). A reconciler
// can resurface these via a "needs attention" queue in the admin UI.
const moderationTimeout = 14 * 24 * time.Hour

// errBusinessTerminal is a sentinel: runIngestPhase returns it when probing
// rejected the media, so the outer workflow knows to finish cleanly (no
// Temporal-level failure) rather than propagate an error.
var errBusinessTerminal = errors.New("business-terminal state reached")

// IngestSubmission is the workflow executed once per submission.
//
// Linear happy path (with moderator approval):
//
//   pending_download → downloading → probing → awaiting_review
//     → (moderator signal: approved)
//   → publishing → published
//
// Branches:
//
//   probing      → invalid_media  (non-retryable media failure)
//   awaiting_review → rejected    (moderator signal: not approved)
//   awaiting_review → failed      (moderation timeout)
//   any step      → failed        (unrecoverable system error)
func IngestSubmission(ctx workflow.Context, in contracts.IngestSubmissionInput) error {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		// One hour for a big master download + probe. Individual activities
		// can override (e.g. the preview step is much shorter).
		StartToCloseTimeout: 1 * time.Hour,
		HeartbeatTimeout:    1 * time.Minute,
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval:    5 * time.Second,
			BackoffCoefficient: 2.0,
			MaximumInterval:    2 * time.Minute,
			MaximumAttempts:    6,
		},
	})

	logger := workflow.GetLogger(ctx)

	// 1. Download + probe + preview → awaiting_review
	var probe activities.ProbeResult
	download, err := runIngestPhase(ctx, in, &probe)
	if err != nil {
		if errors.Is(err, errBusinessTerminal) {
			// Terminal business outcome (invalid_media). Workflow succeeds
			// from Temporal's POV; DB already carries the real status.
			return nil
		}
		return err // runIngestPhase already marked failed where appropriate
	}

	// 2. Wait for the moderator. Signal payload decides the branch.
	decision, timedOut := waitForModeration(ctx)
	if timedOut {
		return terminate(ctx, in.SubmissionID, "moderation timed out", nil)
	}

	if !decision.Approved {
		reason := decision.Reason
		if reason == "" {
			reason = "rejected without explicit reason"
		}
		_ = workflow.ExecuteActivity(ctx, actMarkRejected, in.SubmissionID, reason).Get(ctx, nil)
		logger.Info("submission rejected",
			"submissionId", in.SubmissionID,
			"moderatorId", decision.ModeratorID,
		)
		return nil
	}

	// 3. Approved → record decision, deliver, publish.
	if err := workflow.ExecuteActivity(ctx, actSetStatus, in.SubmissionID, "approved").Get(ctx, nil); err != nil {
		return terminate(ctx, in.SubmissionID, "status transition failed", err)
	}
	if err := workflow.ExecuteActivity(ctx, actSetStatus, in.SubmissionID, "publishing").Get(ctx, nil); err != nil {
		return terminate(ctx, in.SubmissionID, "status transition failed", err)
	}

	// Branch on delivery backend. Empty defaults to MinIO so pre-4b
	// submissions re-driven via the reconciler keep their old shape.
	backend := in.DeliveryBackend
	if backend == "" {
		backend = backendMinIO
	}
	switch backend {
	case backendMinIO:
		if err := runMinIODeliveryPath(ctx, in, download, probe, logger); err != nil {
			return terminate(ctx, in.SubmissionID, "minio delivery failed", err)
		}
	case backendTVA:
		if err := runTVADeliveryPath(ctx, in, download, logger); err != nil {
			if errors.Is(err, errTVATerminal) {
				// Theta rejected the master during transcoding — treat as
				// invalid_media so the user sees a clear terminal state.
				_ = workflow.ExecuteActivity(ctx, actMarkInvalid, in.SubmissionID,
					"theta transcoding rejected the master").Get(ctx, nil)
				return nil
			}
			return terminate(ctx, in.SubmissionID, "tva delivery failed", err)
		}
	default:
		return terminate(ctx, in.SubmissionID, "unknown delivery backend", errors.New(backend))
	}

	if err := workflow.ExecuteActivity(ctx, actSetStatus, in.SubmissionID, "published").Get(ctx, nil); err != nil {
		return terminate(ctx, in.SubmissionID, "final status transition failed", err)
	}

	logger.Info("submission published",
		"submissionId", in.SubmissionID,
		"backend", backend,
	)
	return nil
}

// runIngestPhase executes the Phase 2a section and leaves the submission in
// awaiting_review on success. Non-media transient failures bubble up as
// errors; probe-level media rejections terminate the workflow cleanly with
// `invalid_media`.
func runIngestPhase(
	ctx workflow.Context,
	in contracts.IngestSubmissionInput,
	probeOut *activities.ProbeResult,
) (activities.DownloadResult, error) {
	if err := workflow.ExecuteActivity(ctx, actSetStatus, in.SubmissionID, "downloading").Get(ctx, nil); err != nil {
		return activities.DownloadResult{}, terminate(ctx, in.SubmissionID, "status transition failed", err)
	}

	var downloaded activities.DownloadResult
	if err := workflow.ExecuteActivity(ctx, actDownloadMaster, in.SubmissionID, in.ArweaveTxID).Get(ctx, &downloaded); err != nil {
		return activities.DownloadResult{}, terminate(ctx, in.SubmissionID, "download failed", err)
	}

	if err := workflow.ExecuteActivity(ctx, actSetStatus, in.SubmissionID, "probing").Get(ctx, nil); err != nil {
		return activities.DownloadResult{}, terminate(ctx, in.SubmissionID, "status transition failed", err)
	}

	probeCtx := workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Minute,
		RetryPolicy:         &temporal.RetryPolicy{MaximumAttempts: 1},
	})
	if err := workflow.ExecuteActivity(probeCtx, actProbe, in.SubmissionID, downloaded.Bucket, downloaded.StorageKey).Get(ctx, probeOut); err != nil {
		if isInvalidMedia(err) {
			workflow.GetLogger(ctx).Info("probe rejected media", "submissionId", in.SubmissionID)
			_ = workflow.ExecuteActivity(ctx, actMarkInvalid, in.SubmissionID, err.Error()).Get(ctx, nil)
			return activities.DownloadResult{}, errBusinessTerminal
		}
		return activities.DownloadResult{}, terminate(ctx, in.SubmissionID, "probe failed", err)
	}

	previewCtx := workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 20 * time.Minute,
		HeartbeatTimeout:    30 * time.Second,
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval:    10 * time.Second,
			BackoffCoefficient: 2.0,
			MaximumAttempts:    3,
		},
	})
	if err := workflow.ExecuteActivity(previewCtx, actGeneratePreview,
		in.SubmissionID, downloaded.Bucket, downloaded.StorageKey, *probeOut).Get(ctx, nil); err != nil {
		return activities.DownloadResult{}, terminate(ctx, in.SubmissionID, "preview failed", err)
	}

	if err := workflow.ExecuteActivity(ctx, actSetStatus, in.SubmissionID, "awaiting_review").Get(ctx, nil); err != nil {
		return activities.DownloadResult{}, terminate(ctx, in.SubmissionID, "status transition failed", err)
	}
	return downloaded, nil
}

// waitForModeration blocks until a moderation.decision signal arrives or the
// moderationTimeout fires. Returns (decision, true) on timeout, (decision,
// false) on a real signal.
func waitForModeration(ctx workflow.Context) (contracts.ModerationDecision, bool) {
	ch := workflow.GetSignalChannel(ctx, contracts.ModerationDecisionSignal)

	var decision contracts.ModerationDecision
	timedOut := false

	selector := workflow.NewSelector(ctx)
	selector.AddReceive(ch, func(c workflow.ReceiveChannel, _ bool) {
		c.Receive(ctx, &decision)
	})
	selector.AddFuture(workflow.NewTimer(ctx, moderationTimeout), func(workflow.Future) {
		timedOut = true
	})
	selector.Select(ctx)
	return decision, timedOut
}

// runTranscodeLadder schedules all rendition activities in parallel via
// Future aggregation. A single rendition's failure fails the whole step; we
// do not publish a partial ladder because players will happily pick a
// mid-quality variant and the user would get a silently worse experience.
func runTranscodeLadder(
	ctx workflow.Context,
	in contracts.IngestSubmissionInput,
	download activities.DownloadResult,
	probe activities.ProbeResult,
) ([]activities.RenditionResult, error) {
	levels := activities.Ladder(probe.Height)
	if len(levels) == 0 {
		return nil, errors.New("ladder computed empty; probe height missing or zero")
	}

	transcodeCtx := workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 2 * time.Hour,
		HeartbeatTimeout:    2 * time.Minute,
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval:    15 * time.Second,
			BackoffCoefficient: 2.0,
			MaximumInterval:    5 * time.Minute,
			MaximumAttempts:    3,
		},
	})

	futures := make([]workflow.Future, 0, len(levels))
	for _, r := range levels {
		f := workflow.ExecuteActivity(transcodeCtx, actTranscodeRendition,
			in.SubmissionID, download.Bucket, download.StorageKey, r)
		futures = append(futures, f)
	}

	results := make([]activities.RenditionResult, 0, len(levels))
	for _, f := range futures {
		var r activities.RenditionResult
		if err := f.Get(ctx, &r); err != nil {
			return nil, err
		}
		results = append(results, r)
	}
	return results, nil
}

// terminate writes a "failed" status + audit event and returns the original
// error so Temporal records it in workflow history.
func terminate(ctx workflow.Context, submissionID, summary string, cause error) error {
	msg := summary
	if cause != nil {
		msg = summary + ": " + cause.Error()
	}
	_ = workflow.ExecuteActivity(ctx, actMarkFailed, submissionID, msg).Get(ctx, nil)
	return cause
}

// isInvalidMedia walks the Temporal error chain to detect the sentinel
// returned by the Probe activity.
func isInvalidMedia(err error) bool {
	if err == nil {
		return false
	}
	var appErr *temporal.ApplicationError
	if errors.As(err, &appErr) {
		return containsInvalid(appErr.Error())
	}
	return containsInvalid(err.Error())
}

func containsInvalid(s string) bool {
	return len(s) > 0 && (hasSub(s, "invalid media") || hasSub(s, activities.ErrInvalidMedia.Error()))
}

func hasSub(s, sub string) bool { return indexOf(s, sub) >= 0 }

func indexOf(s, sub string) int {
	if len(sub) == 0 {
		return 0
	}
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

// errTVATerminal signals that the TVA transcoding pipeline rejected the
// master permanently. The workflow catches this and transitions to
// invalid_media rather than "failed" so the UI can show a user-friendly
// reason.
var errTVATerminal = errors.New("tva terminal failure")

// runMinIODeliveryPath is the Phase 2b flow: local ladder + master
// playlist + thumbnails, bytes served through content-gateway.
func runMinIODeliveryPath(
	ctx workflow.Context,
	in contracts.IngestSubmissionInput,
	download activities.DownloadResult,
	probe activities.ProbeResult,
	logger log.Logger,
) error {
	renditions, err := runTranscodeLadder(ctx, in, download, probe)
	if err != nil {
		return err
	}

	masterPlaylistCtx := workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 2 * time.Minute,
	})
	if err := workflow.ExecuteActivity(masterPlaylistCtx, actGenerateMasterPlay, in.SubmissionID,
		activities.MasterPlaylistInput{Renditions: renditions}).Get(ctx, nil); err != nil {
		return err
	}

	thumbCtx := workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 15 * time.Minute,
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval: 10 * time.Second,
			MaximumAttempts: 3,
		},
	})
	if err := workflow.ExecuteActivity(thumbCtx, actGenerateThumbnails, in.SubmissionID,
		download.Bucket, download.StorageKey, probe).Get(ctx, nil); err != nil {
		// Thumbnails missing is a degraded experience, not a terminal
		// failure. We publish without them; ops can regenerate later.
		logger.Warn("thumbnails failed; publishing without them",
			"submissionId", in.SubmissionID, "error", err)
	}
	return nil
}

// runTVADeliveryPath is the Phase 4b flow: upload the master to Theta
// Video API, wait for Theta's own transcoding to finish, then record the
// playback URL as a master_playlist artifact. Local ladder/thumbnails
// are skipped entirely — Theta owns both.
func runTVADeliveryPath(
	ctx workflow.Context,
	in contracts.IngestSubmissionInput,
	download activities.DownloadResult,
	logger log.Logger,
) error {
	uploadCtx := workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 2 * time.Hour,
		HeartbeatTimeout:    1 * time.Minute,
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval:    15 * time.Second,
			BackoffCoefficient: 2.0,
			MaximumInterval:    2 * time.Minute,
			MaximumAttempts:    3,
		},
	})
	var upload activities.UploadToTVAResult
	if err := workflow.ExecuteActivity(uploadCtx, actUploadToTVA,
		in.SubmissionID, download.Bucket, download.StorageKey).Get(ctx, &upload); err != nil {
		return err
	}

	waitCtx := workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 3 * time.Hour,
		HeartbeatTimeout:    1 * time.Minute,
		RetryPolicy: &temporal.RetryPolicy{
			// One attempt — we do our own polling loop inside the activity.
			MaximumAttempts: 1,
		},
	})
	if err := workflow.ExecuteActivity(waitCtx, actWaitForTVA, upload.VideoID).Get(ctx, nil); err != nil {
		if containsTVAFailure(err) {
			logger.Info("TVA transcode rejected the master",
				"submissionId", in.SubmissionID, "videoId", upload.VideoID)
			return errTVATerminal
		}
		return err
	}

	recordCtx := workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 2 * time.Minute,
	})
	if err := workflow.ExecuteActivity(recordCtx, actRecordTVAArtifact,
		in.SubmissionID, upload.VideoID).Get(ctx, nil); err != nil {
		return err
	}
	logger.Info("TVA delivery published",
		"submissionId", in.SubmissionID, "videoId", upload.VideoID)
	return nil
}

// containsTVAFailure is the sibling of isInvalidMedia for the TVA path.
// The Temporal SDK wraps the activity's sentinel in an ApplicationError
// but preserves the underlying message.
func containsTVAFailure(err error) bool {
	if err == nil {
		return false
	}
	var appErr *temporal.ApplicationError
	if errors.As(err, &appErr) {
		return hasSub(appErr.Error(), activities.ErrTVATranscodeFailed.Error())
	}
	return hasSub(err.Error(), activities.ErrTVATranscodeFailed.Error())
}
