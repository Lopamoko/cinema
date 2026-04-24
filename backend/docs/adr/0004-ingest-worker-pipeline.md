# ADR-0004 — Ingest worker: durable pipeline to awaiting_review

**Status:** Accepted
**Date:** 2026-04-24

## Context

ADR-0001 committed us to Temporal for multi-step durable workflows. Phase 1
persisted submissions. Phase 2a adds the worker that takes a submission from
`pending_download` through download/probe/preview to `awaiting_review`
(ready for human moderation). HLS ladder and Theta publication are Phase 2b.

## Decision

### Process shape

Two Go binaries share the submission domain:

- **ingest-api** — owns inbound HTTP, DB writes for submission creation, and
  the Temporal client that starts workflows.
- **ingest-worker** — owns workflow and activity execution, FFmpeg tooling,
  MinIO writes.

They share only:

- The Postgres database.
- The MinIO staging bucket.
- A tiny pure-Go module `packages/contracts` that holds the Temporal task
  queue name, workflow name, and input struct. No runtime deps — impossible
  to accidentally import domain logic.

### Workflow shape

```
IngestSubmissionWorkflow(submissionID, arweaveTxID)
  ├─ SetStatus(downloading)
  ├─ DownloadMaster        → master_staging artifact in MinIO
  ├─ SetStatus(probing)
  ├─ Probe                 → submissions.probe_result populated
  │     └─ ErrInvalidMedia → MarkInvalidMedia; workflow finishes cleanly
  ├─ GeneratePreview       → preview artifact in MinIO (360p + watermark)
  └─ SetStatus(awaiting_review)
```

Retry policy is configured per-activity:

- Download / preview: exponential backoff, up to 3–6 attempts. Network and
  MinIO blips are transient.
- Probe: **1 attempt**. ffprobe's verdict is deterministic — retries do not
  help and waste moderator time.
- Status activities: default backoff. DB glitches are rare and recoverable.

### Idempotency

- Workflow ID = `ingest-submission-{submissionID}`. A retry of submission
  create (dedup'd by our unique `(wallet_id, arweave_tx_id)` constraint) also
  produces an idempotent workflow start; Temporal returns
  `WorkflowExecutionAlreadyStarted` which ingest-api treats as success.
- Activities re-run safely:
  - MinIO PUT overwrites by key.
  - `submission_artifacts` has `ON CONFLICT (submission_id, type) DO UPDATE`.
  - Status SET is the same whether run once or five times.
  - `submission_events` is append-only; retried events surface operational
    truth ("we tried download twice") which is a feature for ops, not a bug.

### Failure modes → DB state

| Activity failure                     | Terminal DB state  | Notes                                 |
| ------------------------------------ | ------------------ | ------------------------------------- |
| Download exceeds retry budget        | `failed`           | Operator runs reconciler / manual fix |
| ffprobe rejects file                 | `invalid_media`    | User notified; workflow "succeeds"    |
| Preview fails after all retries      | `failed`           | Operator re-triggers workflow         |
| Status transition fails              | `failed`           | Rare; DB is down                      |

`failed` is recoverable in principle — an operator can re-run the workflow.
`invalid_media` is terminal: the master is broken, not the worker.

### Heartbeats

`DownloadMaster` heartbeats every 15s while bytes are flowing. This lets us
set a long `StartToCloseTimeout` (1h) without worrying that a slow-but-alive
download looks dead to Temporal. Preview's `GeneratePreview` piggybacks on a
30s heartbeat timeout; ffmpeg progress parsing is deferred to Phase 2b when
ladder transcodes take minutes.

### Environment reliance

- **ffmpeg + ffprobe** must be on PATH where the worker runs. The production
  Dockerfile bakes them in. In local dev, `brew install ffmpeg` (macOS) or
  `apt-get install ffmpeg` (Linux). Tests that need ffmpeg skip cleanly if
  the binaries are missing.
- **Temporal, MinIO, Postgres** reachable at the endpoints in
  `.env.example`. Compose stack provides all three.

### What Phase 2a explicitly does NOT do

- HLS ladder (360/720/1080/4K), thumbnails, sprite — Phase 2b.
- Push to Theta EdgeStore — Phase 2b.
- Moderation HTTP API + review signal — Phase 3.
- Reward payout — Phase 5.
- A reconciler that finds orphaned `pending_download` submissions (workflow
  start failed at ingest-api time) — currently logged only; reconciler is
  Phase 2c.

State machine already holds the enum values for every phase so migrations
stay small.

## Consequences

- A submission that reaches `awaiting_review` has: a stored master, a probed
  metadata record, and a playable low-res watermarked preview — everything
  a moderator needs to make a yes/no call in Phase 3.
- The worker can scale horizontally; Temporal balances activities across
  workers via the task queue.
- If Temporal is unreachable at submission-create time, ingest-api persists
  the submission and logs `workflow.start_failed`. The submission sits in
  `pending_download` until the reconciler (Phase 2c) picks it up.
- Two Go modules now share one DB schema. A future phase extracting a
  `packages/dbx` for schema types is plausible but not needed yet — copying
  40 LOC is cheaper than a premature abstraction today.
