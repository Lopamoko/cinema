# ADR-0007 — Phase 3: moderation-api (NestJS)

**Status:** Accepted
**Date:** 2026-04-24

## Context

Phases 1–2 produced an end-to-end ingest pipeline that ends at
`awaiting_review`, then resumes on a Temporal signal `moderation.decision`.
In Phase 2b/2c that signal was sent by a dev CLI (`cmd/moderate`). Phase 3
replaces it with a real HTTP service moderators can use — either directly
via `curl` / admin UI today, or through a richer front-end later.

## Decision

### NestJS + Node, not Go

The moderation service is a *thin* HTTP layer over existing domain state.
Velocity of iteration (DTO validation, OpenAPI, role guards, JWT
verification, pagination) matters more than raw throughput. NestJS provides
all of these out of the box with battle-tested libraries.

Domain-heavy workers (ingest, transcode, reconcile) remain in Go where
concurrency and OS-level I/O matter. Splitting runtimes by what each
service *actually does* beats "one language to rule them all".

### Read-dominant projection

moderation-api **reads** from the shared Postgres schema owned by
ingest-api + ingest-worker. The only table it writes to is
`submission_events`, which is append-only by design (ADR-0002). State
transitions happen inside the Temporal workflow — the moderator decision
arrives through a signal, not a direct DB mutation.

This keeps the ownership model honest: one writer per state machine. A
future bug in moderation-api cannot corrupt the state enum; the workflow
is the single source of truth.

Consequences:

- No migrations own by moderation-api. Any schema evolution goes through
  `db/migrations/` via the goose runner in `apps/dbctl`.
- No TypeORM / Prisma. Raw `pg` + explicit SQL — forty lines of
  repository code vs. an ORM that assumes ownership.

### Authentication: Keycloak OIDC

- JWKS-verified JWT, bearer token in `Authorization` header.
- `iss` pinned to the realm; `aud` pinned to `moderation-api`.
- Roles pulled from both `realm_access.roles` and
  `resource_access[client].roles`, flattened for guard simplicity.
- Global `JwtAuthGuard` means every route is authenticated by default;
  `/healthz` and `/readyz` opt out via `@Public()`.
- Dev switch `MODERATION_API_AUTH_DISABLED=true` attaches a stub
  principal so curl-based smoke tests work without a Keycloak stack.
  **Never** set in prod — docker-compose default leaves it on for
  local-first ergonomics; the deploy pipeline must override.

### Authorization: role-based

Every moderation route requires `moderator` OR `admin`. Stackable:

```ts
@Roles(ROLE_MODERATOR, ROLE_ADMIN)
@Controller({ path: 'moderation/submissions', version: '1' })
```

Additional roles (e.g. `auditor` for read-only) are a one-line change on
the controller when the product calls for it.

### State-machine guard before signaling

Approvals / rejections require the submission to currently be in
`awaiting_review`. Any other state returns 409 Conflict:

- `pending_download` — ingest workflow hasn't produced a preview yet
- `downloading` / `probing` / `publishing` — in flight
- `rejected` / `approved` / `published` / `invalid_media` / `failed` —
  already terminal

This prevents a moderator double-click from racing the Temporal workflow.
The check is advisory (the workflow's own signal handler also only acts
while awaiting), but emitting a clean 409 is much better UX than a
200 that silently does nothing.

### Temporal signal, not HTTP state mutation

`signalDecision()` sends `moderation.decision` to the deterministic
workflow ID `contracts.WorkflowIDFor(submissionId)`. If Temporal reports
the workflow is unknown (e.g. moderation-timeout already fired), we
surface a 404 — the moderator can revisit the admin UI to see the
submission's actual terminal state.

### Audit

Every approve/reject writes a `moderation.approved` or `moderation.rejected`
event with the moderator's Keycloak `sub` + username and the note/reason.
`submission_events` is append-only, so this history is load-bearing for
compliance and for the "who touched what" column in admin UIs.

### API surface (v1)

| Method | Path                                         | Roles               |
| ------ | -------------------------------------------- | ------------------- |
| GET    | `/healthz`                                   | public              |
| GET    | `/readyz`                                    | public              |
| GET    | `/docs`                                      | public (Swagger UI) |
| GET    | `/v1/moderation/submissions`                 | moderator / admin   |
| GET    | `/v1/moderation/submissions/:id`             | moderator / admin   |
| POST   | `/v1/moderation/submissions/:id/approve`     | moderator / admin   |
| POST   | `/v1/moderation/submissions/:id/reject`      | moderator / admin   |

Queue pagination is cursor-based on `created_at DESC` with a default limit
of 20, capped at 100. Status filter defaults to `awaiting_review` and
accepts the small set of statuses a moderator might want to inspect
(published / rejected / failed) — not the in-flight transients, which
would flash through on a typical list.

### What Phase 3 explicitly does NOT do

- **Admin UI.** Separate frontend concern.
- **WebSocket live-updates** for the queue. Polling is fine for the
  volume a moderation team handles.
- **Bulk actions** (approve/reject N at a time). Deliberate — each
  decision is a human call with a personal audit footprint.
- **Playback of the preview through this API.** MinIO URLs come back in
  the detail payload; the admin UI loads them directly.
- **`content-gateway` integration** for signed rendition URLs. Phase 4.
- **Reward payout trigger on approve.** Phase 5.

## Consequences

- A moderator logs into Keycloak, gets a JWT, sees the queue, decides.
  The ingest workflow resumes automatically; no manual Temporal CLI.
- `cmd/moderate` stays around as a break-glass tool for ops incidents.
- Adding a new decision verb (e.g. "quarantine for legal review")
  requires a new signal name in `packages/contracts`, a corresponding
  workflow branch, and a new endpoint here. No coupling between TS and
  Go beyond the three-field payload interface.
- `MODERATION_API_AUTH_DISABLED=true` in `.env.example` is deliberate
  for developer ergonomics. Production deploys must flip it off and
  point `MODERATION_API_OIDC_ISSUER` at the real realm URL.
