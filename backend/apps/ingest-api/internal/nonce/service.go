// Package nonce issues and consumes single-use nonces for wallet
// authentication (EIP-4361 / SIWE). Nonces are scoped per wallet address and
// stored in Redis with a short TTL. Consumption is atomic (Redis DEL returns
// count) — a nonce cannot be used twice.
package nonce

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

var (
	// ErrNotFound is returned when the nonce was never issued, expired, or
	// already consumed.
	ErrNotFound = errors.New("nonce: not found or already consumed")
	// ErrMismatch is returned when the nonce belongs to a different wallet.
	ErrMismatch = errors.New("nonce: wallet mismatch")
)

// Config controls nonce lifetime and key format.
type Config struct {
	// TTL a nonce is valid for after issue. 5 minutes is the SIWE convention.
	TTL time.Duration `envconfig:"INGEST_API_NONCE_TTL" default:"5m"`
	// KeyPrefix namespaces nonces in Redis. Keeps the key space clean when
	// other services share the Redis instance.
	KeyPrefix string `envconfig:"INGEST_API_NONCE_PREFIX" default:"ingest:nonce:"`
}

// Service issues and validates nonces.
type Service struct {
	redis *redis.Client
	cfg   Config
}

func New(client *redis.Client, cfg Config) *Service {
	if cfg.TTL <= 0 {
		cfg.TTL = 5 * time.Minute
	}
	if cfg.KeyPrefix == "" {
		cfg.KeyPrefix = "ingest:nonce:"
	}
	return &Service{redis: client, cfg: cfg}
}

// Issued represents a freshly minted nonce returned to the client.
type Issued struct {
	// Nonce is URL-safe, 22 characters (128 bits of entropy).
	Nonce string
	// ExpiresAt is when the nonce will no longer be accepted.
	ExpiresAt time.Time
}

// Issue generates a new nonce for a wallet address and stores it in Redis.
// Multiple outstanding nonces per wallet are allowed — stale ones simply
// expire. This prevents race conditions where a user opens two browser tabs.
func (s *Service) Issue(ctx context.Context, wallet string) (Issued, error) {
	wallet = normalizeWallet(wallet)
	if wallet == "" {
		return Issued{}, fmt.Errorf("nonce: wallet required")
	}

	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return Issued{}, fmt.Errorf("nonce: rand: %w", err)
	}
	n := base64.RawURLEncoding.EncodeToString(raw)

	key := s.key(n)
	if err := s.redis.Set(ctx, key, wallet, s.cfg.TTL).Err(); err != nil {
		return Issued{}, fmt.Errorf("nonce: store: %w", err)
	}

	return Issued{Nonce: n, ExpiresAt: time.Now().Add(s.cfg.TTL)}, nil
}

// Consume atomically validates and removes a nonce for the given wallet.
// Returns ErrNotFound if unknown/expired/reused, or ErrMismatch if it was
// issued for a different wallet.
func (s *Service) Consume(ctx context.Context, n, wallet string) error {
	n = strings.TrimSpace(n)
	wallet = normalizeWallet(wallet)
	if n == "" || wallet == "" {
		return ErrNotFound
	}

	key := s.key(n)

	stored, err := s.redis.GetDel(ctx, key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return ErrNotFound
		}
		return fmt.Errorf("nonce: get-del: %w", err)
	}
	if !strings.EqualFold(stored, wallet) {
		return ErrMismatch
	}
	return nil
}

func (s *Service) key(n string) string {
	return s.cfg.KeyPrefix + n
}

// normalizeWallet lowercases EVM addresses to match downstream comparisons.
// Arweave addresses are base64url (case-sensitive) — we keep them as-is.
// Detection is crude: 0x prefix + 40 hex chars → EVM.
func normalizeWallet(addr string) string {
	addr = strings.TrimSpace(addr)
	if len(addr) == 42 && strings.HasPrefix(addr, "0x") {
		return strings.ToLower(addr)
	}
	return addr
}
