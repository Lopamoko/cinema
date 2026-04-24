package submission_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/cinema/ingest-api/internal/arweave"
	"github.com/cinema/ingest-api/internal/auth"
	"github.com/cinema/ingest-api/internal/cache"
	"github.com/cinema/ingest-api/internal/db"
	"github.com/cinema/ingest-api/internal/nonce"
	"github.com/cinema/ingest-api/internal/submission"
)

const testDomain = "cinema.app"

// openInfra opens pg + redis against env (or local defaults). Skips if either
// is unreachable so that `go test ./...` does not hard-fail on dev machines
// without docker-compose up.
func openInfra(t *testing.T) (*pgxpool.Pool, *redis.Client) {
	t.Helper()

	pgDSN := os.Getenv("INGEST_API_PG_DSN")
	if pgDSN == "" {
		pgDSN = "postgres://cinema:cinema_dev@localhost:58432/cinema?sslmode=disable"
	}
	redisAddr := os.Getenv("INGEST_API_REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:58379"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	pool, err := db.Open(ctx, db.Config{
		DSN:             pgDSN,
		MaxConns:        5,
		MinConns:        1,
		MaxConnLifetime: 10 * time.Minute,
		MaxConnIdleTime: 5 * time.Minute,
		ConnectTimeout:  2 * time.Second,
	})
	if err != nil {
		t.Skipf("postgres not available: %v", err)
	}

	rc, err := cache.Open(ctx, cache.Config{Addr: redisAddr, Timeout: 2 * time.Second})
	if err != nil {
		pool.Close()
		t.Skipf("redis not available: %v", err)
	}

	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(),
			"TRUNCATE submission_events, submissions, wallets RESTART IDENTITY CASCADE")
		pool.Close()
		_ = rc.Close()
	})
	return pool, rc
}

// stubArweave spins up an httptest server that responds to /tx/{id} and
// /tx/{id}/status with payloads matching the given content hash.
func stubArweave(t *testing.T, txID, contentHashHex string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/tx/"+txID+"/status":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"block_indep_hash":        "block-hash",
				"block_height":            12345,
				"number_of_confirmations": 15,
			})
		case r.URL.Path == "/tx/"+txID:
			name := base64.RawURLEncoding.EncodeToString([]byte(submission.TagContentSHA256))
			value := base64.RawURLEncoding.EncodeToString([]byte(contentHashHex))
			_ = json.NewEncoder(w).Encode(map[string]any{
				"owner":     "owner-pubkey",
				"data_size": "1024",
				"tags": []map[string]string{
					{"name": name, "value": value},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func buildSIWE(address, n, txID, hashHex string, issued time.Time) string {
	return strings.Join([]string{
		testDomain + " wants you to sign in with your Ethereum account:",
		address,
		"",
		"Submit Arweave transaction " + txID + " to " + testDomain + ".",
		"",
		"URI: https://" + testDomain,
		"Version: 1",
		"Chain ID: 1",
		"Nonce: " + n,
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
	sig[64] += 27
	return hexutil.Encode(sig)
}

func newRouter(pool *pgxpool.Pool, rc *redis.Client, arBase string) http.Handler {
	arClient, _ := arweave.New(arweave.Config{
		GatewayURL:       arBase,
		MinConfirmations: 3,
		HTTPTimeout:      5 * time.Second,
	})
	nonceSvc := nonce.New(rc, nonce.Config{TTL: time.Minute, KeyPrefix: "e2e:nonce:"})
	verifier := auth.New(auth.VerifierConfig{
		ExpectedDomain: testDomain,
		MaxAge:         10 * time.Minute,
		ClockSkew:      30 * time.Second,
	})
	repo := submission.NewRepo(pool)
	submitter := submission.NewSubmitter(repo, nonceSvc, verifier, arClient, submission.NoopStarter{}, nil, "minio")
	handler := submission.NewHandler(nonceSvc, submitter, repo)

	r := chi.NewRouter()
	r.Route("/v1/submissions", handler.Mount)
	return r
}

func TestSubmission_EndToEnd_HappyPath(t *testing.T) {
	pool, rc := openInfra(t)
	priv, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("gen key: %v", err)
	}
	address := strings.ToLower(crypto.PubkeyToAddress(priv.PublicKey).Hex())

	// Deterministic content hash (sha256 of a fixed string).
	contentBytes := sha256.Sum256([]byte("hello-cinema-master"))
	hashHex := hex.EncodeToString(contentBytes[:])
	const txID = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMN012"

	arStub := stubArweave(t, txID, hashHex)
	srv := httptest.NewServer(newRouter(pool, rc, arStub.URL))
	defer srv.Close()

	// 1. Request a nonce.
	resp := postJSON(t, srv.URL+"/v1/submissions/nonce", map[string]any{
		"walletAddress": address,
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("nonce http: %d", resp.StatusCode)
	}
	var nonceResp struct {
		Nonce     string `json:"nonce"`
		ExpiresAt string `json:"expiresAt"`
	}
	decode(t, resp, &nonceResp)
	if nonceResp.Nonce == "" {
		t.Fatal("nonce empty")
	}

	// 2. Build SIWE message, sign, POST submission.
	msg := buildSIWE(address, nonceResp.Nonce, txID, hashHex, time.Now().UTC().Add(-30*time.Second))
	sig := signPersonal(t, priv, msg)

	createPayload := map[string]any{
		"walletAddress": address,
		"signature":     sig,
		"siweMessage":   msg,
		"nonce":         nonceResp.Nonce,
		"arweaveTxId":   txID,
		"contentSha256": hashHex,
		"title":         "My First Film",
		"description":   "A short test master.",
		"tags":          []string{"demo", "test"},
	}
	resp = postJSON(t, srv.URL+"/v1/submissions/", createPayload)
	if resp.StatusCode != http.StatusCreated {
		body := readAll(t, resp)
		t.Fatalf("create http: %d body=%s", resp.StatusCode, body)
	}
	var created struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	decode(t, resp, &created)
	if created.Status != "pending_download" {
		t.Fatalf("status: %s", created.Status)
	}
	if created.ID == "" {
		t.Fatal("id empty")
	}

	// 3. GET the submission back.
	resp = getJSON(t, srv.URL+"/v1/submissions/"+created.ID)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get http: %d", resp.StatusCode)
	}
	var fetched struct {
		ID          string   `json:"id"`
		ArweaveTxID string   `json:"arweaveTxId"`
		Tags        []string `json:"tags"`
	}
	decode(t, resp, &fetched)
	if fetched.ID != created.ID {
		t.Fatalf("id round-trip: %s vs %s", fetched.ID, created.ID)
	}
	if fetched.ArweaveTxID != txID {
		t.Fatalf("txid round-trip: %s", fetched.ArweaveTxID)
	}
	if len(fetched.Tags) != 2 {
		t.Fatalf("tags: %v", fetched.Tags)
	}

	// 4. Audit trail: the creation event must be recorded.
	var evCount int
	err = pool.QueryRow(context.Background(),
		"SELECT count(*) FROM submission_events WHERE submission_id = $1 AND event_type = 'submission.created'",
		created.ID).Scan(&evCount)
	if err != nil {
		t.Fatalf("count events: %v", err)
	}
	if evCount != 1 {
		t.Fatalf("expected 1 creation event, got %d", evCount)
	}
}

func TestSubmission_ReplayingNonceFails(t *testing.T) {
	pool, rc := openInfra(t)
	priv, _ := crypto.GenerateKey()
	address := strings.ToLower(crypto.PubkeyToAddress(priv.PublicKey).Hex())

	contentBytes := sha256.Sum256([]byte("replay-test"))
	hashHex := hex.EncodeToString(contentBytes[:])
	const txID = "replayTxIdreplayTxIdreplayTxIdreplayTxId__A"

	arStub := stubArweave(t, txID, hashHex)
	srv := httptest.NewServer(newRouter(pool, rc, arStub.URL))
	defer srv.Close()

	nonceResp := struct {
		Nonce string `json:"nonce"`
	}{}
	resp := postJSON(t, srv.URL+"/v1/submissions/nonce", map[string]any{"walletAddress": address})
	decode(t, resp, &nonceResp)

	msg := buildSIWE(address, nonceResp.Nonce, txID, hashHex, time.Now().UTC())
	sig := signPersonal(t, priv, msg)

	payload := map[string]any{
		"walletAddress": address,
		"signature":     sig,
		"siweMessage":   msg,
		"nonce":         nonceResp.Nonce,
		"arweaveTxId":   txID,
		"contentSha256": hashHex,
		"title":         "x",
	}

	resp = postJSON(t, srv.URL+"/v1/submissions/", payload)
	if resp.StatusCode != http.StatusCreated {
		body := readAll(t, resp)
		t.Fatalf("first submit: %d %s", resp.StatusCode, body)
	}

	// Second attempt with the same nonce must be rejected.
	resp = postJSON(t, srv.URL+"/v1/submissions/", payload)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("replay expected 401, got %d", resp.StatusCode)
	}
}

func TestSubmission_HashMismatchRejected(t *testing.T) {
	pool, rc := openInfra(t)
	priv, _ := crypto.GenerateKey()
	address := strings.ToLower(crypto.PubkeyToAddress(priv.PublicKey).Hex())

	// Client says one hash; Arweave returns another.
	clientHash := hex.EncodeToString(sha256.New().Sum([]byte("client-view-of-bytes"))[:32])
	const txID = "hashMismatchhashMismatchhashMismatchhashA__"

	arStub := stubArweave(t, txID, hex.EncodeToString(sha256.New().Sum([]byte("different-bytes"))[:32]))
	srv := httptest.NewServer(newRouter(pool, rc, arStub.URL))
	defer srv.Close()

	nonceResp := struct {
		Nonce string `json:"nonce"`
	}{}
	resp := postJSON(t, srv.URL+"/v1/submissions/nonce", map[string]any{"walletAddress": address})
	decode(t, resp, &nonceResp)

	msg := buildSIWE(address, nonceResp.Nonce, txID, clientHash, time.Now().UTC())
	sig := signPersonal(t, priv, msg)

	payload := map[string]any{
		"walletAddress": address,
		"signature":     sig,
		"siweMessage":   msg,
		"nonce":         nonceResp.Nonce,
		"arweaveTxId":   txID,
		"contentSha256": clientHash,
		"title":         "x",
	}
	resp = postJSON(t, srv.URL+"/v1/submissions/", payload)
	if resp.StatusCode != http.StatusBadRequest {
		body := readAll(t, resp)
		t.Fatalf("expected 400 hash mismatch, got %d %s", resp.StatusCode, body)
	}
}

// --- tiny HTTP helpers ----------------------------------------------------

func postJSON(t *testing.T, url string, body any) *http.Response {
	t.Helper()
	raw, _ := json.Marshal(body)
	req, _ := http.NewRequest(http.MethodPost, url, strings.NewReader(string(raw)))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("post %s: %v", url, err)
	}
	return resp
}

func getJSON(t *testing.T, url string) *http.Response {
	t.Helper()
	resp, err := http.Get(url)
	if err != nil {
		t.Fatalf("get %s: %v", url, err)
	}
	return resp
}

func decode(t *testing.T, resp *http.Response, out any) {
	t.Helper()
	defer resp.Body.Close()
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		t.Fatalf("decode: %v", err)
	}
}

func readAll(t *testing.T, resp *http.Response) string {
	t.Helper()
	defer resp.Body.Close()
	buf := make([]byte, 4096)
	n, _ := resp.Body.Read(buf)
	return string(buf[:n])
}
