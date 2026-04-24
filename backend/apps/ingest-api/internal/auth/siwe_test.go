package auth_test

import (
	"crypto/ecdsa"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/cinema/ingest-api/internal/auth"
)

const testDomain = "cinema.app"

func buildMessage(address, nonce, txID, hashHex string, issued time.Time) string {
	return strings.Join([]string{
		testDomain + " wants you to sign in with your Ethereum account:",
		address,
		"",
		"Submit Arweave transaction " + txID + " to " + testDomain + ".",
		"",
		"URI: https://" + testDomain,
		"Version: 1",
		"Chain ID: 1",
		"Nonce: " + nonce,
		"Issued At: " + issued.UTC().Format(time.RFC3339),
		"Resources:",
		"- arweave:" + txID,
		"- sha256:" + hashHex,
	}, "\n")
}

func signPersonal(t *testing.T, priv *ecdsa.PrivateKey, msg string) string {
	t.Helper()
	prefix := fmt.Sprintf("\x19Ethereum Signed Message:\n%d", len(msg))
	hash := crypto.Keccak256([]byte(prefix), []byte(msg))
	sig, err := crypto.Sign(hash, priv)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	// personal_sign returns V in {27,28}, go-ethereum's Sign uses {0,1}.
	sig[64] += 27
	return hexutil.Encode(sig)
}

func TestVerifier_RoundTrip(t *testing.T) {
	priv, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("gen key: %v", err)
	}
	addr := strings.ToLower(crypto.PubkeyToAddress(priv.PublicKey).Hex())

	const (
		nonce   = "test-nonce-123"
		txID    = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMN012"
		hashHex = "aa" + "bb" + "cc" + "dd" + "ee" + "ff" + "00112233445566778899aabbccddeeff00112233445566778899aabbccddee"
	)

	issued := time.Now().UTC().Add(-1 * time.Minute)
	msg := buildMessage(addr, nonce, txID, hashHex, issued)
	sig := signPersonal(t, priv, msg)

	v := auth.New(auth.VerifierConfig{
		ExpectedDomain: testDomain,
		MaxAge:         10 * time.Minute,
		ClockSkew:      30 * time.Second,
	})

	got, err := v.Verify(msg, sig, nonce)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if got.Nonce != nonce {
		t.Fatalf("parsed nonce: %q", got.Nonce)
	}
	if got.Address != addr {
		t.Fatalf("parsed address: %q vs %q", got.Address, addr)
	}
	if !got.HasResource("arweave:" + txID) {
		t.Fatalf("resource arweave missing")
	}
	if !got.HasResource("sha256:" + hashHex) {
		t.Fatalf("resource sha256 missing")
	}
}

func TestVerifier_RejectsWrongNonce(t *testing.T) {
	priv, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("gen key: %v", err)
	}
	addr := strings.ToLower(crypto.PubkeyToAddress(priv.PublicKey).Hex())
	msg := buildMessage(addr, "n-ok", "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMN012", "ff", time.Now().UTC())
	sig := signPersonal(t, priv, msg)

	v := auth.New(auth.VerifierConfig{ExpectedDomain: testDomain, MaxAge: 10 * time.Minute})
	if _, err := v.Verify(msg, sig, "n-other"); err == nil {
		t.Fatalf("expected nonce mismatch error")
	}
}

func TestVerifier_RejectsStale(t *testing.T) {
	priv, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("gen key: %v", err)
	}
	addr := strings.ToLower(crypto.PubkeyToAddress(priv.PublicKey).Hex())
	old := time.Now().UTC().Add(-30 * time.Minute)
	msg := buildMessage(addr, "n", "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMN012", "ff", old)
	sig := signPersonal(t, priv, msg)

	v := auth.New(auth.VerifierConfig{ExpectedDomain: testDomain, MaxAge: 10 * time.Minute})
	if _, err := v.Verify(msg, sig, "n"); err == nil {
		t.Fatalf("expected stale error")
	}
}

func TestVerifier_RejectsTamperedMessage(t *testing.T) {
	priv, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("gen key: %v", err)
	}
	addr := strings.ToLower(crypto.PubkeyToAddress(priv.PublicKey).Hex())
	msg := buildMessage(addr, "n", "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMN012", "ff", time.Now().UTC())
	sig := signPersonal(t, priv, msg)

	// Flip a character in the signed message; the recovered signer will drift away
	// from the declared address, so verification must fail.
	tampered := strings.Replace(msg, "Nonce: n", "Nonce: x", 1)
	v := auth.New(auth.VerifierConfig{ExpectedDomain: testDomain, MaxAge: 10 * time.Minute})
	if _, err := v.Verify(tampered, sig, "x"); err == nil {
		t.Fatalf("expected verification failure on tampered message")
	}
}
