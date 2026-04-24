-- +goose Up
-- +goose StatementBegin

-- Catalog = externally-sourced metadata about films / series / anime.
-- Separate from user-submitted `submissions` which hold Arweave-backed
-- playable media. A submission CLAIMS to be a catalog title; the
-- moderator either confirms or disputes that claim on approve.

CREATE TYPE catalog_kind AS ENUM ('movie', 'series', 'anime');

CREATE TYPE catalog_status AS ENUM (
    'released',
    'airing',
    'upcoming',
    'cancelled',
    'hiatus'
);

-- Canonical title entity. One row per (external_source, external_id) so
-- multi-source enrichment (same title from AniList + Wikidata) stays
-- unambiguous; cross-source deduplication is a later enhancement.
CREATE TABLE catalog_titles (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    -- 'anilist' | 'tvmaze' | 'wikidata' — grows as we add sources.
    external_source   TEXT NOT NULL,
    external_id       TEXT NOT NULL,
    kind              catalog_kind NOT NULL,
    title             TEXT NOT NULL,
    title_native      TEXT,
    synopsis          TEXT,
    release_year      INT,
    runtime_minutes   INT,
    poster_url        TEXT,
    backdrop_url      TEXT,
    average_rating    NUMERIC(3,1),
    popularity_score  NUMERIC(10,2) NOT NULL DEFAULT 0,
    status            catalog_status,
    age_rating        TEXT,
    episode_count     INT,
    season_count      INT,
    -- Source-specific fields that do not earn a column (yet).
    metadata          JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (external_source, external_id)
);

CREATE INDEX catalog_titles_kind_idx         ON catalog_titles(kind);
CREATE INDEX catalog_titles_popularity_idx   ON catalog_titles(popularity_score DESC);
CREATE INDEX catalog_titles_release_year_idx ON catalog_titles(release_year DESC NULLS LAST);

-- Genre is first-class so the UI chips layer queries it cleanly. Slug is
-- the stable key across locales; label is the display form (initially
-- English, localised later).
CREATE TABLE catalog_genres (
    id    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug  CITEXT UNIQUE NOT NULL,
    label TEXT NOT NULL
);

CREATE TABLE catalog_title_genres (
    title_id UUID NOT NULL REFERENCES catalog_titles(id) ON DELETE CASCADE,
    genre_id UUID NOT NULL REFERENCES catalog_genres(id) ON DELETE CASCADE,
    PRIMARY KEY (title_id, genre_id)
);

-- People entity covers directors, writers, cast, voice actors, studios.
-- We treat "studio" as a person because AniList models it that way and
-- the Detail page renders both kinds in the same credits list.
CREATE TABLE catalog_people (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    external_source TEXT NOT NULL,
    external_id     TEXT NOT NULL,
    name            TEXT NOT NULL,
    photo_url       TEXT,
    metadata        JSONB NOT NULL DEFAULT '{}'::jsonb,
    UNIQUE (external_source, external_id)
);

CREATE TYPE catalog_person_role AS ENUM (
    'director', 'writer', 'actor', 'voice', 'producer',
    'composer', 'studio', 'narrator'
);

-- One row per (title, person, role, character_name) — a VA playing
-- several characters in the same show shows up as N rows. `ord` is the
-- display order the source supplies.
CREATE TABLE catalog_title_people (
    id             BIGSERIAL PRIMARY KEY,
    title_id       UUID NOT NULL REFERENCES catalog_titles(id) ON DELETE CASCADE,
    person_id      UUID NOT NULL REFERENCES catalog_people(id) ON DELETE CASCADE,
    role           catalog_person_role NOT NULL,
    character_name TEXT,
    ord            INT NOT NULL DEFAULT 0,
    UNIQUE (title_id, person_id, role, character_name)
);

CREATE INDEX catalog_title_people_title_role_idx
    ON catalog_title_people(title_id, role, ord);

-- Additional imagery beyond the primary poster/backdrop: gallery tiles,
-- logo versions, etc. Kept open-ended so new kinds do not need a
-- migration.
CREATE TABLE catalog_images (
    id        UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title_id  UUID NOT NULL REFERENCES catalog_titles(id) ON DELETE CASCADE,
    kind      TEXT NOT NULL,
    url       TEXT NOT NULL,
    width     INT,
    height    INT,
    priority  INT NOT NULL DEFAULT 0,
    UNIQUE (title_id, kind, url)
);

CREATE INDEX catalog_images_title_kind_idx
    ON catalog_images(title_id, kind, priority);

-- Submission-to-catalog linkage. Optional — unlinked submissions still
-- flow through the moderation / publish pipeline, they just won't show
-- up on a catalog Detail page as "playable here".
ALTER TABLE submissions
    ADD COLUMN claimed_catalog_title_id UUID REFERENCES catalog_titles(id) ON DELETE SET NULL;

CREATE INDEX submissions_claimed_catalog_idx
    ON submissions(claimed_catalog_title_id)
    WHERE claimed_catalog_title_id IS NOT NULL;

-- Trigger function defined in 20260424000001_initial_schema; reuse it
-- so catalog_titles.updated_at auto-maintains.
CREATE TRIGGER catalog_titles_touch_updated_at
    BEFORE UPDATE ON catalog_titles
    FOR EACH ROW EXECUTE FUNCTION touch_updated_at();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TRIGGER IF EXISTS catalog_titles_touch_updated_at ON catalog_titles;
ALTER TABLE submissions DROP COLUMN IF EXISTS claimed_catalog_title_id;
DROP TABLE IF EXISTS catalog_images;
DROP TABLE IF EXISTS catalog_title_people;
DROP TYPE IF EXISTS catalog_person_role;
DROP TABLE IF EXISTS catalog_people;
DROP TABLE IF EXISTS catalog_title_genres;
DROP TABLE IF EXISTS catalog_genres;
DROP TABLE IF EXISTS catalog_titles;
DROP TYPE IF EXISTS catalog_status;
DROP TYPE IF EXISTS catalog_kind;
-- +goose StatementEnd
