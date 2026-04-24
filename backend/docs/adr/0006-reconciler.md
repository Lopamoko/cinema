# ADR-0006 — Phase 2c: Reconciler for orphaned and stalled submissions

**Status:** Accepted
**Date:** 2026-04-24

## Context

In Phases 1–2b the happy path is: ingest-api persists a submission, starts a
Temporal workflow, the worker drives it to terminal state. Three failure
modes leave submissions stuck:

1. **Orphaned** — Temporal was unreachable when ingest-api tried to start
   the workflow. The submission is in `pending_download` but no workflow
   exists. Without intervention it sits forever.
2. **Stalled** — a workflow was started but a worker crash / Temporal
   history issue / partition left the state machine in `downloading`,
   `probing`, or `publishing` with no forward progress.
3. **Inconsistent** — a workflow completed but the submission is still in
   a non-terminal state. Usually a bug on our side.

## Decision

### Reconciler as a Temporal workflow

The reconciler is itself a workflow (`ReconcileIngestWorkflow`) running on
the same task queue as the main ingest workflow. Benefits over a standalone
cron binary:

- Durable: a reconcile run that crashes mid-sweep resumes from Temporal
  history instead of silently dropping.
- Visible: every run is a row in the Temporal UI with a `ReconcileReport`
  return value showing exactly what happened.
- Unified: no second deployable, no second scheduler, no second oncall.
- Idempotent: restarting a workflow uses the same deterministic ID
  (`contracts.WorkflowIDFor(submissionID)`) so double-runs are harmless.

### Schedule

A Temporal **Schedule** (id `ingest-reconcile`) fires the workflow every
`RECONCILE_SCHEDULE_INTERVAL` (default 10m). The worker upserts the
schedule at startup:

- First boot → creates the schedule.
- Subsequent boots → "already exists" is treated as success.
- Overlap policy = SKIP — if a previous run is still in flight, the next
  firing is skipped rather than queued.

Updating the interval is a manual operation today (`temporal schedule
delete` followed by worker restart). Automatic diff/apply is a future
enhancement; operators rarely change cadence, and skipping the complexity
keeps the boot path obvious.

### Per-orphan decision logic

For each `pending_download` row older than `RECONCILE_ORPHAN_AGE`
(default 5m):

| Workflow state (via DescribeWorkflowExecution) | Action                    |
| ---------------------------------------------- | ------------------------- |
| `Running`                                      | skip (Temporal owns it)   |
| `NotFound` / `Failed` / `Terminated` / `Canceled` / `TimedOut` | restart |
| `Completed`                                    | record inconsistency      |
| describe error                                 | restart (fail-safe)       |

**Why fail-safe on describe error:** a transient Temporal API glitch that
blocks describe is exactly when a fresh start is most valuable. Temporal's
ID-reuse policy acts as a guard — if a live workflow did exist and we
collided, ExecuteWorkflow returns `WorkflowExecutionAlreadyStarted`,
which the activity treats as success.

**Why Completed + non-terminal-status → inconsistency, not restart:**
a Completed workflow would have set the status before returning. Restarting
risks double-transcoding / double-publishing. Surfacing to operators
preserves the audit trail without compounding the problem.

### Stalled submissions: surface only

For each row in `downloading`/`probing`/`publishing` older than
`RECONCILE_STALL_AGE` (default 2h), the reconciler appends a
`reconcile.stalled` event to `submission_events` and **does nothing else**.

Rationale: in-flight workflows may be performing legitimate long-running
work (4K encode on CPU workers, slow Arweave gateway). Restarting them
would cause duplicate MinIO writes and potentially duplicate payouts. A
human operator, armed with the audit trail, makes the call to
`temporal workflow terminate` + manual restart.

### Idempotency

- **Restart** uses `WorkflowIDReusePolicy = ALLOW_DUPLICATE`. If the
  previous run was Failed, a new run starts. If by race it is Running,
  Temporal returns `AlreadyStarted` which the activity treats as benign.
- **Audit events** are append-only in `submission_events`. A submission
  that shows up in three consecutive reconcile runs gets three
  `reconcile.stalled` events; that is load-bearing signal for ops, not
  noise.
- **The reconcile workflow itself** runs with `OVERLAP_POLICY_SKIP`,
  preventing pile-ups when a sweep takes longer than the schedule
  interval.

### Dry run

`ReconcileInput.DryRun = true` counts intended actions and returns the
report, but skips the side-effect calls (`RestartIngestWorkflow`,
`SurfaceStalled`, `RecordInconsistency`). Useful for validating threshold
changes before committing to them.

`cmd/reconcile --dry-run` wraps this for operators.

### Ad-hoc runs: cmd/reconcile

A tiny CLI dials Temporal, starts the workflow with a unique id
(`ingest-reconcile-adhoc-<nanos>`), waits up to 30s for completion,
prints the `ReconcileReport` as JSON. Used for incident response.

### What Phase 2c explicitly does NOT do

- **Restart stalled in-flight workflows.** Too risky; human judgment
  required.
- **Cancel zombie workflows.** Same reason.
- **Email/Slack operator alerts.** Phase 5 observability layer will
  subscribe to the `reconcile.stalled` / `reconcile.inconsistent` event
  types.
- **Batch larger than `RECONCILE_BATCH_SIZE` (100).** Capping keeps a
  sweep bounded; a genuine backlog surfaces via repeated runs.
- **Reconcile pre-commit Arweave submissions** (where ingest-api itself
  never even persisted). Those are purely client-side state and there is
  nothing for us to reconcile.

## Consequences

- An ingest-api instance that crashes right after DB commit but before
  Temporal start no longer strands the submission; the reconciler picks
  it up within 10 minutes.
- Temporal cluster wipes (dev reset, regional failover) result in a wave
  of "restart" actions; the reconciler handles this cleanly thanks to
  idempotent workflow IDs.
- Stuck submissions produce a growing trail of `reconcile.stalled` events
  — a natural signal for admin UI / alerting to consume.
- Adding a new recoverable state (e.g. a Phase-4 payout step that can
  orphan between approve and payout) is additive: a new `FindX` activity
  + a new branch in the workflow + a new event type.
