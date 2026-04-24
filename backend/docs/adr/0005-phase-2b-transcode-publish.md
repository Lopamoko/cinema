# ADR-0005 — Phase 2b: HLS ladder, thumbnails, publish

**Status:** Accepted
**Date:** 2026-04-24

## Context

Phase 2a stopped the workflow at `awaiting_review`: master pulled from
Arweave, probed, preview generated for a moderator. Phase 2b adds the
approval branch — transcode the master into an adaptive HLS ladder,
produce thumbnails, publish to the delivery layer, end at `published`.

## Decision

### Workflow continuation

The existing `IngestSubmissionWorkflow` is extended, not replaced. After
`awaiting_review` it blocks on a Temporal signal `moderation.decision`
(declared in `packages/contracts`). Branches:

- `approved=true`  → `approved` → `publishing` → transcode + thumbnails + master playlist → `published`
- `approved=false` → `MarkRejected(reason)` → end
- 14-day timeout → `failed` (no human decision) — a reconciler can resurface

Signal delivery is idempotent (Temporal de-duplicates via workflow run ID).
The Phase 3 moderation-api will send this signal; until then, the tiny
`cmd/moderate` CLI stands in so the flow is fully testable end-to-end.

### Ladder (no-upscale policy)

`internal/ladder` computes the target renditions from the probed source
height. Canonical rungs: 360p, 720p, 1080p, 2160p — with per-rung bitrates
chosen for OTT parity.

- A 1080p source → `[360p, 720p, 1080p]`
- A 720p source → `[360p, 720p]`
- A 540p source → `[360p]` only
- A sub-360p source → one "source" rung clamped to the original height

**We never upscale.** Upscaling inflates bytes, costs money, and the player
picks a lower rung that looks identical. A 360p floor is kept for
bandwidth-constrained clients; anything smaller than 360p is unusual enough
to treat as a single-rung special case.

### Transcode

One activity invocation per rendition, run in parallel via
`workflow.Future` aggregation. Per-rung:

- FFmpeg with libx264, profile `high`, preset `medium`, CBR-bounded VBR
  (maxrate ≈ 1.07 × target, bufsize = 2 × maxrate).
- HLS VOD mode, 6-second segments, keyframe interval forced to 6s so every
  segment starts on an IDR — a hard HLS requirement.
- Audio re-encoded to AAC at per-rung bitrate (128k @ 720p, 192k @ 2160p).
- Aspect ratio preserved via `scale=-2:H` (even widths for h.264).

A single rung failure fails the whole ladder. Partial ladders are a
silently worse experience (player picks a valid low-quality rung and
the viewer never sees the intended quality). We treat the ladder as
atomic: all or nothing.

### Master playlist

`GenerateMasterPlaylist` activity synthesizes a standards-compliant
`master.m3u8` from the successful rungs with `BANDWIDTH` and `NAME`
attributes. Deterministic string output lets the format be covered by a
regular Go unit test — no ffmpeg required.

Per-variant playlists live at `./{label}/playlist.m3u8` relative to the
master, keeping URL layouts intuitive:

```
{bucket}/{submissionID}/master.m3u8
{bucket}/{submissionID}/360p/playlist.m3u8
{bucket}/{submissionID}/360p/segment_00001.ts
{bucket}/{submissionID}/720p/playlist.m3u8
…
```

### Thumbnails and sprite

- **Posters**: 4 JPEGs at evenly spaced timestamps, skipping the first and
  last 2% of duration (title cards and credits tend to be bad posters).
- **Sprite**: a `10 × 10` grid of small frames (90px tiles) for scrubber
  preview in the player. Per-cell FPS is derived from duration so the grid
  covers the whole video. Sub-tile durations are clamped to ≤ 1 fps.

Thumbnail failures are **non-terminal**. The workflow logs a warning and
still transitions to `published`. Posters and sprites are a polish layer;
publishing without them is a degraded experience, not a broken one.
Ops can regenerate later via a separate workflow.

### Delivery abstraction

`internal/delivery` defines a `Publisher` interface. Two implementations:

- **`MinIOPublisher`** — production and dev default. Writes to
  `cinema-renditions` / `cinema-thumbnails` buckets with per-artifact
  `Cache-Control` headers (immutable long-TTL for segments, short TTL for
  playlists). Builds playback URLs from `DELIVERY_MINIO_PUBLIC_URL`.
- **`ThetaPublisher`** — **stub**. Returns an explicit "not implemented"
  error at publish time. Selecting `DELIVERY_BACKEND=theta` at startup
  also fails fast. Real Theta EdgeStore integration is blocked on
  production credentials; writing it against a mocked API without a sandbox
  creates surface area that's never exercised.

When Theta credentials arrive, `ThetaPublisher.PublishFile` is the single
method that needs to be filled in. The workflow, activities, and ladder
logic stay unchanged.

### Cache-Control policy

| Artifact                | Cache-Control                           |
| ----------------------- | --------------------------------------- |
| HLS `.ts` segment       | `public, max-age=31536000, immutable`   |
| Per-variant `.m3u8`     | `public, max-age=60`                    |
| `master.m3u8`           | `public, max-age=60`                    |
| Poster, sprite `.jpg`   | `public, max-age=86400`                 |

Segments are content-addressed at a stable URL — safe to cache forever.
Playlists must stay fresh so a rebuilt ladder (ops intervention) propagates.

### Retry policies

| Activity               | Max attempts | Notes                                 |
| ---------------------- | ------------ | ------------------------------------- |
| TranscodeRendition     | 3            | Network / disk transients             |
| GenerateMasterPlaylist | default (6)  | Tiny file, rarely fails               |
| GenerateThumbnails     | 3            | Non-terminal on final failure         |
| MarkRejected / MarkFailed | default   | DB hiccups                            |

Transcode timeout: 2h (StartToCloseTimeout) to cover slow 4K encodes on
CPU-only workers. Once GPU (NVENC) workers land, the timeout drops
significantly.

### What Phase 2b explicitly does NOT do

- **Theta integration** — stub only.
- **Moderation UI** — dev CLI only; Phase 3 replaces it.
- **Reward payout** on approval — Phase 5.
- **Reconciler for orphaned workflows / moderation timeouts** — Phase 2c.
- **WebVTT thumbnail index** alongside the sprite — Phase 2d polish.
- **GPU-accelerated transcoding** — Phase 2e (depends on GPU host class).
- **Subtitle extraction / external tracks** — Phase 2f.

## Consequences

- A `published` submission carries: master on Arweave (user-owned),
  master copy in MinIO staging (ephemeral), per-rendition HLS bundle in
  renditions bucket, 4 posters + 1 sprite in thumbnails bucket, a
  content-addressed `master.m3u8` URL that a player can consume directly.
- The workflow is now genuinely end-to-end: one Temporal workflow per
  submission, from Arweave intake through published HLS. Every step is
  durable and resumable.
- Adding the real moderation-api in Phase 3 is an additive change: it just
  sends the same signal the dev CLI sends today.
- Switching to Theta is a single-file change when credentials arrive.
