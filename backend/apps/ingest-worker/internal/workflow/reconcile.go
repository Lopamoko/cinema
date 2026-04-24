package workflow

import (
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"

	"github.com/cinema/contracts"
	"github.com/cinema/ingest-worker/internal/reconcile"
)

// Activity names for the reconciler. Keeping them on constants prevents
// registration / execution drift.
const (
	actFindOrphans         = "FindOrphans"
	actFindStalled         = "FindStalled"
	actDescribeIngestWF    = "DescribeIngestWorkflow"
	actRestartIngestWF     = "RestartIngestWorkflow"
	actSurfaceStalled      = "SurfaceStalled"
	actRecordInconsistency = "RecordInconsistency"
)

// ReconcileIngestWorkflow finds orphaned pending_download submissions and
// restarts their workflows, and surfaces stalled in-flight submissions for
// human attention. Thresholds come from the activities' config (the
// workflow stays free of environment lookups so it remains deterministic).
//
// Activity-level errors do not fail the whole run — a partial sweep is
// still useful, and Temporal retries have already tried.
func ReconcileIngestWorkflow(ctx workflow.Context, in contracts.ReconcileInput) (contracts.ReconcileReport, error) {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 2 * time.Minute,
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval:    2 * time.Second,
			BackoffCoefficient: 2.0,
			MaximumInterval:    30 * time.Second,
			MaximumAttempts:    3,
		},
	})

	logger := workflow.GetLogger(ctx)
	report := contracts.ReconcileReport{DryRun: in.DryRun}

	batch := in.BatchSize
	if batch <= 0 {
		batch = 100
	}

	// 1. Orphans: pending_download with no live workflow.
	var orphans []reconcile.SubmissionRef
	if err := workflow.ExecuteActivity(ctx, actFindOrphans, reconcile.FindOrphansInput{
		Limit: batch,
	}).Get(ctx, &orphans); err != nil {
		logger.Warn("find orphans failed", "error", err)
	}
	report.Scanned += len(orphans)

	for _, ref := range orphans {
		decision, liveness := classifyOrphan(ctx, ref)
		switch decision {
		case orphanDecisionRestart:
			report.OrphansRestarted++
			if !in.DryRun {
				if err := workflow.ExecuteActivity(ctx, actRestartIngestWF, ref).Get(ctx, nil); err != nil {
					logger.Warn("restart failed", "submissionId", ref.ID, "error", err)
				}
			}
		case orphanDecisionSkipLive:
			report.OrphansAlreadyLive++
		case orphanDecisionInconsistent:
			report.OrphansInconsistent++
			if !in.DryRun {
				if err := workflow.ExecuteActivity(ctx, actRecordInconsistency, ref, liveness).Get(ctx, nil); err != nil {
					logger.Warn("record inconsistency failed", "submissionId", ref.ID, "error", err)
				}
			}
		}
	}

	// 2. Stalled: in-flight for too long, surface only — we do not restart
	// an in-flight state machine, that is a human call.
	var stalled []reconcile.SubmissionRef
	if err := workflow.ExecuteActivity(ctx, actFindStalled, reconcile.FindStalledInput{
		Limit: batch,
	}).Get(ctx, &stalled); err != nil {
		logger.Warn("find stalled failed", "error", err)
	}
	report.Scanned += len(stalled)
	report.Stalled = len(stalled)

	if !in.DryRun {
		for _, ref := range stalled {
			if err := workflow.ExecuteActivity(ctx, actSurfaceStalled, ref).Get(ctx, nil); err != nil {
				logger.Warn("surface stalled failed", "submissionId", ref.ID, "error", err)
			}
		}
	}

	logger.Info("reconcile run complete",
		"scanned", report.Scanned,
		"orphansRestarted", report.OrphansRestarted,
		"orphansAlreadyLive", report.OrphansAlreadyLive,
		"orphansInconsistent", report.OrphansInconsistent,
		"stalled", report.Stalled,
		"dryRun", in.DryRun,
	)
	return report, nil
}

// orphanDecision is the per-orphan action classifyOrphan picks.
type orphanDecision int

const (
	orphanDecisionRestart orphanDecision = iota
	orphanDecisionSkipLive
	orphanDecisionInconsistent
)

// classifyOrphan asks Temporal about the orphan's workflow and maps the
// liveness answer to a decision + the raw liveness (the latter is used
// when we record an inconsistency event).
func classifyOrphan(ctx workflow.Context, ref reconcile.SubmissionRef) (orphanDecision, reconcile.WorkflowLiveness) {
	var result reconcile.DescribeResult
	err := workflow.ExecuteActivity(ctx, actDescribeIngestWF, ref.ID).Get(ctx, &result)
	if err != nil {
		// On describe failure, assume the workflow is not running and try
		// to restart. Temporal's ID-reuse policy still guards against a
		// double start if our view of reality was wrong.
		workflow.GetLogger(ctx).Warn("describe failed; treating as not_found",
			"submissionId", ref.ID, "error", err)
		return orphanDecisionRestart, reconcile.WorkflowNotFound
	}

	switch result.Liveness {
	case reconcile.WorkflowRunning:
		return orphanDecisionSkipLive, result.Liveness
	case reconcile.WorkflowNotFound,
		reconcile.WorkflowFailed,
		reconcile.WorkflowTerminated,
		reconcile.WorkflowCanceled,
		reconcile.WorkflowTimedOut:
		return orphanDecisionRestart, result.Liveness
	case reconcile.WorkflowCompleted:
		// Completed workflow + non-terminal submission status is a bug —
		// the workflow would have set the status before returning. Do not
		// restart blindly; surface for operator attention.
		return orphanDecisionInconsistent, result.Liveness
	default:
		return orphanDecisionInconsistent, result.Liveness
	}
}
