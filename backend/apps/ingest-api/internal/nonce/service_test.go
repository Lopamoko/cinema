package nonce_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/cinema/ingest-api/internal/cache"
	"github.com/cinema/ingest-api/internal/nonce"
)

// openRedis opens a Redis client against INGEST_API_REDIS_ADDR or localhost:58379
// (dev default). If the instance is unreachable, the test is skipped rather
// than failing — keeps `go test ./...` usable on machines without infra.
func openRedis(t *testing.T) *redis.Client {
	t.Helper()
	addr := os.Getenv("INGEST_API_REDIS_ADDR")
	if addr == "" {
		addr = "localhost:58379"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	c, err := cache.Open(ctx, cache.Config{Addr: addr, Timeout: 1 * time.Second})
	if err != nil {
		t.Skipf("redis not available at %s: %v", addr, err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return c
}

func TestNonce_IssueAndConsume(t *testing.T) {
	client := openRedis(t)
	svc := nonce.New(client, nonce.Config{
		TTL:       1 * time.Minute,
		KeyPrefix: "test:nonce:",
	})
	ctx := context.Background()

	wallet := "0x1234567890abcdef1234567890abcdef12345678"

	issued, err := svc.Issue(ctx, wallet)
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	if issued.Nonce == "" {
		t.Fatal("empty nonce")
	}
	if time.Until(issued.ExpiresAt) <= 0 {
		t.Fatalf("already expired: %v", issued.ExpiresAt)
	}

	if err := svc.Consume(ctx, issued.Nonce, wallet); err != nil {
		t.Fatalf("consume: %v", err)
	}

	// Second consume must fail — nonces are single-use.
	err = svc.Consume(ctx, issued.Nonce, wallet)
	if !errors.Is(err, nonce.ErrNotFound) {
		t.Fatalf("second consume expected ErrNotFound, got %v", err)
	}
}

func TestNonce_RejectsWrongWallet(t *testing.T) {
	client := openRedis(t)
	svc := nonce.New(client, nonce.Config{
		TTL:       1 * time.Minute,
		KeyPrefix: "test:nonce:",
	})
	ctx := context.Background()

	issued, err := svc.Issue(ctx, "0xAAAA567890abcdef1234567890abcdef12345678")
	if err != nil {
		t.Fatalf("issue: %v", err)
	}

	err = svc.Consume(ctx, issued.Nonce, "0xBBBB567890abcdef1234567890abcdef12345678")
	if !errors.Is(err, nonce.ErrMismatch) {
		t.Fatalf("expected ErrMismatch, got %v", err)
	}

	// After the failed consume the nonce is already deleted (GETDEL is
	// atomic), so a later attempt from the rightful owner would miss too.
	// That is the correct behavior: fail closed.
	err = svc.Consume(ctx, issued.Nonce, "0xAAAA567890abcdef1234567890abcdef12345678")
	if !errors.Is(err, nonce.ErrNotFound) {
		t.Fatalf("expected ErrNotFound on post-mismatch attempt, got %v", err)
	}
}

func TestNonce_UnknownIsNotFound(t *testing.T) {
	client := openRedis(t)
	svc := nonce.New(client, nonce.Config{
		TTL:       1 * time.Minute,
		KeyPrefix: "test:nonce:",
	})
	err := svc.Consume(context.Background(), "does-not-exist",
		"0x1234567890abcdef1234567890abcdef12345678")
	if !errors.Is(err, nonce.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
