// Package contracts holds the identifiers and payload types shared between
// ingest-api (which starts workflows) and ingest-worker (which executes them).
//
// Everything here is pure data — no runtime dependencies — so both services
// can import it without coupling to each other's internals. When a workflow
// input shape changes, bump MajorVersion and update producers and consumers
// together.
package contracts

// IngestTaskQueue is the Temporal task queue ingest-worker listens on.
const IngestTaskQueue = "ingest-submission-v1"

// IngestSubmissionWorkflowName is the Temporal workflow type registered by
// the worker. Using a constant prevents typos that would silently route
// workflow starts into the void.
const IngestSubmissionWorkflowName = "IngestSubmissionWorkflow"

// IngestSubmissionInput is the single argument passed to the workflow.
// Keep it small — Temporal histories store every activity input/output.
type IngestSubmissionInput struct {
	SubmissionID string `json:"submissionId"`
	ArweaveTxID  string `json:"arweaveTxId"`

	// DeliveryBackend selects the path taken after moderation approves the
	// submission. "minio" (default) runs the local HLS ladder + thumbnails
	// and serves via content-gateway. "tva" uploads the master to Theta
	// Video API; Theta transcodes + serves via its edge CDN.
	// Read-at-start: the workflow must stay deterministic, so the value
	// is captured on workflow start and never consulted from env again.
	DeliveryBackend string `json:"deliveryBackend,omitempty"`
}

// WorkflowIDFor returns the deterministic workflow id for a submission.
// One workflow per submission id; a retry of submission create that hits our
// duplicate-detection path will also idempotently re-use this id on Temporal.
func WorkflowIDFor(submissionID string) string {
	return "ingest-submission-" + submissionID
}

// ModerationDecisionSignal is the Temporal signal name the workflow listens
// on while in awaiting_review. In Phase 2b the signal is sent by the dev
// `moderate` CLI; in Phase 3 the moderation-api sends it.
const ModerationDecisionSignal = "moderation.decision"

// ModerationDecision is the signal payload. Keep the struct small and
// forward-compatible — new fields should be additive.
type ModerationDecision struct {
	// Approved=true routes the workflow through transcode + publish.
	// Approved=false marks the submission rejected and ends the workflow.
	Approved bool `json:"approved"`
	// Reason is required for rejections, optional for approvals (free-form note).
	Reason string `json:"reason,omitempty"`
	// ModeratorID identifies who made the call (Keycloak sub or user id).
	// Empty string is allowed for the dev CLI path.
	ModeratorID string `json:"moderatorId,omitempty"`
}

// ReconcileIngestWorkflowName is the Temporal workflow type that sweeps the
// DB for orphaned / stalled submissions and takes corrective action.
//
// It runs on the same task queue as the main ingest workflow; one worker
// set handles both. A Temporal Schedule (created at worker startup) fires
// this workflow on a recurring cadence. Operators can also trigger it
// one-off via `cmd/reconcile`.
const ReconcileIngestWorkflowName = "ReconcileIngestWorkflow"

// ReconcileScheduleID is the id of the Temporal Schedule that periodically
// fires ReconcileIngestWorkflow. Deterministic so the worker can upsert
// without duplicates across restarts.
const ReconcileScheduleID = "ingest-reconcile"

// ReconcileInput is the argument to ReconcileIngestWorkflow. Empty by
// default — the worker's config supplies thresholds and batch sizes via
// activity-level environment. A few fields are included here so operators
// can override at trigger time without changing config.
type ReconcileInput struct {
	// BatchSize caps how many submissions each run considers. Defaults
	// to the worker's config if zero.
	BatchSize int `json:"batchSize,omitempty"`
	// DryRun=true still scans and records what it *would* do, but skips
	// the corrective action (workflow restart, stalled event).
	DryRun bool `json:"dryRun,omitempty"`
}

// ReconcileReport is the workflow's return value — a compact summary for
// the Temporal UI and for any caller that triggered it ad-hoc.
type ReconcileReport struct {
	Scanned             int `json:"scanned"`
	OrphansRestarted    int `json:"orphansRestarted"`
	OrphansAlreadyLive  int `json:"orphansAlreadyLive"`
	OrphansInconsistent int `json:"orphansInconsistent"`
	Stalled             int `json:"stalled"`
	DryRun              bool `json:"dryRun,omitempty"`
}
