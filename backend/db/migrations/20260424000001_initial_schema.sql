-- +goose Up
-- +goose StatementBegin

CREATE EXTENSION IF NOT EXISTS "pgcrypto";
CREATE EXTENSION IF NOT EXISTS "citext";

-- Users are soft entities: they can exist implicitly as a wallet connecting
-- for the first time. Profile fields are filled in later via Keycloak sync.
CREATE TABLE users (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    display_name    TEXT,
    keycloak_sub    TEXT UNIQUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Chain = the signature scheme used for proof of wallet ownership.
--   'eip155'  = EVM wallets via SIWE (EIP-4361)
--   'arweave' = native Arweave keys (RSA-PSS)
CREATE TYPE wallet_chain AS ENUM ('eip155', 'arweave');

CREATE TABLE wallets (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID REFERENCES users(id) ON DELETE SET NULL,
    chain           wallet_chain NOT NULL,
    -- For eip155 we store checksummed lowercase address. For arweave the b64u key id.
    address         CITEXT NOT NULL,
    first_seen_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_seen_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (chain, address)
);

CREATE INDEX wallets_user_id_idx ON wallets(user_id);

-- Submission status is the state-machine for one user-uploaded master on Arweave.
-- Transitions are linear (roughly) except error states which are terminal.
CREATE TYPE submission_status AS ENUM (
    'pending_download',     -- accepted, Temporal workflow not yet pulled bytes
    'downloading',          -- pulling master from Arweave gateway
    'probing',              -- ffprobe running
    'invalid_media',        -- ffprobe rejected; terminal
    'awaiting_review',      -- preview ready, moderator needed
    'rejected',             -- moderator said no; terminal
    'approved',             -- moderator said yes; transcode queued
    'publishing',           -- renditions generating, pushing to Theta
    'published',            -- visible in catalog; terminal success
    'failed'                -- unrecoverable internal error; terminal
);

CREATE TABLE submissions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    wallet_id       UUID NOT NULL REFERENCES wallets(id) ON DELETE RESTRICT,
    -- Arweave transaction id (43-char base64url). Unique per wallet to prevent dupes.
    arweave_tx_id   TEXT NOT NULL,
    content_sha256  BYTEA NOT NULL CHECK (octet_length(content_sha256) = 32),
    title           TEXT NOT NULL,
    description     TEXT NOT NULL DEFAULT '',
    tags            TEXT[] NOT NULL DEFAULT '{}',
    status          submission_status NOT NULL DEFAULT 'pending_download',
    error_reason    TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (wallet_id, arweave_tx_id)
);

CREATE INDEX submissions_status_idx ON submissions(status);
CREATE INDEX submissions_created_at_idx ON submissions(created_at DESC);

-- Append-only audit trail. Every status transition, signature check, and
-- external callback lands here. Never mutated. Read it to reconstruct history.
CREATE TABLE submission_events (
    id              BIGSERIAL PRIMARY KEY,
    submission_id   UUID NOT NULL REFERENCES submissions(id) ON DELETE CASCADE,
    event_type      TEXT NOT NULL,
    payload         JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX submission_events_submission_id_idx
    ON submission_events(submission_id, id);

-- Keeps updated_at honest without depending on application code.
CREATE OR REPLACE FUNCTION touch_updated_at() RETURNS trigger AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER users_touch_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION touch_updated_at();

CREATE TRIGGER submissions_touch_updated_at
    BEFORE UPDATE ON submissions
    FOR EACH ROW EXECUTE FUNCTION touch_updated_at();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TRIGGER IF EXISTS submissions_touch_updated_at ON submissions;
DROP TRIGGER IF EXISTS users_touch_updated_at ON users;
DROP FUNCTION IF EXISTS touch_updated_at();
DROP TABLE IF EXISTS submission_events;
DROP TABLE IF EXISTS submissions;
DROP TYPE IF EXISTS submission_status;
DROP TABLE IF EXISTS wallets;
DROP TYPE IF EXISTS wallet_chain;
DROP TABLE IF EXISTS users;
-- +goose StatementEnd
