// Package reconcile contains the activities and helper types used by the
// periodic reconciler workflow. The workflow itself lives next to the main
// ingest workflow in internal/workflow so it can share retry-policy idioms.
package reconcile

import "time"

// SubmissionRef is the compact projection of a submissions row that the
// reconciler cares about. Kept small because Temporal history stores every
// activity input and output.
type SubmissionRef struct {
	ID          string    `json:"id"`
	ArweaveTxID string    `json:"arweaveTxId"`
	Status      string    `json:"status"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// WorkflowLiveness is the minimum we need to know about a Temporal workflow
// to decide an action. We deliberately avoid leaking temporal-specific
// types through the activity boundary so the workflow logic stays
// readable and this package can be unit-tested.
type WorkflowLiveness string

const (
	WorkflowNotFound   WorkflowLiveness = "not_found"
	WorkflowRunning    WorkflowLiveness = "running"
	WorkflowCompleted  WorkflowLiveness = "completed"
	WorkflowFailed     WorkflowLiveness = "failed"
	WorkflowTerminated WorkflowLiveness = "terminated"
	WorkflowCanceled   WorkflowLiveness = "canceled"
	WorkflowTimedOut   WorkflowLiveness = "timed_out"
)

// DescribeResult is returned by the DescribeIngestWorkflow activity.
type DescribeResult struct {
	Liveness WorkflowLiveness `json:"liveness"`
	// StartedAt is the workflow start time, if known. Used for ops audit.
	StartedAt time.Time `json:"startedAt,omitempty"`
}
