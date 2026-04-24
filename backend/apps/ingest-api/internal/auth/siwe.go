// Package auth verifies wallet-signed messages.
//
// We implement the Sign-In with Ethereum (SIWE, EIP-4361) flow directly
// against the on-wire message format, rather than pulling in the go-siwe
// library. This keeps dependencies small and the verification loop explicit.
//
// The client builds a message like:
//
//	cinema.app wants you to sign in with your Ethereum account:
//	0xabc...def
//
//	Submit Arweave transaction <txId> to cinema.app.
//
//	URI: https://cinema.app
//	Version: 1
//	Chain ID: 1
//	Nonce: <nonce>
//	Issued At: 2026-04-24T12:00:00Z
//	Resources:
//	- arweave:<txId>
//	- sha256:<hex>
//
// and signs it with personal_sign. We recover the signer from the signature
// and compare against the declared wallet address.
package auth

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"
)

var (
	ErrBadSignature   = errors.New("siwe: invalid signature")
	ErrWalletMismatch = errors.New("siwe: recovered address does not match declared wallet")
	ErrMalformed      = errors.New("siwe: malformed message")
	ErrNonceMismatch  = errors.New("siwe: nonce in message does not match expected")
	ErrStale          = errors.New("siwe: message issued too long ago")
	ErrFuture         = errors.New("siwe: message issued in the future")
	ErrDomainMismatch = errors.New("siwe: domain does not match expected")
	ErrMissingResource = errors.New("siwe: required resource missing")
)

// SIWEMessage holds the fields we extract and validate. Only the ones we
// actually check are present; the full EIP-4361 message is richer.
type SIWEMessage struct {
	Domain    string
	Address   string
	URI       string
	Version   string
	ChainID   string
	Nonce     string
	IssuedAt  time.Time
	Resources []string
}

// Verifier checks SIWE messages produced by user wallets.
type Verifier struct {
	expectedDomain string
	maxAge         time.Duration
	clockSkew      time.Duration
}

type VerifierConfig struct {
	// ExpectedDomain is the value the client must put in the first line
	// of the SIWE message ("<domain> wants you to sign in...").
	ExpectedDomain string `envconfig:"SIWE_EXPECTED_DOMAIN" default:"cinema.app"`
	// MaxAge a message can have before it is considered stale.
	MaxAge time.Duration `envconfig:"SIWE_MAX_AGE" default:"10m"`
	// ClockSkew tolerance for clients whose clock is slightly ahead.
	ClockSkew time.Duration `envconfig:"SIWE_CLOCK_SKEW" default:"30s"`
}

func New(cfg VerifierConfig) *Verifier {
	if cfg.MaxAge <= 0 {
		cfg.MaxAge = 10 * time.Minute
	}
	if cfg.ClockSkew < 0 {
		cfg.ClockSkew = 0
	}
	return &Verifier{
		expectedDomain: cfg.ExpectedDomain,
		maxAge:         cfg.MaxAge,
		clockSkew:      cfg.ClockSkew,
	}
}

// Verify checks the signature, parses the message, and validates domain,
// timestamp, nonce, and wallet binding. The caller must additionally consume
// the nonce via the nonce service to enforce single-use semantics.
//
// Returns the parsed message on success so the caller can assert on the
// Resources field (e.g. the Arweave tx id).
func (v *Verifier) Verify(message, signature, expectedNonce string) (*SIWEMessage, error) {
	msg, err := parseSIWE(message)
	if err != nil {
		return nil, err
	}

	if !strings.EqualFold(msg.Domain, v.expectedDomain) {
		return nil, fmt.Errorf("%w: got %q want %q", ErrDomainMismatch, msg.Domain, v.expectedDomain)
	}
	if expectedNonce != "" && msg.Nonce != expectedNonce {
		return nil, ErrNonceMismatch
	}

	now := time.Now().UTC()
	if msg.IssuedAt.After(now.Add(v.clockSkew)) {
		return nil, ErrFuture
	}
	if now.Sub(msg.IssuedAt) > v.maxAge {
		return nil, ErrStale
	}

	recovered, err := recoverPersonalSign(message, signature)
	if err != nil {
		return nil, err
	}
	if !strings.EqualFold(recovered, msg.Address) {
		return nil, ErrWalletMismatch
	}
	return msg, nil
}

// recoverPersonalSign recovers the Ethereum address that produced a
// `personal_sign` over the given message.
func recoverPersonalSign(message, signature string) (string, error) {
	sig, err := hexutil.Decode(signature)
	if err != nil {
		return "", fmt.Errorf("%w: decode: %v", ErrBadSignature, err)
	}
	if len(sig) != crypto.SignatureLength {
		return "", fmt.Errorf("%w: length %d", ErrBadSignature, len(sig))
	}

	// EIP-191: signatures are produced over
	// "\x19Ethereum Signed Message:\n" + len(message) + message, hashed as keccak256.
	// go-ethereum normalizes V to 27/28; we have to undo that for recover.
	if sig[crypto.RecoveryIDOffset] == 27 || sig[crypto.RecoveryIDOffset] == 28 {
		sig[crypto.RecoveryIDOffset] -= 27
	}

	prefix := fmt.Sprintf("\x19Ethereum Signed Message:\n%d", len(message))
	hash := crypto.Keccak256([]byte(prefix), []byte(message))

	pub, err := crypto.SigToPub(hash, sig)
	if err != nil {
		return "", fmt.Errorf("%w: sigtopub: %v", ErrBadSignature, err)
	}
	return strings.ToLower(crypto.PubkeyToAddress(*pub).Hex()), nil
}

var (
	reHeader = regexp.MustCompile(`^(\S+) wants you to sign in with your Ethereum account:\s*$`)
	reField  = regexp.MustCompile(`^([A-Za-z ]+): (.+)$`)
)

// parseSIWE accepts only the subset of EIP-4361 we need. Anything we cannot
// parse is a client bug; the error surfaces to the user as "malformed".
func parseSIWE(raw string) (*SIWEMessage, error) {
	lines := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
	if len(lines) < 2 {
		return nil, fmt.Errorf("%w: too few lines", ErrMalformed)
	}

	m := &SIWEMessage{}

	h := reHeader.FindStringSubmatch(lines[0])
	if h == nil {
		return nil, fmt.Errorf("%w: header", ErrMalformed)
	}
	m.Domain = h[1]

	if !common.IsHexAddress(strings.TrimSpace(lines[1])) {
		return nil, fmt.Errorf("%w: address", ErrMalformed)
	}
	m.Address = strings.ToLower(strings.TrimSpace(lines[1]))

	inResources := false
	for _, line := range lines[2:] {
		if inResources {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "- ") {
				m.Resources = append(m.Resources, strings.TrimPrefix(trimmed, "- "))
				continue
			}
			if trimmed == "" {
				continue
			}
			inResources = false
		}

		if strings.TrimSpace(line) == "Resources:" {
			inResources = true
			continue
		}

		fm := reField.FindStringSubmatch(line)
		if fm == nil {
			continue
		}
		key, value := fm[1], fm[2]
		switch key {
		case "URI":
			m.URI = value
		case "Version":
			m.Version = value
		case "Chain ID":
			m.ChainID = value
		case "Nonce":
			m.Nonce = value
		case "Issued At":
			t, err := time.Parse(time.RFC3339, value)
			if err != nil {
				return nil, fmt.Errorf("%w: issued at: %v", ErrMalformed, err)
			}
			m.IssuedAt = t.UTC()
		}
	}

	if m.Nonce == "" || m.IssuedAt.IsZero() || m.Version == "" {
		return nil, fmt.Errorf("%w: missing required field", ErrMalformed)
	}
	return m, nil
}

// HasResource reports whether the signed message lists the given resource URI.
// Used to bind a signature to a specific Arweave tx and content hash.
func (m *SIWEMessage) HasResource(uri string) bool {
	for _, r := range m.Resources {
		if r == uri {
			return true
		}
	}
	return false
}
