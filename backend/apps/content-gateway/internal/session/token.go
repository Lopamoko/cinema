// Package session signs and verifies playback session tokens.
//
// A token is the single credential a player presents on every request to
// the gateway. It is HMAC-SHA256 signed, URL-safe (base64url, no padding),
// self-contained (no server-side state), and tied to a specific
// submission + viewer + expiry.
//
// Shape (before encoding):
//
//	<payload-json>.<sig>
//
// where payload = {"sid":"<submissionID>","uid":"<viewerID>","exp":<unix>,"nonce":"<8bytes-b64>"}.
// Both parts are base64url-encoded and joined with a literal dot so the
// token embeds cleanly into URL paths and query strings without escaping.
package session

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Token wire-level separator — literal, not URL-encoded. A dot is safe in
// a path segment per RFC 3986.
const partDelimiter = "."

var (
	ErrMalformed = errors.New("session: malformed token")
	ErrBadSig    = errors.New("session: invalid signature")
	ErrExpired   = errors.New("session: expired")
	ErrMismatch  = errors.New("session: submission id mismatch")
)

// Claims is the authenticated payload. Keep field names terse because the
// JSON is part of every URL players fetch.
type Claims struct {
	// SID is the submission this session is authorized for.
	SID string `json:"sid"`
	// UID is the viewer identity, optional. Empty for anonymous / public content.
	UID string `json:"uid,omitempty"`
	// Exp is the unix seconds expiry.
	Exp int64 `json:"exp"`
	// Nonce foils token reuse-at-scale (logging systems that dedup by
	// token string see a new one per session).
	Nonce string `json:"n"`
}

// Signer turns claims into wire-ready token strings and back. Safe for
// concurrent use; the HMAC key is captured at construction time.
type Signer struct {
	key []byte
	ttl time.Duration
}

// NewSigner constructs a signer. Panics if the key is shorter than 16
// bytes — catching that at boot is better than a weak-signing bug in prod.
func NewSigner(secret string, ttl time.Duration) *Signer {
	if len(secret) < 16 {
		panic("session: signing key must be at least 16 bytes")
	}
	return &Signer{key: []byte(secret), ttl: ttl}
}

// Issue mints a token for the given submission and viewer. `viewerID` may
// be empty for anonymous playback of public content.
func (s *Signer) Issue(submissionID, viewerID string) (string, Claims, error) {
	if submissionID == "" {
		return "", Claims{}, errors.New("session: submission id required")
	}

	nonce := make([]byte, 6)
	if _, err := rand.Read(nonce); err != nil {
		return "", Claims{}, fmt.Errorf("session: rand: %w", err)
	}

	claims := Claims{
		SID:   submissionID,
		UID:   viewerID,
		Exp:   time.Now().Add(s.ttl).Unix(),
		Nonce: base64.RawURLEncoding.EncodeToString(nonce),
	}

	raw, err := json.Marshal(claims)
	if err != nil {
		return "", Claims{}, fmt.Errorf("session: marshal: %w", err)
	}
	body := base64.RawURLEncoding.EncodeToString(raw)
	sig := s.sign(body)
	return body + partDelimiter + sig, claims, nil
}

// Verify parses a token, checks its signature and expiry, and returns the
// embedded claims. Verification is constant-time on the HMAC compare.
func (s *Signer) Verify(token string) (Claims, error) {
	body, sig, ok := strings.Cut(token, partDelimiter)
	if !ok {
		return Claims{}, ErrMalformed
	}
	expected := s.sign(body)
	if !hmac.Equal([]byte(sig), []byte(expected)) {
		return Claims{}, ErrBadSig
	}

	raw, err := base64.RawURLEncoding.DecodeString(body)
	if err != nil {
		return Claims{}, ErrMalformed
	}
	var claims Claims
	if err := json.Unmarshal(raw, &claims); err != nil {
		return Claims{}, ErrMalformed
	}
	if time.Now().Unix() > claims.Exp {
		return Claims{}, ErrExpired
	}
	return claims, nil
}

// VerifyFor is Verify + a submission-id match. Used on segment/playlist
// routes where the URL carries the submission id explicitly and the token
// must agree.
func (s *Signer) VerifyFor(token, submissionID string) (Claims, error) {
	claims, err := s.Verify(token)
	if err != nil {
		return Claims{}, err
	}
	if claims.SID != submissionID {
		return Claims{}, ErrMismatch
	}
	return claims, nil
}

func (s *Signer) sign(body string) string {
	mac := hmac.New(sha256.New, s.key)
	_, _ = mac.Write([]byte(body))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
