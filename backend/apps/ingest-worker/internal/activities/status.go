package activities

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// StatusActivities drive the submission state machine. Each transition also
// appends to the audit trail so operators can reconstruct what happened and
// when (retries, errors, success).
type StatusActivities struct {
	Pool *pgxpool.Pool
}

// SetStatus moves a submission to the given status. Idempotent: setting the
// same status again is a no-op at the DB level. An audit event is appended
// regardless, so retries are visible.
func (s *StatusActivities) SetStatus(ctx context.Context, submissionID, status string) error {
	id, err := uuid.Parse(submissionID)
	if err != nil {
		return fmt.Errorf("bad submissionID: %w", err)
	}

	tag, err := s.Pool.Exec(ctx, `UPDATE submissions SET status = $2 WHERE id = $1`, id, status)
	if err != nil {
		return fmt.Errorf("update status: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("submission %s not found", submissionID)
	}

	return appendEvent(ctx, s.Pool, id, "status."+status, map[string]any{"status": status})
}

// MarkInvalidMedia is a terminal transition used when ffprobe rejects the
// file. The error_reason column is populated so the user (via an API or
// email) can see why.
func (s *StatusActivities) MarkInvalidMedia(ctx context.Context, submissionID, reason string) error {
	return s.setTerminal(ctx, submissionID, "invalid_media", reason, "submission.invalid_media")
}

// MarkFailed is for unrecoverable worker errors that are not media-related
// (e.g. Arweave gateway unreachable after all retries, MinIO outage).
func (s *StatusActivities) MarkFailed(ctx context.Context, submissionID, reason string) error {
	return s.setTerminal(ctx, submissionID, "failed", reason, "submission.failed")
}

// MarkRejected is the moderator-driven terminal state. Reason is exposed to
// the uploader so they understand why (copyright, inappropriate, broken
// master, etc.).
func (s *StatusActivities) MarkRejected(ctx context.Context, submissionID, reason string) error {
	return s.setTerminal(ctx, submissionID, "rejected", reason, "submission.rejected")
}

func (s *StatusActivities) setTerminal(ctx context.Context, submissionID, status, reason, eventType string) error {
	id, err := uuid.Parse(submissionID)
	if err != nil {
		return fmt.Errorf("bad submissionID: %w", err)
	}

	tag, err := s.Pool.Exec(ctx, `
		UPDATE submissions
		SET status = $2, error_reason = $3
		WHERE id = $1
	`, id, status, reason)
	if err != nil {
		return fmt.Errorf("mark %s: %w", status, err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("submission %s not found", submissionID)
	}

	return appendEvent(ctx, s.Pool, id, eventType, map[string]any{"reason": reason})
}

func appendEvent(ctx context.Context, pool *pgxpool.Pool, submissionID uuid.UUID, eventType string, payload map[string]any) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}
	_, err = pool.Exec(ctx, `
		INSERT INTO submission_events (submission_id, event_type, payload)
		VALUES ($1, $2, $3)
	`, submissionID, eventType, raw)
	if err != nil {
		return fmt.Errorf("insert event: %w", err)
	}
	return nil
}
