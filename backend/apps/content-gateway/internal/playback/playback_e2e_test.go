package playback_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"go.uber.org/zap"

	"github.com/cinema/content-gateway/internal/config"
	"github.com/cinema/content-gateway/internal/db"
	"github.com/cinema/content-gateway/internal/playback"
	"github.com/cinema/content-gateway/internal/session"
	"github.com/cinema/content-gateway/internal/storage"
)

// End-to-end: real Postgres + real MinIO + in-memory HTTP server. Skips
// cleanly when either dep is unreachable.

const (
	testBucket      = "cinema-renditions"
	testSubTitle    = "content-gateway e2e"
	variantLabel    = "720p"
	masterPlaylist  = "#EXTM3U\n#EXT-X-VERSION:6\n#EXT-X-STREAM-INF:BANDWIDTH=2628000,NAME=\"720p\"\n720p/playlist.m3u8\n"
	variantPlaylist = "#EXTM3U\n#EXT-X-VERSION:6\n#EXT-X-TARGETDURATION:6\n#EXTINF:6.000,\nsegment_00001.ts\n#EXT-X-ENDLIST\n"
	segmentBody     = "FAKE_TS_SEGMENT_BYTES"
)

type testEnv struct {
	pool       *pgxpool.Pool
	server     *httptest.Server
	signer     *session.Signer
	submission uuid.UUID
	mc         *minio.Client
}

func setupE2E(t *testing.T) *testEnv {
	t.Helper()

	dsn := os.Getenv("CONTENT_GATEWAY_PG_DSN")
	if dsn == "" {
		dsn = "postgres://cinema:cinema_dev@localhost:58432/cinema?sslmode=disable"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	pool, err := db.Open(ctx, config.DB{
		DSN: dsn, MaxConns: 3, MinConns: 1,
		MaxConnLifetime: 10 * time.Minute, ConnectTimeout: 2 * time.Second,
	})
	if err != nil {
		t.Skipf("postgres unavailable: %v", err)
	}

	minioCfg := config.MinIO{
		Endpoint: "localhost:58900", AccessKey: "cinema",
		SecretKey: "cinema_dev_secret", Secure: false,
		RenditionsBucket: testBucket,
	}
	if v := os.Getenv("MINIO_ENDPOINT"); v != "" {
		minioCfg.Endpoint = v
	}

	mc, err := minio.New(minioCfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(minioCfg.AccessKey, minioCfg.SecretKey, ""),
		Secure: minioCfg.Secure,
	})
	if err != nil {
		pool.Close()
		t.Skipf("minio new failed: %v", err)
	}
	exists, err := mc.BucketExists(ctx, testBucket)
	if err != nil {
		pool.Close()
		t.Skipf("minio unreachable: %v", err)
	}
	if !exists {
		if err := mc.MakeBucket(ctx, testBucket, minio.MakeBucketOptions{}); err != nil {
			pool.Close()
			t.Skipf("minio make bucket failed: %v", err)
		}
	}

	minioWrap, err := storage.New(minioCfg)
	if err != nil {
		pool.Close()
		t.Fatalf("storage.New: %v", err)
	}

	subID := uuid.New()
	seedSubmissionWithArtifacts(t, pool, mc, subID)

	signer := session.NewSigner("cinema-test-signing-key-0123456789abcd", time.Hour)
	repo := playback.NewRepo(pool)

	// Start the test server first so we know its port, then wire the
	// service with the real base URL.
	mux := chi.NewRouter()
	srv := httptest.NewUnstartedServer(mux)
	srv.Start()

	svc := playback.NewService(repo, minioWrap, signer, srv.URL, "https://media.thetavideoapi.com", zap.NewNop())
	h := playback.NewHandler(svc)
	mux.Route("/v1/playback", h.Mount)

	t.Cleanup(func() {
		srv.Close()
		_, _ = pool.Exec(context.Background(), `DELETE FROM submissions WHERE id = $1`, subID)
		for _, key := range []string{
			fmt.Sprintf("%s/master.m3u8", subID),
			fmt.Sprintf("%s/%s/playlist.m3u8", subID, variantLabel),
			fmt.Sprintf("%s/%s/segment_00001.ts", subID, variantLabel),
		} {
			_ = mc.RemoveObject(context.Background(), testBucket, key, minio.RemoveObjectOptions{})
		}
		pool.Close()
	})

	return &testEnv{pool: pool, server: srv, signer: signer, submission: subID, mc: mc}
}

func seedSubmissionWithArtifacts(t *testing.T, pool *pgxpool.Pool, mc *minio.Client, subID uuid.UUID) {
	t.Helper()
	ctx := context.Background()

	walletID := uuid.New()
	_, err := pool.Exec(ctx, `INSERT INTO wallets (id, chain, address) VALUES ($1, 'eip155', $2)`,
		walletID, fmt.Sprintf("0x%s", strings.ReplaceAll(walletID.String(), "-", "") + "aaaaaaaa"))
	if err != nil {
		t.Fatalf("seed wallet: %v", err)
	}

	hash := make([]byte, 32)
	hash[0] = 0xEE
	_, err = pool.Exec(ctx, `
		INSERT INTO submissions (id, wallet_id, arweave_tx_id, content_sha256, title, status)
		VALUES ($1, $2, $3, $4, $5, 'published')
	`, subID, walletID, "cg-" + strings.ReplaceAll(subID.String(), "-", ""), hash, testSubTitle)
	if err != nil {
		t.Fatalf("seed submission: %v", err)
	}

	masterKey := fmt.Sprintf("%s/%s/master.m3u8", testBucket, subID)
	variantKey := fmt.Sprintf("%s/%s/%s/playlist.m3u8", testBucket, subID, variantLabel)
	_, err = pool.Exec(ctx, `
		INSERT INTO submission_artifacts
			(submission_id, type, storage_backend, storage_key, content_type, metadata)
		VALUES
			($1, 'master_playlist', 'minio', $2, 'application/vnd.apple.mpegurl', '{}'::jsonb),
			($1, $3, 'minio', $4, 'application/vnd.apple.mpegurl', '{}'::jsonb)
	`, subID, masterKey, "rendition_"+variantLabel, variantKey)
	if err != nil {
		t.Fatalf("seed artifacts: %v", err)
	}

	objects := []struct{ key, body, typ string }{
		{fmt.Sprintf("%s/master.m3u8", subID), masterPlaylist, "application/vnd.apple.mpegurl"},
		{fmt.Sprintf("%s/%s/playlist.m3u8", subID, variantLabel), variantPlaylist, "application/vnd.apple.mpegurl"},
		{fmt.Sprintf("%s/%s/segment_00001.ts", subID, variantLabel), segmentBody, "video/mp2t"},
	}
	for _, o := range objects {
		if _, err := mc.PutObject(ctx, testBucket, o.key, strings.NewReader(o.body),
			int64(len(o.body)), minio.PutObjectOptions{ContentType: o.typ}); err != nil {
			t.Fatalf("seed minio %s: %v", o.key, err)
		}
	}
}

// --- tests ---------------------------------------------------------------

func TestE2E_CreateSession_ThenFullPlaybackFlow(t *testing.T) {
	e := setupE2E(t)

	// 1. Create session.
	reqBody, _ := json.Marshal(map[string]any{
		"submissionId": e.submission.String(),
		"viewerId":     "viewer-1",
	})
	resp, err := http.Post(e.server.URL+"/v1/playback/sessions", "application/json", bytes.NewReader(reqBody))
	if err != nil {
		t.Fatalf("POST sessions: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("session create: %d %s", resp.StatusCode, body)
	}
	var sess playback.Session
	if err := json.NewDecoder(resp.Body).Decode(&sess); err != nil {
		t.Fatalf("decode session: %v", err)
	}
	if sess.Token == "" || !strings.Contains(sess.MasterPlaylistURL, e.submission.String()) {
		t.Fatalf("bad session: %+v", sess)
	}

	// 2. Fetch master playlist.
	masterResp, err := http.Get(sess.MasterPlaylistURL)
	if err != nil {
		t.Fatalf("GET master: %v", err)
	}
	defer masterResp.Body.Close()
	if masterResp.StatusCode != 200 {
		t.Fatalf("master status %d", masterResp.StatusCode)
	}
	masterBody, _ := io.ReadAll(masterResp.Body)
	masterStr := string(masterBody)
	if !strings.Contains(masterStr, "/v1/playback/"+e.submission.String()+"/"+variantLabel+"/playlist.m3u8") {
		t.Fatalf("master not rewritten: %s", masterStr)
	}

	// 3. Fetch variant playlist via the rewritten URL.
	variantURL := extractFirstHTTPURL(masterStr)
	if variantURL == "" {
		t.Fatalf("no variant url in master: %s", masterStr)
	}
	variantResp, err := http.Get(variantURL)
	if err != nil {
		t.Fatalf("GET variant: %v", err)
	}
	defer variantResp.Body.Close()
	if variantResp.StatusCode != 200 {
		t.Fatalf("variant status %d", variantResp.StatusCode)
	}
	variantBody, _ := io.ReadAll(variantResp.Body)
	variantStr := string(variantBody)
	if !strings.Contains(variantStr, "/v1/playback/"+e.submission.String()+"/"+variantLabel+"/segment_00001.ts") {
		t.Fatalf("variant segment not rewritten: %s", variantStr)
	}

	// 4. Fetch segment (full response).
	segURL := extractFirstHTTPURL(variantStr)
	segResp, err := http.Get(segURL)
	if err != nil {
		t.Fatalf("GET segment: %v", err)
	}
	defer segResp.Body.Close()
	if segResp.StatusCode != 200 {
		t.Fatalf("segment status %d", segResp.StatusCode)
	}
	if ct := segResp.Header.Get("Content-Type"); ct != "video/mp2t" {
		t.Fatalf("segment content-type: %q", ct)
	}
	if ar := segResp.Header.Get("Accept-Ranges"); ar != "bytes" {
		t.Fatalf("missing Accept-Ranges: %q", ar)
	}
	body, _ := io.ReadAll(segResp.Body)
	if string(body) != segmentBody {
		t.Fatalf("segment body mismatch: got %q", body)
	}

	// 5. Range request.
	req, _ := http.NewRequest("GET", segURL, nil)
	req.Header.Set("Range", "bytes=5-10")
	rangeResp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("range GET: %v", err)
	}
	defer rangeResp.Body.Close()
	if rangeResp.StatusCode != 206 {
		t.Fatalf("range status: %d", rangeResp.StatusCode)
	}
	if cr := rangeResp.Header.Get("Content-Range"); !strings.HasPrefix(cr, "bytes 5-10/") {
		t.Fatalf("bad Content-Range: %q", cr)
	}
	rangeBody, _ := io.ReadAll(rangeResp.Body)
	if string(rangeBody) != segmentBody[5:11] {
		t.Fatalf("range body: got %q want %q", rangeBody, segmentBody[5:11])
	}
}

func TestE2E_Session_UnknownSubmission_Returns404(t *testing.T) {
	e := setupE2E(t)
	reqBody, _ := json.Marshal(map[string]any{"submissionId": uuid.New().String()})
	resp, err := http.Post(e.server.URL+"/v1/playback/sessions", "application/json", bytes.NewReader(reqBody))
	if err != nil {
		t.Fatalf("POST: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 404 {
		t.Fatalf("expected 404, got %d", resp.StatusCode)
	}
}

func TestE2E_Master_RejectsBadToken(t *testing.T) {
	e := setupE2E(t)
	u := fmt.Sprintf("%s/v1/playback/%s/master.m3u8?t=garbage", e.server.URL, e.submission)
	resp, err := http.Get(u)
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 401 {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
}

func TestE2E_Master_RejectsTokenForDifferentSubmission(t *testing.T) {
	e := setupE2E(t)
	token, _, _ := e.signer.Issue(uuid.New().String(), "")
	u := fmt.Sprintf("%s/v1/playback/%s/master.m3u8?t=%s",
		e.server.URL, e.submission, url.QueryEscape(token))
	resp, err := http.Get(u)
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 401 {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
}

// extractFirstHTTPURL returns the first line starting with http(s):// from
// the playlist. Simple enough to avoid bringing a full m3u8 parser into
// tests where the fixture is deterministic.
func extractFirstHTTPURL(body string) string {
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "http://") || strings.HasPrefix(line, "https://") {
			return line
		}
	}
	return ""
}
