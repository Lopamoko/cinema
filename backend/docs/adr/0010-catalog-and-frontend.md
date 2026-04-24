# ADR-0010 — Phase 7a: public catalog + frontend wiring

**Status:** Accepted
**Date:** 2026-04-24

## Context

The product pivots from "upload-only cinema" to "catalog-first cinema":
users browse a curated library of films / series / anime, and when a
rightsholder has uploaded the master to Arweave the same title becomes
playable. Everything else is metadata-only.

Requirements:

- **Free, no-API-key sources** for movie / TV / anime metadata.
- Real data driving the existing React frontend in `app/` — no more
  `mockData.ts` for the Home page.
- Schema that links user-uploaded `submissions` to catalog entries
  when a rightsholder claim is verified (Phase 8).

## Decision

### Data sources

| Kind   | Source                     | Auth | Rate limit |
| ------ | -------------------------- | ---- | ---------- |
| Anime  | AniList GraphQL            | none | 90 rpm    |
| Series | TVmaze REST *(Phase 7b)*   | none | 20 per 10s |
| Movies | Wikidata SPARQL *(Phase 7c)* | none | 60 qpm  |

Phase 7a ships **AniList only**. One source is enough to populate Home
+ Search + Detail for anime, validating the whole pipeline before we
expand. Adding TVmaze/Wikidata is a new client + mapper; the workflow
and repository stay unchanged.

### Schema

Separate `catalog_*` tables rather than folding metadata into
`submissions`. Rationale:

- **Scale mismatch.** Submissions: 10³–10⁴ per year. Catalog:
  ~10⁶ titles once all three sources run. Same table would put a tiny
  high-churn set next to a huge low-churn index.
- **Ownership.** Catalog is replaceable (we can wipe + resync). Submissions
  are user-sovereign state we must never lose.
- **Sources drift.** AniList/Wikidata change schemas on their own
  cadence; keeping catalog_titles explicitly "externally-sourced"
  makes schema evolution a non-coupling concern.

Primary tables:

- `catalog_titles` — canonical row, one per `(external_source, external_id)`
- `catalog_genres` + `catalog_title_genres` — first-class for chip/filter UI
- `catalog_people` + `catalog_title_people` — directors, cast, voice, studios
- `catalog_images` — posters/backdrops/screenshots

Linkage:

- `submissions.claimed_catalog_title_id` UUID → `catalog_titles.id`
  nullable. Populated at submission time by the uploader's claim;
  validated at moderation time by a human (Phase 8).

### Sync shape

One Temporal workflow `CatalogSyncWorkflow` pulling pages with one
activity per page. Benefits vs. "one giant activity":

- **Retry granularity** — page 7 retries without re-running 1-6.
- **Backpressure** — `workflow.Sleep(1.5s)` between pages stays under
  AniList's unauthenticated limit without a dedicated rate limiter.
- **Observable progress** — each page is a Temporal activity with
  discrete start/stop in the UI.

The schedule fires the workflow daily; an ad-hoc `cmd/sync` CLI
triggers it manually (first-populate, post-wipe reseed, dev tinkering).

### Meilisearch integration

Full-text search + faceting live in Meilisearch. The catalog-api HTTP
handler returns hydrated Postgres rows; Meilisearch only supplies the
id ranking. This keeps payload shape one place (Postgres) while search
relevance stays another (Meili) — neither writes what the other owns.

Ranking rules: `words, typo, proximity, attribute, sort,
popularityScore:desc, exactness`. Sortable fields `popularityScore`,
`averageRating`, `releaseYear` let the UI order without refetching.

### Frontend API client

`app/src/data/api.ts` exposes `catalogApi.{featured, search, title}`
with `CatalogTitle` / `CatalogTitleDetail` types mirroring the HTTP
envelope. A `titleToPosterItem` adapter maps that shape into the
existing mock `PosterItem` so the first-pass wiring does not require
the `PosterCard` component to change. Over time we'll rewrite the
card against `CatalogTitle` directly — incremental, not all-or-nothing.

`useFeaturedTitles` is a tiny hook around `fetch` with abort-on-unmount.
No SWR / React Query for MVP — the catalog is slow-moving and cache
invalidation is not yet a concern worth a library.

Offline fallback: when the API errors, the Home shelf keeps rendering
the mock list so design review never hits a blank screen.

### What Phase 7a explicitly does NOT do

- **TVmaze / Wikidata** — Phase 7b, 7c. Adding is mechanical.
- **Authentication on read endpoints** — catalog is public by design.
  When paid tiers arrive (Phase 5+), viewer identity is attached to the
  **playback** session (content-gateway), not to browsing.
- **Localization** — catalog data currently comes back in English /
  source language. Russian UI locale lives in mockData labels + chip
  text for now.
- **Duplicate detection across sources** — an anime that exists on
  both AniList and TVmaze currently produces two rows. Phase 7c adds
  cross-source dedup via Wikidata's `external-id` properties.
- **Images hosted by us** — posters come from the upstream URL
  directly. A future CDN hop protects against upstream dead links.
- **Submission-to-catalog claim UI** — the DB column is live; the
  form + admin verification is Phase 8.

## Consequences

- Home page now shows real anime catalog data on every load.
  Catalog-api boots wire up Meili + Postgres; a ~5s sync brings in 50
  titles, a 2-minute sync (~20 pages) brings in ~1000.
- Sync runs nightly without intervention once the schedule installs.
  An ops incident (Temporal wipe, Meili index corruption) is recovered
  by a single `make catalog-sync` call.
- Adding TVmaze is a new package `internal/tvmaze` + a new activity
  `FetchTVmazePage`; the workflow becomes a small loop over source
  configs. No repository changes.
- The frontend no longer ships with frozen mock data as truth — a
  change in catalog-api is immediately visible on next reload.
- The `claimed_catalog_title_id` column enables Phase 8 rightsholder
  linking without a further migration.
