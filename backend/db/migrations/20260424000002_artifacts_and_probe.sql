-- +goose Up
-- +goose StatementBegin

-- Probe result lands here after ffprobe runs. Typed JSONB, not flat columns,
-- because the set of interesting fields drifts over time (HDR flags, audio
-- tracks, subtitle streams). We promote anything that needs indexing to a
-- generated column later, as needed.
ALTER TABLE submissions
    ADD COLUMN probe_result JSONB;

-- An artifact is any byte-level product derived from a submission: the master
-- we pulled from Arweave into staging, the preview generated for moderators,
-- the thumbnails and sprites, and later the HLS renditions published to
-- Theta. One row per (submission, type). Content-addressed storage_key
-- identifies where the bytes live.
CREATE TABLE submission_artifacts (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    submission_id    UUID NOT NULL REFERENCES submissions(id) ON DELETE CASCADE,
    -- Well-known types. Kept as TEXT (not enum) so new kinds can be added by
    -- a single migration instead of ALTER TYPE dance; we validate in code.
    type             TEXT NOT NULL,
    -- Storage backend: 'minio' for staging, 'theta' for published renditions,
    -- 'arweave' for the user master (logical pointer only, we do not re-host).
    storage_backend  TEXT NOT NULL,
    -- Opaque to the DB. For MinIO: "bucket/object/key". For Theta: edge URL.
    storage_key      TEXT NOT NULL,
    bytes            BIGINT,
    content_type     TEXT,
    metadata         JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (submission_id, type)
);

CREATE INDEX submission_artifacts_submission_id_idx
    ON submission_artifacts(submission_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS submission_artifacts;
ALTER TABLE submissions DROP COLUMN IF EXISTS probe_result;
-- +goose StatementEnd
