package reconcile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.temporal.io/api/enums/v1"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/client"
	"go.uber.org/zap"

	"github.com/cinema/contracts"
)

// Activities bundles the reconciler's side-effect functions. They are
// registered with Temporal from cmd/worker. Each method is stateless per
// invocation — safe to retry under Temporal's default policy.
type Activities struct {
	Pool     *pgxpool.Pool
	Temporal client.Client
	Log      *zap.Logger
}

// FindOrphansInput asks for submissions that have been pending_download too
// long without making progress. The activity filters by age so the
// workflow does not need to know the clock.
type FindOrphansInput struct {
	OrphanAge time.Duration `json:"orphanAge"`
	Limit     int           `json:"limit"`
}

// FindOrphans returns submissions in pending_download older than OrphanAge.
// Ordering by updated_at ASC surfaces the longest-stuck first — operators
// and retries tend to care about the worst offenders.
func (a *Activities) FindOrphans(ctx context.Context, in FindOrphansInput) ([]SubmissionRef, error) {
	if in.Limit <= 0 {
		in.Limit = 100
	}
	cutoff := time.Now().Add(-in.OrphanAge)

	rows, err := a.Pool.Query(ctx, `
		SELECT id, arweave_tx_id, status, updated_at
		FROM submissions
		WHERE status = 'pending_download'
		  AND updated_at < $1
		ORDER BY updated_at ASC
		LIMIT $2
	`, cutoff, in.Limit)
	if err != nil {
		return nil, fmt.Errorf("query orphans: %w", err)
	}
	defer rows.Close()

	return scanRefs(rows)
}

// FindStalledInput asks for in-flight submissions that have not advanced in
// a while. The workflow-side action is just to surface them — restarting
// an in-flight state machine is risky (duplicate artifacts, double rewards)
// so we leave it to a human.
type FindStalledInput struct {
	StallAge time.Duration `json:"stallAge"`
	Limit    int           `json:"limit"`
}

// FindStalled returns submissions in non-terminal in-flight states older
// than StallAge.
func (a *Activities) FindStalled(ctx context.Context, in FindStalledInput) ([]SubmissionRef, error) {
	if in.Limit <= 0 {
		in.Limit = 100
	}
	cutoff := time.Now().Add(-in.StallAge)

	rows, err := a.Pool.Query(ctx, `
		SELECT id, arweave_tx_id, status, updated_at
		FROM submissions
		WHERE status IN ('downloading', 'probing', 'publishing')
		  AND updated_at < $1
		ORDER BY updated_at ASC
		LIMIT $2
	`, cutoff, in.Limit)
	if err != nil {
		return nil, fmt.Errorf("query stalled: %w", err)
	}
	defer rows.Close()

	return scanRefs(rows)
}

// DescribeIngestWorkflow asks Temporal whether a workflow for the given
// submission exists, is running, or finished in some state. We do NOT
// surface the full describe response — only the classification we need to
// drive a reconcile decision.
func (a *Activities) DescribeIngestWorkflow(ctx context.Context, submissionID string) (DescribeResult, error) {
	wfID := contracts.WorkflowIDFor(submissionID)

	resp, err := a.Temporal.DescribeWorkflowExecution(ctx, wfID, "")
	if err != nil {
		// Temporal returns NotFound for workflows that never existed.
		var notFound *serviceerror.NotFound
		if errors.As(err, &notFound) {
			return DescribeResult{Liveness: WorkflowNotFound}, nil
		}
		return DescribeResult{}, fmt.Errorf("describe workflow %s: %w", wfID, err)
	}

	info := resp.GetWorkflowExecutionInfo()
	if info == nil {
		return DescribeResult{Liveness: WorkflowNotFound}, nil
	}

	result := DescribeResult{Liveness: livenessFromStatus(info.GetStatus())}
	if start := info.GetStartTime(); start != nil {
		result.StartedAt = start.AsTime()
	}
	return result, nil
}

// RestartIngestWorkflow queues a new run for the given submission. Uses
// AllowDuplicate because the reconciler has already confirmed there is no
// live workflow — if Temporal now disagrees (AlreadyStarted) we treat it
// as a benign race and log.
func (a *Activities) RestartIngestWorkflow(ctx context.Context, ref SubmissionRef) error {
	wfID := contracts.WorkflowIDFor(ref.ID)

	_, err := a.Temporal.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
		ID:                    wfID,
		TaskQueue:             contracts.IngestTaskQueue,
		WorkflowIDReusePolicy: enums.WORKFLOW_ID_REUSE_POLICY_ALLOW_DUPLICATE,
	}, contracts.IngestSubmissionWorkflowName, contracts.IngestSubmissionInput{
		SubmissionID: ref.ID,
		ArweaveTxID:  ref.ArweaveTxID,
	})

	if err != nil {
		var already *serviceerror.WorkflowExecutionAlreadyStarted
		if errors.As(err, &already) {
			a.Log.Info("reconcile: workflow already started between describe and restart",
				zap.String("submission_id", ref.ID),
				zap.String("workflow_id", wfID),
			)
			return nil
		}
		return fmt.Errorf("restart workflow %s: %w", wfID, err)
	}

	return a.recordEvent(ctx, ref.ID, "reconcile.restarted", map[string]any{
		"workflow_id":  wfID,
		"arweave_tx_id": ref.ArweaveTxID,
	})
}

// SurfaceStalled records an event indicating ops attention is needed. The
// reconciler deliberately does not cancel or restart in-flight workflows;
// that is a human call supported by this audit trail.
func (a *Activities) SurfaceStalled(ctx context.Context, ref SubmissionRef) error {
	return a.recordEvent(ctx, ref.ID, "reconcile.stalled", map[string]any{
		"status":     ref.Status,
		"updated_at": ref.UpdatedAt.UTC().Format(time.RFC3339),
	})
}

// RecordInconsistency logs the awkward case where a workflow has completed
// but the submission is still in a non-terminal state. Almost always a bug
// (ours or Temporal's) — we surface rather than auto-correct.
func (a *Activities) RecordInconsistency(ctx context.Context, ref SubmissionRef, liveness WorkflowLiveness) error {
	return a.recordEvent(ctx, ref.ID, "reconcile.inconsistent", map[string]any{
		"status":   ref.Status,
		"liveness": string(liveness),
	})
}

// recordEvent is the common audit-write helper. Uses the append-only
// submission_events table so multiple runs add to the history rather than
// overwriting.
func (a *Activities) recordEvent(ctx context.Context, submissionID, eventType string, payload map[string]any) error {
	id, err := uuid.Parse(submissionID)
	if err != nil {
		return fmt.Errorf("bad submissionID: %w", err)
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}
	_, err = a.Pool.Exec(ctx, `
		INSERT INTO submission_events (submission_id, event_type, payload)
		VALUES ($1, $2, $3)
	`, id, eventType, raw)
	if err != nil {
		return fmt.Errorf("insert event: %w", err)
	}
	return nil
}

// scanRefs is a small helper shared by FindOrphans and FindStalled.
func scanRefs(rows pgx.Rows) ([]SubmissionRef, error) {
	out := make([]SubmissionRef, 0, 16)
	for rows.Next() {
		var (
			id  uuid.UUID
			ref SubmissionRef
		)
		if err := rows.Scan(&id, &ref.ArweaveTxID, &ref.Status, &ref.UpdatedAt); err != nil {
			return nil, err
		}
		ref.ID = id.String()
		out = append(out, ref)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// livenessFromStatus maps Temporal's enum to our stable string set. Doing
// the translation here keeps workflow code free of Temporal SDK imports.
func livenessFromStatus(s enums.WorkflowExecutionStatus) WorkflowLiveness {
	switch s {
	case enums.WORKFLOW_EXECUTION_STATUS_RUNNING,
		enums.WORKFLOW_EXECUTION_STATUS_CONTINUED_AS_NEW:
		return WorkflowRunning
	case enums.WORKFLOW_EXECUTION_STATUS_COMPLETED:
		return WorkflowCompleted
	case enums.WORKFLOW_EXECUTION_STATUS_FAILED:
		return WorkflowFailed
	case enums.WORKFLOW_EXECUTION_STATUS_CANCELED:
		return WorkflowCanceled
	case enums.WORKFLOW_EXECUTION_STATUS_TERMINATED:
		return WorkflowTerminated
	case enums.WORKFLOW_EXECUTION_STATUS_TIMED_OUT:
		return WorkflowTimedOut
	default:
		return WorkflowNotFound
	}
}
