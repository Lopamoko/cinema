package submission

import (
	"context"
	"errors"
	"strings"

	"go.temporal.io/sdk/client"
	"go.uber.org/zap"

	"github.com/cinema/contracts"
)

// WorkflowStarter abstracts "start an ingest workflow for this submission"
// so the submission service can be unit-tested with a stub and the HTTP
// handler does not drag the Temporal SDK into its test binary.
type WorkflowStarter interface {
	Start(ctx context.Context, in contracts.IngestSubmissionInput) error
}

// TemporalStarter starts IngestSubmissionWorkflow on a Temporal cluster.
// A nil client is treated as "disabled" and Start is a no-op with a warning
// log — lets Phase-1-only environments keep working.
type TemporalStarter struct {
	client client.Client
	log    *zap.Logger
}

func NewTemporalStarter(c client.Client, log *zap.Logger) *TemporalStarter {
	return &TemporalStarter{client: c, log: log}
}

func (s *TemporalStarter) Start(ctx context.Context, in contracts.IngestSubmissionInput) error {
	if s.client == nil {
		s.log.Warn("temporal disabled; submission will stay pending_download",
			zap.String("submission_id", in.SubmissionID))
		return nil
	}

	_, err := s.client.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
		ID:        contracts.WorkflowIDFor(in.SubmissionID),
		TaskQueue: contracts.IngestTaskQueue,
	}, contracts.IngestSubmissionWorkflowName, in)

	if err != nil {
		// Idempotency: a duplicate workflow start (e.g. after a retried
		// submission create) is a success, not a failure.
		if isAlreadyStarted(err) {
			s.log.Debug("workflow already started",
				zap.String("submission_id", in.SubmissionID))
			return nil
		}
		return err
	}
	return nil
}

// NoopStarter is used when we want to exercise the submission flow without
// a Temporal cluster (unit tests, Phase-1 compatibility).
type NoopStarter struct{}

func (NoopStarter) Start(_ context.Context, _ contracts.IngestSubmissionInput) error { return nil }

func isAlreadyStarted(err error) bool {
	if err == nil {
		return false
	}
	// The Temporal SDK returns a concrete *serviceerror.WorkflowExecutionAlreadyStarted
	// but we avoid dragging that symbol through our module boundary by
	// matching on the error string — adequate and stable enough.
	var target interface{ Error() string }
	if errors.As(err, &target) {
		return strings.Contains(strings.ToLower(target.Error()), "already started")
	}
	return false
}
