# ADR-0008 — Phase 4: content-gateway (signed playback)

**Status:** Accepted
**Date:** 2026-04-24

## Context

Phases 1–3 end at `published`: master + HLS ladder + thumbnails live in
MinIO. Phase 4 adds a user-facing service that turns a published
submission into a playable HLS URL — with access control — for the web
player to consume.

## Decision

### Session token model

A client asks for a playback session (`POST /v1/playback/sessions`) with
a submission id. content-gateway verifies the submission is `published`,
mints an HMAC-SHA256 signed session token, and returns a URL to the
master playlist carrying that token:

```
{
  "token": "eyJ...base64url.signature",
  "masterPlaylistUrl": "http://gateway/v1/playback/{subId}/master.m3u8?t=eyJ..."
}
```

The token is:

- **Self-contained** — claims `{sid, uid, exp, nonce}` live in the payload;
  the server stores no session state. Horizontal scaling is trivial.
- **URL-safe** — base64url JSON body + signature joined by a literal `.`.
  Embeds into query strings without escaping.
- **Submission-bound** — `VerifyFor(token, submissionId)` checks the
  token's `sid` claim matches the URL's submission id. A leaked token for
  one film can't be used to play another.
- **Expiring** — default 6h TTL covers pause/resume viewing without leaking
  permanent links.
- **Viewer-bindable** — the optional `uid` claim embeds a viewer identity.
  Phase 5 paid/gated content will populate it; Phase 4 defaults to empty
  for anonymous playback of public content.

### Playlist rewriting

The worker uploaded the master playlist with relative URIs
(`720p/playlist.m3u8`) assuming it's served directly from the MinIO
bucket root. Content-gateway intercepts and rewrites every URI so the
player loops back through us for every sub-fetch:

```
master.m3u8 variant URI     → http://gateway/v1/playback/{sub}/{label}/playlist.m3u8?t=<token>
variant.m3u8 segment URI    → http://gateway/v1/playback/{sub}/{label}/{segment}?t=<token>
```

This forces every byte through the access check (`VerifyFor`) without
any CDN-specific signed-URL config.

The rewriter is implemented as a small line-oriented scanner (see
`internal/playlist/rewrite.go`) that handles:

- Bare URI lines (segment / variant references).
- `URI="..."` attributes on `EXT-X-KEY`, `EXT-X-MAP`, `EXT-X-SESSION-KEY`
  — needed once we add AES-128 HLS encryption (Phase 5).
- CRLF-line-ending inputs.

### Segment streaming with Range support

HLS players seek mid-segment. A gateway that doesn't honour `Range`
headers stalls the player. Our segment handler:

1. Verifies the token against the URL's submission id.
2. Parses the `Range: bytes=N-M` header (single range — multipart isn't
   used in HLS).
3. `StatObject` the MinIO key once to learn the total size.
4. `GetObject` with the range, streams through to the client.
5. Emits `206 Partial Content`, `Content-Range: bytes N-M/total`,
   `Accept-Ranges: bytes`, and `Content-Type: video/mp2t`.

Clamps the upper bound to `total-1` so an over-asking player doesn't
break the Content-Range response.

### Entitlement

The repository's `Lookup()` enforces a single gate today:
`submission.status = 'published'`. Anything else returns
`ErrNotPlayable`, which maps to `409 Conflict`. Extending to per-user
entitlement (subscription tier, NFT ownership, purchase) is a matter of
adding joins + predicates in `Lookup()` while the HTTP surface stays
identical.

### Path-traversal defence

The segment handler accepts a URL-path segment name from the player.
`safeSegmentName` rejects anything containing `/`, `\`, or just `.` /
`..`. Combined with the fact that the segment key is built under
`path.Dir(variantKey)`, a `segment_00001.ts` → `720p/segment_00001.ts`
mapping is the only traversable shape.

### Error → HTTP

| Condition                         | Status | Code              |
| --------------------------------- | ------ | ----------------- |
| Unknown submission                | 404    | `not_found`       |
| Submission not `published`        | 409    | `not_playable`    |
| `master_playlist` artifact absent | 500    | `no_master`       |
| Invalid / tampered token          | 401    | `invalid_token`   |
| Expired token                     | 401    | `session_expired` |
| Token's `sid` mismatches URL      | 401    | `invalid_token`   |
| Range parse failure               | 500    | `internal`        |

### Authenticated session creation — future, not now

`POST /v1/playback/sessions` is currently anonymous (public-content
assumption). When paid tiers land, this endpoint is where we attach an
authn middleware (OIDC bearer → user id). The token signer already
accepts a `viewerID` to encode it into the claim.

### Why content-gateway proxies segments instead of redirecting

Two alternatives exist:

1. **Pre-signed MinIO URLs** in the rewritten playlist — the player
   fetches bytes directly from MinIO. Cheap but leaks the MinIO host; our
   access decisions disappear the moment the URL is signed.
2. **302 redirect** from content-gateway to a pre-signed URL per segment
   — doubles the request count with no real benefit.

Proxying through us keeps one choke-point for access control, header
rewriting, and — when Theta lands — backend routing. Throughput is fine:
a small Go service happily saturates several Gbps of byte-copying.

### Theta support — still stub

`storage_backend` on each artifact row already distinguishes `minio` vs
(future) `theta`. content-gateway reads the value but Phase 4a only
handles `minio`. When Theta publishing lands (Phase 4b), the handler
gets one new branch: if `backend == "theta"` return a `302` to the
Theta edge URL, letting Theta's own CDN serve the bytes.

## What Phase 4a explicitly does NOT do

- **Real Theta integration** — `ThetaPublisher` is still a stub in
  ingest-worker (ADR-0005). Same on this side: no Theta delivery code
  path tested with real creds.
- **DRM (Widevine/FairPlay)** — needs licensing deals, Phase 5+.
- **HLS encryption (AES-128)** — the rewriter supports it, but key
  provisioning flow is out of scope.
- **Subscription / NFT entitlement** — single `status='published'` gate.
- **Multi-CDN fronting / shield caching** — single-origin dev deploy.
- **Thumbnails / sprite endpoints** — admin UI pulls them directly from
  the thumbnails bucket (public).
- **Subtitle tracks (WebVTT).**

## Consequences

- A player needs exactly one API call (`POST /sessions`) to start
  playback. Every subsequent fetch carries the token — the gateway is
  the single policy point.
- Session tokens are stateless — no Redis, no DB session table.
  Rotating `CONTENT_GATEWAY_SIGNING_KEY` invalidates every live session
  on the fly (fine for incident response).
- Adding Theta delivery is a localized change: one new branch in the
  segment handler + the Phase 2b publisher implementation.
- Adding authenticated / paid playback is a localized change: one auth
  middleware on `POST /sessions` + a richer `Lookup()` predicate. The
  token machinery already carries `uid`.
