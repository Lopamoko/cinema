package playback

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNotFound is returned when no submission matches the id.
var ErrNotFound = errors.New("playback: submission not found")

// ErrNotPlayable is returned when the submission exists but is not in a
// playable state (e.g. still awaiting_review, or rejected).
var ErrNotPlayable = errors.New("playback: submission not in a playable state")

// ErrNoMaster is returned when the submission is marked `published` but
// the expected master_playlist artifact is missing — should not happen in
// practice, but worth distinguishing so alerts can fire.
var ErrNoMaster = errors.New("playback: no master playlist artifact")

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo { return &Repo{pool: pool} }

// Lookup fetches the playable projection for a submission. It performs the
// entitlement check (status == "published") here so upstream handlers stay
// policy-free; as policy grows (NFT ownership, subscription), this is the
// single place to extend.
func (r *Repo) Lookup(ctx context.Context, id uuid.UUID) (PlayableSubmission, error) {
	// One query joins the submission with every artifact so the hot path
	// is a single round-trip. We tolerate zero artifact rows only for
	// diagnostic logging — the caller decides whether to error.
	rows, err := r.pool.Query(ctx, `
		SELECT s.status,
		       a.type, a.storage_backend, a.storage_key
		FROM submissions s
		LEFT JOIN submission_artifacts a ON a.submission_id = s.id
		WHERE s.id = $1
	`, id)
	if err != nil {
		return PlayableSubmission{}, fmt.Errorf("query submission: %w", err)
	}
	defer rows.Close()

	var status string
	result := PlayableSubmission{
		ID:         id.String(),
		Renditions: make(map[string]ArtifactRef),
	}
	seenAny := false
	for rows.Next() {
		seenAny = true
		var (
			rowStatus     string
			typ, backend  *string
			storageKey    *string
		)
		if err := rows.Scan(&rowStatus, &typ, &backend, &storageKey); err != nil {
			return PlayableSubmission{}, fmt.Errorf("scan: %w", err)
		}
		status = rowStatus
		if typ == nil {
			continue
		}
		ref := parseStorageKey(*backend, *storageKey)
		switch {
		case *typ == "master_playlist":
			result.Master = ref
		case strings.HasPrefix(*typ, "rendition_"):
			label := strings.TrimPrefix(*typ, "rendition_")
			result.Renditions[label] = ref
		}
	}
	if err := rows.Err(); err != nil {
		return PlayableSubmission{}, fmt.Errorf("rows: %w", err)
	}

	if !seenAny {
		return PlayableSubmission{}, ErrNotFound
	}
	result.Status = status

	if status != "published" {
		return PlayableSubmission{}, fmt.Errorf("%w: status=%s", ErrNotPlayable, status)
	}
	if result.Master.Key == "" {
		return PlayableSubmission{}, ErrNoMaster
	}
	return result, nil
}

// parseStorageKey splits the `bucket/key...` convention used across the
// system into structured form. The split is tolerant: if the stored value
// is just a key (no slash), the bucket is empty and callers fall back to
// config defaults.
func parseStorageKey(backend, raw string) ArtifactRef {
	b, k, ok := strings.Cut(raw, "/")
	if !ok {
		return ArtifactRef{Backend: backend, Bucket: "", Key: raw}
	}
	return ArtifactRef{Backend: backend, Bucket: b, Key: k}
}

// silence unused-import guard if future refactors drop pgx direct use.
var _ = pgx.ErrNoRows
