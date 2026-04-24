# Cinema Backend

Backend for the next-gen decentralized cinema. Bounded context: `content-ingest` —
user-submitted video content committed to Arweave, moderated, transcoded, and
delivered via Theta EdgeCDN.

> Quality first. Zero tolerance for half-finished implementations or sloppy corner cases.

## Architecture at a glance

```
[User Wallet + Irys]  →  [Arweave]           (bytes never touch our backend)
           │
           │ TX ID + SIWE signature
           ▼
[ingest-api]  →  [Temporal]  →  [transcoder-worker]
      │                              │
      ▼                              ▼
 [Postgres]                    [Theta EdgeStore]
      │                              │
      ▼                              ▼
 [moderation-api]            [content-gateway]  →  signed HLS URLs
```

Key principle: our backend is a **metadata & delivery gateway**. Raw user uploads
go straight to Arweave via the user's own wallet — we never act as a distribution
channel for unmoderated bytes.

## Services

| Service          | Lang    | Phase | Purpose                                                     |
| ---------------- | ------- | ----- | ----------------------------------------------------------- |
| `ingest-api`     | Go      | 1     | Accept Arweave TX submissions, verify SIWE signatures       |
| `ingest-worker`  | Go      | 2a    | Download master, ffprobe, generate moderator preview        |
| `ingest-worker`  | Go      | 2b    | HLS ladder, thumbnails, master playlist → MinIO (Theta stub) |
| `ingest-worker`  | Go      | 2c    | Scheduled reconciler — restarts orphans, surfaces stalls    |
| `cmd/moderate`   | Go      | 2b    | Dev CLI: send moderation.decision signal to Temporal        |
| `cmd/reconcile`  | Go      | 2c    | Dev/ops CLI: trigger an immediate reconcile sweep           |
| `moderation-api` | NestJS  | 3     | Review queue HTTP API, Keycloak-guarded, signals workflows  |
| `content-gateway`| Go      | 4a    | Signed HLS sessions, playlist rewrite, segment streaming    |
| `content-gateway`| Go      | 4b    | TVA backend + Theta CDN redirect                            |
| `catalog-api`    | Go      | 7a    | AniList catalog sync + search + detail endpoints            |

## Local development

```bash
make up-core              # start Postgres + Redis (enough for Phase 1 ingest-api)
make migrate-up           # apply DB schema

# Phase 1 only (no workflow):
make dev-ingest           # run ingest-api against the dev infra

# Phase 2a (ingest-api + worker + Temporal + MinIO):
make up                   # start the full stack
make dev-ingest-temporal  # ingest-api with Temporal enabled
make dev-worker           # ingest-worker (needs ffmpeg/ffprobe on PATH)

make test                 # run all Go tests (integration suites skip if infra is down)
make test-e2e             # bring full infra up, migrate, run full suite
make build-ingest         # produce bin/ingest-api
make build-worker         # produce bin/ingest-worker

make logs                 # tail infra
make down                 # stop (keep volumes)
make nuke                 # stop + delete volumes (destructive)
```

Prereqs for Phase 2a/2b locally: `ffmpeg` and `ffprobe` on PATH
(`brew install ffmpeg`). The worker Dockerfile bakes them in for deployment.

Phase 2b dev loop:

```bash
# 1. Bring up the stack (Temporal, MinIO, PG, Redis, …)
make up
make migrate-up

# 2. Start the worker and ingest-api in two shells
make dev-worker
make dev-ingest-temporal

# 3. Submit a video through ingest-api /v1/submissions (SIWE + Arweave tx).
#    Workflow runs probe + preview, status lands in awaiting_review.

# 4. Approve from the CLI — stand-in for Phase 3 moderation-api:
make moderate-approve SUBMISSION=<uuid>
# or
make moderate-reject  SUBMISSION=<uuid> REASON='inappropriate content'

# 5. The reconciler runs automatically every 10 minutes via a Temporal Schedule.
#    To trigger an immediate sweep (e.g. after a Temporal restart):
make reconcile
make reconcile-dry          # scan + report without acting
```

### Phase 3 — moderation-api

```bash
make moderation-install     # first time
make keycloak-import-realm  # seeds the `cinema` realm (alice / bob dev users)
make dev-moderation         # starts NestJS on :8100 (auto-reload)

# In dev, auth is disabled by default; curl works straight up:
curl 'http://localhost:8100/v1/moderation/submissions?status=awaiting_review'
curl -X POST http://localhost:8100/v1/moderation/submissions/<uuid>/approve \
  -H 'content-type: application/json' -d '{"note":"looks good"}'

# Swagger UI: http://localhost:8100/docs

make moderation-test        # unit tests
make moderation-test-e2e    # e2e (needs Postgres + Temporal up)
```

### Phase 4a — content-gateway

```bash
make dev-gateway            # starts Go service on :8200

# Request a playback session for a published submission:
curl -X POST http://localhost:8200/v1/playback/sessions \
  -H 'content-type: application/json' \
  -d '{"submissionId":"<uuid>"}'
# → { "token": "...", "masterPlaylistUrl": "http://localhost:8200/v1/playback/<uuid>/master.m3u8?t=..." }

# Feed masterPlaylistUrl into any HLS player (hls.js, VLC, Safari native).
# The gateway rewrites variant + segment URIs so every fetch loops back
# through it with the session token, enforcing the `published` gate.

make gateway-test           # unit + integration tests
```

In prod, set `CONTENT_GATEWAY_SIGNING_KEY` to a rotated random 32+ byte
value. Rotating invalidates every live session — useful for incident
response.

### Phase 7a — catalog-api

```bash
# Postgres + Meilisearch + Temporal must be up:
make up

make dev-catalog             # starts catalog-api on :8300 + Temporal worker
make catalog-sync PAGES=5    # ad-hoc AniList sync (~250 titles)

curl http://localhost:8300/v1/catalog/featured?kind=anime&limit=10
curl 'http://localhost:8300/v1/catalog/search?q=spirited'
curl http://localhost:8300/v1/catalog/titles/<uuid>
```

The daily Temporal Schedule fires the sync automatically once the
service has booted once. The frontend's Home page pulls featured
titles from this API via `app/src/data/api.ts`.

Dev ports live in the 58xxx range (see `.env.example`) to avoid clashing with
other local Docker stacks. First run copies `.env.example` to `.env` — edit
that file to override anything.

## Repo layout

```
backend/
├── apps/
│   ├── ingest-api/       # Go service — submission intake & signature verification
│   ├── ingest-worker/    # Go service — ingest/transcode/publish/reconcile (Temporal)
│   ├── moderation-api/   # NestJS service — review queue HTTP + Keycloak guard
│   ├── content-gateway/  # Go service — signed HLS playback sessions
│   ├── catalog-api/      # Go service — AniList catalog sync + search + detail
│   └── dbctl/            # Go tool — goose-based migration runner
├── packages/
│   └── contracts/        # Shared Temporal task queue + workflow name + input types
├── db/
│   └── migrations/       # goose SQL migrations (shared across services)
├── infra/
│   └── keycloak/         # Dev realm JSON imported via `make keycloak-import-realm`
├── docs/
│   └── adr/              # architecture decision records
├── scripts/
├── docker-compose.yml
├── go.work
└── Makefile
```

See [docs/adr/](./docs/adr/) for architecture decisions.

## API surface (Phase 1)

| Method | Path                        | Purpose                                   |
| ------ | --------------------------- | ----------------------------------------- |
| GET    | `/healthz`                  | Liveness                                  |
| GET    | `/readyz`                   | Readiness (stub; deps checks coming)      |
| POST   | `/v1/submissions/nonce`     | Issue single-use SIWE nonce per wallet    |
| POST   | `/v1/submissions/`          | Submit Arweave tx for moderation          |
| GET    | `/v1/submissions/{id}`      | Read a submission by id                   |

See [docs/adr/0003-submission-hardening.md](./docs/adr/0003-submission-hardening.md)
for exact validation order and error mapping.
