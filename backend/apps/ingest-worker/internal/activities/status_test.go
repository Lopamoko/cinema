package activities_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cinema/ingest-worker/internal/activities"
	"github.com/cinema/ingest-worker/internal/config"
	wdb "github.com/cinema/ingest-worker/internal/db"
)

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
		MaxConns:        5,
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

// insertTestSubmission creates a throwaway submission so the status activity
// has something to update. Returns the id.
func insertTestSubmission(t *testing.T, pool *pgxpool.Pool) uuid.UUID {
	t.Helper()
	ctx := context.Background()

	_, err := pool.Exec(ctx, `
		INSERT INTO wallets (id, chain, address)
		VALUES ($1, 'eip155', $2)
		ON CONFLICT DO NOTHING
	`, uuid.MustParse("11111111-1111-1111-1111-111111111111"), "0xtestwalletaddresstestwalletaddresstestwall")
	if err != nil {
		t.Fatalf("insert wallet: %v", err)
	}

	id := uuid.New()
	hash := make([]byte, 32)
	hash[0] = 0xAB
	txID := "status-test-" + id.String()[:28]
	_, err = pool.Exec(ctx, `
		INSERT INTO submissions
			(id, wallet_id, arweave_tx_id, content_sha256, title)
		VALUES ($1, $2, $3, $4, $5)
	`, id, uuid.MustParse("11111111-1111-1111-1111-111111111111"), txID, hash, "status test")
	if err != nil {
		t.Fatalf("insert submission: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM submissions WHERE id = $1`, id)
	})
	return id
}

func TestStatusActivities_SetStatusAppendsEvent(t *testing.T) {
	pool := openPool(t)
	id := insertTestSubmission(t, pool)

	act := &activities.StatusActivities{Pool: pool}
	if err := act.SetStatus(context.Background(), id.String(), "downloading"); err != nil {
		t.Fatalf("SetStatus: %v", err)
	}

	var status string
	if err := pool.QueryRow(context.Background(),
		`SELECT status FROM submissions WHERE id = $1`, id).Scan(&status); err != nil {
		t.Fatalf("select status: %v", err)
	}
	if status != "downloading" {
		t.Fatalf("status = %q", status)
	}

	var events int
	if err := pool.QueryRow(context.Background(),
		`SELECT count(*) FROM submission_events WHERE submission_id = $1 AND event_type = 'status.downloading'`,
		id).Scan(&events); err != nil {
		t.Fatalf("count events: %v", err)
	}
	if events != 1 {
		t.Fatalf("expected 1 event, got %d", events)
	}
}

func TestStatusActivities_MarkInvalidMedia(t *testing.T) {
	pool := openPool(t)
	id := insertTestSubmission(t, pool)

	act := &activities.StatusActivities{Pool: pool}
	if err := act.MarkInvalidMedia(context.Background(), id.String(), "no video stream"); err != nil {
		t.Fatalf("MarkInvalidMedia: %v", err)
	}

	var status, reason string
	if err := pool.QueryRow(context.Background(),
		`SELECT status, coalesce(error_reason,'') FROM submissions WHERE id = $1`, id).Scan(&status, &reason); err != nil {
		t.Fatalf("select: %v", err)
	}
	if status != "invalid_media" || reason != "no video stream" {
		t.Fatalf("unexpected: status=%q reason=%q", status, reason)
	}
}
