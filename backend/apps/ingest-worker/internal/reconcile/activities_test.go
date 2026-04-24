package reconcile_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"github.com/cinema/ingest-worker/internal/config"
	wdb "github.com/cinema/ingest-worker/internal/db"
	"github.com/cinema/ingest-worker/internal/reconcile"
)

// openPool opens a connection against the dev Postgres or skips the test if
// the database is unreachable. Mirrors the pattern used elsewhere in this
// worker module so `go test ./...` stays usable without infra.
func openPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("INGEST_WORKER_PG_DSN")
	if dsn == "" {
		dsn = "postgres://cinema:cinema_dev@localhost:58432/cinema?sslmode=disable"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	pool, err := wdb.Open(ctx, config.DB{
		DSN:             dsn,
		MaxConns:        3,
		MinConns:        1,
		MaxConnLifetime: 10 * time.Minute,
		ConnectTimeout:  2 * time.Second,
	})
	if err != nil {
		t.Skipf("postgres unavailable: %v", err)
	}
	t.Cleanup(func() { pool.Close() })
	return pool
}

// seed inserts a throwaway wallet + submission with the given status. The
// updated_at column is set explicitly so the age predicate can be exercised
// without waiting real seconds.
func seed(t *testing.T, pool *pgxpool.Pool, status string, age time.Duration) uuid.UUID {
	t.Helper()
	ctx := context.Background()

	walletID := uuid.New()
	_, err := pool.Exec(ctx, `
		INSERT INTO wallets (id, chain, address)
		VALUES ($1, 'eip155', $2)
	`, walletID, "0xreconcile"+walletID.String()[:32])
	if err != nil {
		t.Fatalf("insert wallet: %v", err)
	}

	id := uuid.New()
	hash := make([]byte, 32)
	hash[0] = 0xCD
	updatedAt := time.Now().Add(-age)
	txID := "reconcile-" + id.String()[:32]

	// The touch_updated_at trigger would overwrite updated_at on UPDATE;
	// INSERT skips it, so we set the column directly here.
	_, err = pool.Exec(ctx, `
		INSERT INTO submissions
			(id, wallet_id, arweave_tx_id, content_sha256, title, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6::submission_status, $7, $7)
	`, id, walletID, txID, hash, "reconcile seed", status, updatedAt)
	if err != nil {
		t.Fatalf("insert submission: %v", err)
	}

	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(),
			`DELETE FROM submissions WHERE id = $1`, id)
		_, _ = pool.Exec(context.Background(),
			`DELETE FROM wallets WHERE id = $1`, walletID)
	})
	return id
}

func TestFindOrphans_ReturnsOnlyOldPendingDownloads(t *testing.T) {
	pool := openPool(t)
	old := seed(t, pool, "pending_download", 30*time.Minute)
	_ = seed(t, pool, "pending_download", 10*time.Second) // too fresh
	_ = seed(t, pool, "awaiting_review", 1*time.Hour)     // wrong status
	_ = seed(t, pool, "published", 30*time.Minute)        // terminal

	act := &reconcile.Activities{Pool: pool, Log: zap.NewNop()}

	got, err := act.FindOrphans(context.Background(), reconcile.FindOrphansInput{
		OrphanAge: 5 * time.Minute,
		Limit:     50,
	})
	if err != nil {
		t.Fatalf("FindOrphans: %v", err)
	}

	foundOld := false
	for _, r := range got {
		if r.ID == old.String() {
			foundOld = true
			if r.Status != "pending_download" {
				t.Fatalf("orphan has wrong status %q", r.Status)
			}
		}
		// No non-pending_download row should ever come back from FindOrphans.
		if r.Status != "pending_download" {
			t.Fatalf("unexpected status in orphans: %q", r.Status)
		}
	}
	if !foundOld {
		t.Fatalf("expected old orphan %s in results, got %d rows", old, len(got))
	}
}

func TestFindStalled_FiltersByInFlightStatus(t *testing.T) {
	pool := openPool(t)
	old := seed(t, pool, "downloading", 4*time.Hour)
	_ = seed(t, pool, "downloading", 30*time.Second)  // too fresh
	_ = seed(t, pool, "probing", 3*time.Hour)
	_ = seed(t, pool, "awaiting_review", 3*time.Hour) // not in-flight

	act := &reconcile.Activities{Pool: pool, Log: zap.NewNop()}
	got, err := act.FindStalled(context.Background(), reconcile.FindStalledInput{
		StallAge: 2 * time.Hour,
		Limit:    50,
	})
	if err != nil {
		t.Fatalf("FindStalled: %v", err)
	}

	foundOld := false
	for _, r := range got {
		if r.ID == old.String() {
			foundOld = true
		}
		if r.Status != "downloading" && r.Status != "probing" && r.Status != "publishing" {
			t.Fatalf("unexpected status in stalled: %q", r.Status)
		}
	}
	if !foundOld {
		t.Fatalf("expected old stalled row %s in results", old)
	}
}

func TestSurfaceStalled_AppendsEvent(t *testing.T) {
	pool := openPool(t)
	id := seed(t, pool, "downloading", 3*time.Hour)
	ref := reconcile.SubmissionRef{ID: id.String(), Status: "downloading", UpdatedAt: time.Now().Add(-3 * time.Hour)}

	act := &reconcile.Activities{Pool: pool, Log: zap.NewNop()}
	if err := act.SurfaceStalled(context.Background(), ref); err != nil {
		t.Fatalf("SurfaceStalled: %v", err)
	}

	var count int
	if err := pool.QueryRow(context.Background(),
		`SELECT count(*) FROM submission_events WHERE submission_id = $1 AND event_type = 'reconcile.stalled'`,
		id).Scan(&count); err != nil {
		t.Fatalf("count events: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected 1 reconcile.stalled event, got %d", count)
	}
}
