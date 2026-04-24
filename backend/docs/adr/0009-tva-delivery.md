# ADR-0009 — Phase 4b: Theta Video API as delivery backend

**Status:** Accepted
**Date:** 2026-04-24

## Context

Phase 2b and Phase 4a built a self-contained delivery stack: we transcode
masters locally into an HLS ladder, upload segments to MinIO, and serve
them through `content-gateway` with signed session tokens. That works —
but it puts every playback byte on our infrastructure, priced in USD.

Theta's economic model (subscription-funded, creator-revshare, minimal
admin) pulls toward a delivery layer priced in TFUEL and backed by a
decentralized edge CDN. Theta Video API (TVA) is the product that fits.

## Decision

### Topology

Add TVA as a **second delivery backend**, selected per-submission at
workflow-start time by the `DeliveryBackend` field on
`contracts.IngestSubmissionInput`. MinIO remains the default.

```
ingest-api sees DELIVERY_BACKEND config → passes value into workflow input
                                               │
                                               ▼
                         ingest-worker workflow branches on the input
                         ┌──────────────┴──────────────┐
                         ▼                             ▼
                    backend="minio"               backend="tva"
                    ───────────────               ───────────────
                 local FFmpeg ladder            UploadToTVA
                 + thumbnails                   (MinIO staging → TVA)
                 + master playlist              WaitForTVATranscode
                 → content-gateway              (poll until success)
                                                RecordTVAArtifact
                                                (storage_backend='tva')
                                                → Theta CDN
```

No schema changes — `submission_artifacts.storage_backend` already
accepts arbitrary string values. The `master_playlist` row is the only
artifact written by the TVA path; there are no per-rendition rows on
that side because Theta owns the ladder.

### Content-gateway session branching

`POST /v1/playback/sessions` reads the submission's `master_playlist`
artifact and decides what URL to return:

- `storage_backend=minio` → rewritten gateway URL with session token
  (unchanged from Phase 4a).
- `storage_backend=tva` → direct Theta CDN URL
  `{TVA_PLAYBACK_BASE}/{video_id}/master.m3u8`. No proxying, no segment
  rewriting — Theta's edge serves everything.

The session token is still minted in both cases. For MinIO it gates
every playlist/segment fetch. For TVA it is not carried by the player,
but is returned in the API response so Phase 5's view-tracking can log
the session id against analytics.

### Workflow shape

The `runMinIODeliveryPath` and `runTVADeliveryPath` helpers are mutually
exclusive within one workflow run — the backend is pinned at workflow
start. Temporal replay stays deterministic even if the config flips
mid-flight: the input carries the backend, we never read config inside
workflow code.

Retry policies mirror the character of each activity:

| Activity               | Max attempts | Rationale |
| ---------------------- | ------------ | --------- |
| UploadToTVA            | 3            | Transient HTTP/network failures; exponential backoff; heartbeats every 15s during long multi-GB PUT |
| WaitForTVATranscode    | 1            | Internal polling loop; Temporal's own retry would restart polling from zero |
| RecordTVAArtifact      | default (6)  | Tiny DB INSERT, rarely fails |

### Failure mapping

TVA has its own terminal state for "this master cannot be encoded"
(`state=error`). `WaitForTVATranscode` returns `ErrTVATranscodeFailed`.
The workflow catches it and transitions to `invalid_media` with a
user-friendly reason — same UX as our local ffprobe rejection.

System-level TVA errors (API down, auth expired, timeout) propagate as
regular errors → `failed` → reconciler eventually picks up.

### Credentials handling

- `.env.local` holds `TVA_SA_ID` + `TVA_SA_SECRET`. Gitignored by the
  repo's root `.gitignore`.
- `.env.example` shows the env names with empty values — placeholders
  only, no secrets.
- Worker boots only register TVA activities when both creds are present.
  A worker without TVA creds still handles MinIO submissions.
- Selecting `DELIVERY_BACKEND=tva` without creds is a hard boot-time
  error, not a runtime surprise.
- HTTP client **never** logs creds or the presigned upload URL (which is
  itself a short-lived write token).

### Backward compatibility

- Empty `DeliveryBackend` in workflow input defaults to `minio`.
- Pre-4b submissions currently in flight keep their original execution
  path because their workflow input was serialized without the field.
- Switching the env flag affects only new submissions; existing
  `master_playlist` artifacts keep serving from wherever they were
  stored.

## Consequences

- Delivery cost shifts from USD (CloudFront/MinIO egress) to TFUEL
  (Theta Edge Network). Aligned with the platform's self-sustaining
  economic thesis.
- We keep MinIO path as first-class fallback. If Theta is unreachable
  or a submission needs DRM (Phase 5), we can route per-submission by
  changing the value passed into `IngestSubmissionInput`.
- Theta owns transcoding for TVA-backed content. We lose fine-grained
  ladder control (CRF, presets) on that path. Known trade-off; if a
  specific submission needs custom presets (festival/film-fest master),
  we can override `DeliveryBackend=minio` for that one.
- Adding a third backend later (e.g. EdgeStore S3, a custom Theta Edge
  Node cluster) is a localized change: new activity set + a new
  workflow branch + a new session-URL builder.

### What Phase 4b explicitly does NOT do

- **DRM for TVA-backed content.** TVA supports it via `playback_policy`
  (we set `"public"` today). When we introduce paid content, flip to a
  DRM policy and add a signing path for playback URLs.
- **View counting against TVA.** TVA-backed playback skips our gateway,
  so Phase 5 view-tracking needs a client-side beacon (browser sends
  a "playback started" request to our analytics endpoint). Out of scope
  for 4b.
- **Backfill existing MinIO-backed submissions to TVA.** A migration
  activity could do it — deferred until there's a reason (storage cost
  pressure, CDN performance gap).
- **Our own Theta Edge Node deployment.** That would provide TFUEL
  earnings to offset delivery costs but is a separate operational
  project; the existing Theta-provided edge is sufficient for launch.
