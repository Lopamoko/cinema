package submission

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNotFound is returned when a submission lookup hits no rows.
var ErrNotFound = errors.New("submission: not found")

// ErrDuplicate is returned when (wallet_id, arweave_tx_id) already exists.
// Callers map this to 200 OK returning the existing submission so clients can
// safely retry without creating ghosts.
type ErrDuplicate struct {
	Existing Submission
}

func (e *ErrDuplicate) Error() string { return "submission: duplicate (wallet, txId)" }

// Repo persists submissions and their events.
type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

// Create inserts a submission atomically with the "submission.created" event.
// If a wallet row does not exist for (chain, address) it is created. The whole
// operation runs in a single transaction so partial writes are impossible.
func (r *Repo) Create(ctx context.Context, in CreateInput) (Submission, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Submission{}, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	walletID, err := upsertWallet(ctx, tx, in.WalletChain, in.WalletAddress)
	if err != nil {
		return Submission{}, err
	}

	var s Submission
	err = tx.QueryRow(ctx, `
		INSERT INTO submissions (
			wallet_id, arweave_tx_id, content_sha256, title, description, tags
		) VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, wallet_id, arweave_tx_id, content_sha256, title, description, tags,
		          status, error_reason, created_at, updated_at
	`,
		walletID, in.ArweaveTxID, in.ContentSHA256, in.Title, in.Description, in.Tags,
	).Scan(
		&s.ID, &s.WalletID, &s.ArweaveTxID, &s.ContentSHA256, &s.Title, &s.Description,
		&s.Tags, &s.Status, &s.ErrorReason, &s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique_violation
			existing, findErr := r.findByWalletTxInTx(ctx, tx, walletID, in.ArweaveTxID)
			if findErr != nil {
				return Submission{}, fmt.Errorf("find existing after conflict: %w", findErr)
			}
			// We still want to expose the wallet metadata on the returned row.
			existing.WalletAddress = in.WalletAddress
			existing.WalletChain = in.WalletChain
			return Submission{}, &ErrDuplicate{Existing: existing}
		}
		return Submission{}, fmt.Errorf("insert submission: %w", err)
	}
	s.WalletAddress = in.WalletAddress
	s.WalletChain = in.WalletChain

	if err := insertEventInTx(ctx, tx, s.ID, Event{
		Type: "submission.created",
		Payload: map[string]any{
			"title":          in.Title,
			"tags":           in.Tags,
			"content_sha256": fmt.Sprintf("%x", in.ContentSHA256),
		},
	}); err != nil {
		return Submission{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return Submission{}, fmt.Errorf("commit tx: %w", err)
	}
	return s, nil
}

// RecordEvent appends a single event to the audit trail. Callers that need
// the event atomically tied to a state change must use a transactional path
// (see Create). This helper is intentionally outside the submission tx so
// post-commit events (e.g. workflow.started) cannot block the primary write.
func (r *Repo) RecordEvent(ctx context.Context, submissionID uuid.UUID, ev Event) error {
	payload, err := json.Marshal(ev.Payload)
	if err != nil {
		return fmt.Errorf("marshal event payload: %w", err)
	}
	_, err = r.pool.Exec(ctx, `
		INSERT INTO submission_events (submission_id, event_type, payload)
		VALUES ($1, $2, $3)
	`, submissionID, ev.Type, payload)
	if err != nil {
		return fmt.Errorf("insert event: %w", err)
	}
	return nil
}

// Get returns a submission by id. Returns ErrNotFound if the row is missing.
func (r *Repo) Get(ctx context.Context, id uuid.UUID) (Submission, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT s.id, s.wallet_id, w.address, w.chain, s.arweave_tx_id, s.content_sha256,
		       s.title, s.description, s.tags, s.status, s.error_reason,
		       s.created_at, s.updated_at
		FROM submissions s
		JOIN wallets w ON w.id = s.wallet_id
		WHERE s.id = $1
	`, id)

	var s Submission
	err := row.Scan(
		&s.ID, &s.WalletID, &s.WalletAddress, &s.WalletChain, &s.ArweaveTxID,
		&s.ContentSHA256, &s.Title, &s.Description, &s.Tags, &s.Status,
		&s.ErrorReason, &s.CreatedAt, &s.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Submission{}, ErrNotFound
	}
	if err != nil {
		return Submission{}, fmt.Errorf("select submission: %w", err)
	}
	return s, nil
}

func (r *Repo) findByWalletTxInTx(ctx context.Context, tx pgx.Tx, walletID uuid.UUID, txID string) (Submission, error) {
	row := tx.QueryRow(ctx, `
		SELECT id, wallet_id, arweave_tx_id, content_sha256, title, description, tags,
		       status, error_reason, created_at, updated_at
		FROM submissions
		WHERE wallet_id = $1 AND arweave_tx_id = $2
	`, walletID, txID)

	var s Submission
	err := row.Scan(
		&s.ID, &s.WalletID, &s.ArweaveTxID, &s.ContentSHA256, &s.Title, &s.Description,
		&s.Tags, &s.Status, &s.ErrorReason, &s.CreatedAt, &s.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Submission{}, ErrNotFound
	}
	if err != nil {
		return Submission{}, err
	}
	return s, nil
}

func upsertWallet(ctx context.Context, tx pgx.Tx, chain Chain, address string) (uuid.UUID, error) {
	var id uuid.UUID
	// ON CONFLICT DO UPDATE so last_seen_at stays fresh without needing a
	// separate round trip.
	err := tx.QueryRow(ctx, `
		INSERT INTO wallets (chain, address)
		VALUES ($1, $2)
		ON CONFLICT (chain, address) DO UPDATE SET last_seen_at = now()
		RETURNING id
	`, chain, address).Scan(&id)
	if err != nil {
		return uuid.Nil, fmt.Errorf("upsert wallet: %w", err)
	}
	return id, nil
}

func insertEventInTx(ctx context.Context, tx pgx.Tx, submissionID uuid.UUID, ev Event) error {
	payload, err := json.Marshal(ev.Payload)
	if err != nil {
		return fmt.Errorf("marshal event payload: %w", err)
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO submission_events (submission_id, event_type, payload)
		VALUES ($1, $2, $3)
	`, submissionID, ev.Type, payload)
	if err != nil {
		return fmt.Errorf("insert event: %w", err)
	}
	return nil
}
