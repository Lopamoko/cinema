// Package arweave provides a minimal HTTP client for querying Arweave
// transaction metadata via a gateway (arweave.net or an AR.IO peer).
//
// For the ingest-api submission flow we only need:
//   - verify a TX exists and is confirmed
//   - read its tags to recover the SHA-256 content hash and owner
//
// We intentionally avoid pulling bytes here; that is the transcoder worker's job.
package arweave

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var (
	ErrNotFound     = errors.New("arweave: tx not found")
	ErrUnconfirmed  = errors.New("arweave: tx not confirmed")
	ErrGatewayError = errors.New("arweave: gateway error")
)

// Config configures the Arweave gateway client.
type Config struct {
	// GatewayURL is the base URL like "https://arweave.net".
	GatewayURL string
	// MinConfirmations required for us to treat a tx as finalized.
	// Arweave finality is probabilistic; 12 is a reasonable default for
	// user-submitted content where seconds of latency do not matter.
	MinConfirmations int
	// HTTPTimeout is per-request.
	HTTPTimeout time.Duration
}

// Client is safe for concurrent use.
type Client struct {
	baseURL          *url.URL
	minConfirmations int
	http             *http.Client
}

func New(cfg Config) (*Client, error) {
	if cfg.GatewayURL == "" {
		return nil, fmt.Errorf("arweave: gateway url required")
	}
	u, err := url.Parse(cfg.GatewayURL)
	if err != nil {
		return nil, fmt.Errorf("arweave: parse gateway url: %w", err)
	}
	if cfg.HTTPTimeout <= 0 {
		cfg.HTTPTimeout = 10 * time.Second
	}
	if cfg.MinConfirmations < 0 {
		cfg.MinConfirmations = 0
	}
	return &Client{
		baseURL:          u,
		minConfirmations: cfg.MinConfirmations,
		http:             &http.Client{Timeout: cfg.HTTPTimeout},
	}, nil
}

// TxInfo is the decoded subset of Arweave tx metadata we care about.
type TxInfo struct {
	ID     string
	Owner  string            // base64url wallet public key or address
	Tags   map[string]string // decoded Name -> Value pairs
	Size   int64
	Status Status
}

type Status struct {
	NumberOfConfirmations int    `json:"number_of_confirmations"`
	BlockHeight           int64  `json:"block_height"`
	BlockHash             string `json:"block_indep_hash"`
}

// FetchTx returns metadata for the transaction and verifies it is confirmed.
// The txID must be the 43-character base64url identifier.
func (c *Client) FetchTx(ctx context.Context, txID string) (*TxInfo, error) {
	if !looksLikeTxID(txID) {
		return nil, fmt.Errorf("arweave: malformed tx id")
	}

	status, err := c.fetchStatus(ctx, txID)
	if err != nil {
		return nil, err
	}
	if status.NumberOfConfirmations < c.minConfirmations {
		return nil, fmt.Errorf("%w: have %d want %d",
			ErrUnconfirmed, status.NumberOfConfirmations, c.minConfirmations)
	}

	raw, err := c.fetchTx(ctx, txID)
	if err != nil {
		return nil, err
	}

	tags, err := decodeTags(raw.Tags)
	if err != nil {
		return nil, fmt.Errorf("arweave: decode tags: %w", err)
	}

	return &TxInfo{
		ID:     txID,
		Owner:  raw.Owner,
		Tags:   tags,
		Size:   raw.DataSize,
		Status: *status,
	}, nil
}

func (c *Client) fetchStatus(ctx context.Context, txID string) (*Status, error) {
	var status Status
	code, err := c.getJSON(ctx, "/tx/"+txID+"/status", &status)
	if err != nil {
		return nil, err
	}
	switch code {
	case http.StatusOK:
		return &status, nil
	case http.StatusNotFound:
		return nil, ErrNotFound
	case http.StatusAccepted:
		// Tx in mempool, not yet mined.
		return nil, ErrUnconfirmed
	default:
		return nil, fmt.Errorf("%w: status %d", ErrGatewayError, code)
	}
}

type rawTx struct {
	Owner    string   `json:"owner"`
	Tags     []rawTag `json:"tags"`
	DataSize int64    `json:"data_size,string"`
}

type rawTag struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

func (c *Client) fetchTx(ctx context.Context, txID string) (*rawTx, error) {
	var tx rawTx
	code, err := c.getJSON(ctx, "/tx/"+txID, &tx)
	if err != nil {
		return nil, err
	}
	switch code {
	case http.StatusOK:
		return &tx, nil
	case http.StatusNotFound:
		return nil, ErrNotFound
	default:
		return nil, fmt.Errorf("%w: status %d", ErrGatewayError, code)
	}
}

func (c *Client) getJSON(ctx context.Context, path string, out any) (int, error) {
	u := *c.baseURL
	u.Path = strings.TrimRight(u.Path, "/") + path

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return 0, fmt.Errorf("arweave: build request: %w", err)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return 0, fmt.Errorf("arweave: request %s: %w", path, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			return resp.StatusCode, fmt.Errorf("arweave: decode response: %w", err)
		}
		return resp.StatusCode, nil
	}

	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.StatusCode, nil
}

// decodeTags maps base64url-encoded name/value pairs to a plain string map.
// Duplicate names are allowed by Arweave; last write wins in our map. We only
// read well-known tags (Content-SHA256, Content-Type) so the collision risk is
// limited in practice; if we ever need full fidelity, switch to a multimap.
func decodeTags(in []rawTag) (map[string]string, error) {
	out := make(map[string]string, len(in))
	for _, t := range in {
		name, err := base64.RawURLEncoding.DecodeString(t.Name)
		if err != nil {
			return nil, fmt.Errorf("tag name: %w", err)
		}
		value, err := base64.RawURLEncoding.DecodeString(t.Value)
		if err != nil {
			return nil, fmt.Errorf("tag value: %w", err)
		}
		out[string(name)] = string(value)
	}
	return out, nil
}

func looksLikeTxID(s string) bool {
	if len(s) != 43 {
		return false
	}
	for _, r := range s {
		if !(r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' || r == '_') {
			return false
		}
	}
	return true
}
