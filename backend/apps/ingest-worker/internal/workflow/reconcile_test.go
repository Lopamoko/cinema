package workflow_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/testsuite"

	"github.com/cinema/contracts"
	"github.com/cinema/ingest-worker/internal/reconcile"
	"github.com/cinema/ingest-worker/internal/workflow"
)

// newReconcileEnv registers fallback stubs for every reconciler activity
// under the same names the real worker uses. Tests override with
// OnActivity to assert specific behavior.
func newReconcileEnv(t *testing.T) *testsuite.TestWorkflowEnvironment {
	t.Helper()
	var ts testsuite.WorkflowTestSuite
	env := ts.NewTestWorkflowEnvironment()

	env.RegisterActivityWithOptions(
		func(context.Context, reconcile.FindOrphansInput) ([]reconcile.SubmissionRef, error) {
			return nil, nil
		},
		activity.RegisterOptions{Name: "FindOrphans"},
	)
	env.RegisterActivityWithOptions(
		func(context.Context, reconcile.FindStalledInput) ([]reconcile.SubmissionRef, error) {
			return nil, nil
		},
		activity.RegisterOptions{Name: "FindStalled"},
	)
	env.RegisterActivityWithOptions(
		func(context.Context, string) (reconcile.DescribeResult, error) {
			return reconcile.DescribeResult{Liveness: reconcile.WorkflowNotFound}, nil
		},
		activity.RegisterOptions{Name: "DescribeIngestWorkflow"},
	)
	env.RegisterActivityWithOptions(
		func(context.Context, reconcile.SubmissionRef) error { return nil },
		activity.RegisterOptions{Name: "RestartIngestWorkflow"},
	)
	env.RegisterActivityWithOptions(
		func(context.Context, reconcile.SubmissionRef) error { return nil },
		activity.RegisterOptions{Name: "SurfaceStalled"},
	)
	env.RegisterActivityWithOptions(
		func(context.Context, reconcile.SubmissionRef, reconcile.WorkflowLiveness) error {
			return nil
		},
		activity.RegisterOptions{Name: "RecordInconsistency"},
	)
	return env
}

func orphan(id string) reconcile.SubmissionRef {
	// Round(0) strips the monotonic clock reading. Without it, testify/mock's
	// deep-equal matcher sees the pre- and post-serialization time.Time as
	// different (same wall clock, different monotonic).
	return reconcile.SubmissionRef{
		ID:          id,
		ArweaveTxID: "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMN012",
		Status:      "pending_download",
		UpdatedAt:   time.Now().Add(-1 * time.Hour).Round(0),
	}
}

func TestReconcile_NoOrphans_NoOp(t *testing.T) {
	env := newReconcileEnv(t)
	env.ExecuteWorkflow(workflow.ReconcileIngestWorkflow, contracts.ReconcileInput{})

	if !env.IsWorkflowCompleted() {
		t.Fatalf("workflow did not complete")
	}
	if err := env.GetWorkflowError(); err != nil {
		t.Fatalf("workflow error: %v", err)
	}
	var report contracts.ReconcileReport
	if err := env.GetWorkflowResult(&report); err != nil {
		t.Fatalf("get result: %v", err)
	}
	if report.Scanned != 0 || report.OrphansRestarted != 0 || report.Stalled != 0 {
		t.Fatalf("unexpected non-zero report: %+v", report)
	}
}

func TestReconcile_OrphanWithNoWorkflow_Restarted(t *testing.T) {
	env := newReconcileEnv(t)

	o1 := orphan("11111111-1111-1111-1111-111111111111")
	env.OnActivity("FindOrphans", mock.Anything, mock.Anything).
		Return([]reconcile.SubmissionRef{o1}, nil).Once()

	env.OnActivity("DescribeIngestWorkflow", mock.Anything, o1.ID).
		Return(reconcile.DescribeResult{Liveness: reconcile.WorkflowNotFound}, nil).Once()

	restarted := false
	env.OnActivity("RestartIngestWorkflow", mock.Anything, o1).
		Run(func(mock.Arguments) { restarted = true }).
		Return(nil).Once()

	env.ExecuteWorkflow(workflow.ReconcileIngestWorkflow, contracts.ReconcileInput{})

	if err := env.GetWorkflowError(); err != nil {
		t.Fatalf("workflow error: %v", err)
	}
	if !restarted {
		t.Fatalf("expected RestartIngestWorkflow to be called")
	}
	var report contracts.ReconcileReport
	_ = env.GetWorkflowResult(&report)
	if report.OrphansRestarted != 1 {
		t.Fatalf("report.OrphansRestarted = %d", report.OrphansRestarted)
	}
}

func TestReconcile_OrphanWithLiveWorkflow_Skipped(t *testing.T) {
	env := newReconcileEnv(t)
	o1 := orphan("22222222-2222-2222-2222-222222222222")

	env.OnActivity("FindOrphans", mock.Anything, mock.Anything).
		Return([]reconcile.SubmissionRef{o1}, nil).Once()
	env.OnActivity("DescribeIngestWorkflow", mock.Anything, o1.ID).
		Return(reconcile.DescribeResult{Liveness: reconcile.WorkflowRunning}, nil).Once()

	env.ExecuteWorkflow(workflow.ReconcileIngestWorkflow, contracts.ReconcileInput{})

	if err := env.GetWorkflowError(); err != nil {
		t.Fatalf("workflow error: %v", err)
	}
	var report contracts.ReconcileReport
	_ = env.GetWorkflowResult(&report)
	if report.OrphansAlreadyLive != 1 {
		t.Fatalf("report.OrphansAlreadyLive = %d", report.OrphansAlreadyLive)
	}
	env.AssertNotCalled(t, "RestartIngestWorkflow", mock.Anything, mock.Anything)
}

func TestReconcile_Orphan_Inconsistent_RecordsEvent(t *testing.T) {
	env := newReconcileEnv(t)
	o1 := orphan("33333333-3333-3333-3333-333333333333")

	env.OnActivity("FindOrphans", mock.Anything, mock.Anything).
		Return([]reconcile.SubmissionRef{o1}, nil).Once()
	env.OnActivity("DescribeIngestWorkflow", mock.Anything, o1.ID).
		Return(reconcile.DescribeResult{Liveness: reconcile.WorkflowCompleted}, nil).Once()

	recorded := false
	env.OnActivity("RecordInconsistency", mock.Anything, o1, reconcile.WorkflowCompleted).
		Run(func(mock.Arguments) { recorded = true }).
		Return(nil).Once()

	env.ExecuteWorkflow(workflow.ReconcileIngestWorkflow, contracts.ReconcileInput{})

	if err := env.GetWorkflowError(); err != nil {
		t.Fatalf("workflow error: %v", err)
	}
	if !recorded {
		t.Fatalf("expected RecordInconsistency")
	}
	env.AssertNotCalled(t, "RestartIngestWorkflow", mock.Anything, mock.Anything)
	var report contracts.ReconcileReport
	_ = env.GetWorkflowResult(&report)
	if report.OrphansInconsistent != 1 {
		t.Fatalf("report.OrphansInconsistent = %d", report.OrphansInconsistent)
	}
}

func TestReconcile_DryRun_DoesNotActBehaviorally(t *testing.T) {
	env := newReconcileEnv(t)
	o1 := orphan("44444444-4444-4444-4444-444444444444")

	env.OnActivity("FindOrphans", mock.Anything, mock.Anything).
		Return([]reconcile.SubmissionRef{o1}, nil).Once()
	env.OnActivity("DescribeIngestWorkflow", mock.Anything, o1.ID).
		Return(reconcile.DescribeResult{Liveness: reconcile.WorkflowNotFound}, nil).Once()

	s1 := orphan("55555555-5555-5555-5555-555555555555")
	s1.Status = "downloading"
	env.OnActivity("FindStalled", mock.Anything, mock.Anything).
		Return([]reconcile.SubmissionRef{s1}, nil).Once()

	env.ExecuteWorkflow(workflow.ReconcileIngestWorkflow, contracts.ReconcileInput{DryRun: true})

	if err := env.GetWorkflowError(); err != nil {
		t.Fatalf("workflow error: %v", err)
	}
	var report contracts.ReconcileReport
	_ = env.GetWorkflowResult(&report)
	if !report.DryRun {
		t.Fatalf("report.DryRun = false")
	}
	if report.OrphansRestarted != 1 {
		t.Fatalf("report should still count intended restarts in dry-run: got %d", report.OrphansRestarted)
	}
	// But no actual action should have happened.
	env.AssertNotCalled(t, "RestartIngestWorkflow", mock.Anything, mock.Anything)
	env.AssertNotCalled(t, "SurfaceStalled", mock.Anything, mock.Anything)
}

func TestReconcile_StalledSubmissions_SurfacedOnly(t *testing.T) {
	env := newReconcileEnv(t)

	s1 := orphan("66666666-6666-6666-6666-666666666666")
	s1.Status = "probing"
	env.OnActivity("FindStalled", mock.Anything, mock.Anything).
		Return([]reconcile.SubmissionRef{s1}, nil).Once()

	env.OnActivity("SurfaceStalled", mock.Anything, s1).
		Return(nil).Once()

	env.ExecuteWorkflow(workflow.ReconcileIngestWorkflow, contracts.ReconcileInput{})

	if err := env.GetWorkflowError(); err != nil {
		t.Fatalf("workflow error: %v", err)
	}
	var report contracts.ReconcileReport
	_ = env.GetWorkflowResult(&report)
	if report.Stalled != 1 {
		t.Fatalf("report.Stalled = %d", report.Stalled)
	}
	env.AssertNotCalled(t, "RestartIngestWorkflow", mock.Anything, mock.Anything)
}
