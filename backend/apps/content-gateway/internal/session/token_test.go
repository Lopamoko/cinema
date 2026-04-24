package session_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/cinema/content-gateway/internal/session"
)

const testKey = "cinema-test-signing-key-0123456789abcd"

func TestIssueVerify_RoundTrip(t *testing.T) {
	s := session.NewSigner(testKey, time.Hour)
	token, claims, err := s.Issue("sub-1", "viewer-42")
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	if claims.SID != "sub-1" || claims.UID != "viewer-42" {
		t.Fatalf("claims wrong: %+v", claims)
	}
	if claims.Nonce == "" {
		t.Fatal("nonce should not be empty")
	}

	got, err := s.Verify(token)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if got.SID != claims.SID || got.UID != claims.UID || got.Nonce != claims.Nonce {
		t.Fatalf("round-trip mismatch: %+v vs %+v", got, claims)
	}
}

func TestVerifyFor_ChecksSubmission(t *testing.T) {
	s := session.NewSigner(testKey, time.Hour)
	token, _, err := s.Issue("sub-A", "")
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	if _, err := s.VerifyFor(token, "sub-B"); !errors.Is(err, session.ErrMismatch) {
		t.Fatalf("expected ErrMismatch, got %v", err)
	}
	if _, err := s.VerifyFor(token, "sub-A"); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
}

func TestVerify_TamperedSignatureRejected(t *testing.T) {
	s := session.NewSigner(testKey, time.Hour)
	token, _, _ := s.Issue("sub-1", "")
	// Flip the last character of the signature half.
	idx := strings.LastIndex(token, ".")
	tampered := token[:idx+1] + flipLast(token[idx+1:])
	if _, err := s.Verify(tampered); !errors.Is(err, session.ErrBadSig) {
		t.Fatalf("expected ErrBadSig, got %v", err)
	}
}

func TestVerify_TamperedBodyRejected(t *testing.T) {
	s := session.NewSigner(testKey, time.Hour)
	token, _, _ := s.Issue("sub-1", "")
	idx := strings.Index(token, ".")
	// Change a character in the body; signature will no longer match.
	tampered := flipLast(token[:idx]) + token[idx:]
	if _, err := s.Verify(tampered); !errors.Is(err, session.ErrBadSig) && !errors.Is(err, session.ErrMalformed) {
		t.Fatalf("expected ErrBadSig or ErrMalformed, got %v", err)
	}
}

func TestVerify_Expired(t *testing.T) {
	s := session.NewSigner(testKey, -1*time.Second) // already expired
	token, _, _ := s.Issue("sub-1", "")
	if _, err := s.Verify(token); !errors.Is(err, session.ErrExpired) {
		t.Fatalf("expected ErrExpired, got %v", err)
	}
}

func TestVerify_Malformed(t *testing.T) {
	s := session.NewSigner(testKey, time.Hour)
	cases := []string{
		"",
		"nopart",
		"two.parts.toomany",
		"!!!.!!!",
	}
	for _, c := range cases {
		if _, err := s.Verify(c); err == nil {
			t.Fatalf("expected error on %q", c)
		}
	}
}

func TestSigner_PanicsOnShortKey(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic on short key")
		}
	}()
	_ = session.NewSigner("short", time.Hour)
}

func flipLast(s string) string {
	if s == "" {
		return s
	}
	b := []byte(s)
	last := b[len(b)-1]
	if last == 'A' {
		last = 'B'
	} else {
		last = 'A'
	}
	b[len(b)-1] = last
	return string(b)
}
