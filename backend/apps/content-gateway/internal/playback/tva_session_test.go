package playback_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/cinema/content-gateway/internal/config"
	"github.com/cinema/content-gateway/internal/db"
	"github.com/cinema/content-gateway/internal/playback"
	"github.com/cinema/content-gateway/internal/session"
	"github.com/cinema/content-gateway/internal/storage"
)

// Focused integration test for the TVA session path. Unlike the MinIO
// flow, we do NOT need to seed any MinIO objects — the whole point of the
// TVA backend is that content-gateway never touches the bytes. We only
// need:
//   1. A published submission row
//   2. A master_playlist artifact with storage_backend='tva' and
//      storage_key='tva/<video_id>'
//
// The session endpoint should respond with masterPlaylistUrl pointing
// straight at the Theta CDN base.

const testTVAPlaybackBase = "https://media.thetavideoapi.test"

func TestE2E_TVASession_ReturnsThetaCDNURLDirectly(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	dsn := "postgres://cinema:cinema_dev@localhost:58432/cinema?sslmode=disable"
	pool, err := db.Open(ctx, config.DB{
		DSN: dsn, MaxConns: 2, MinConns: 1,
		MaxConnLifetime: 10 * time.Minute, ConnectTimeout: 2 * time.Second,
	})
	if err != nil {
		t.Skipf("postgres unavailable: %v", err)
	}
	t.Cleanup(pool.Close)

	minioWrap, err := storage.New(config.MinIO{
		Endpoint: "localhost:58900", AccessKey: "cinema",
		SecretKey: "cinema_dev_secret", Secure: false,
		RenditionsBucket: "cinema-renditions",
	})
	if err != nil {
		t.Skipf("minio client create failed: %v", err)
	}

	videoID := "vid_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:12]
	subID := uuid.New()

	// Seed wallet + submission(status=published) + tva master_playlist artifact.
	walletID := uuid.New()
	_, err = pool.Exec(ctx, `INSERT INTO wallets (id, chain, address) VALUES ($1, 'eip155', $2)`,
		walletID, "0xtva"+strings.ReplaceAll(walletID.String(), "-", "")+"aaaaaaaa")
	if err != nil {
		t.Skipf("seed wallet: %v", err)
	}
	hash := make([]byte, 32)
	hash[0] = 0xFF
	_, err = pool.Exec(ctx, `
		INSERT INTO submissions (id, wallet_id, arweave_tx_id, content_sha256, title, status)
		VALUES ($1, $2, $3, $4, 'tva test', 'published')
	`, subID, walletID, "tva-"+strings.ReplaceAll(subID.String(), "-", ""), hash)
	if err != nil {
		t.Fatalf("seed submission: %v", err)
	}
	metadata := fmt.Sprintf(`{"tva_video_id":%q,"public_url":%q}`,
		videoID,
		fmt.Sprintf("%s/%s/master.m3u8", testTVAPlaybackBase, videoID),
	)
	_, err = pool.Exec(ctx, `
		INSERT INTO submission_artifacts
			(submission_id, type, storage_backend, storage_key, content_type, metadata)
		VALUES ($1, 'master_playlist', 'tva', $2, 'application/vnd.apple.mpegurl', $3::jsonb)
	`, subID, "tva/"+videoID, metadata)
	if err != nil {
		t.Fatalf("seed artifact: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM submissions WHERE id = $1`, subID)
		_, _ = pool.Exec(context.Background(), `DELETE FROM wallets WHERE id = $1`, walletID)
	})

	signer := session.NewSigner("cinema-test-signing-key-0123456789abcd", time.Hour)
	repo := playback.NewRepo(pool)

	mux := chi.NewRouter()
	srv := httptest.NewUnstartedServer(mux)
	srv.Start()
	t.Cleanup(srv.Close)

	svc := playback.NewService(repo, minioWrap, signer, srv.URL, testTVAPlaybackBase, zap.NewNop())
	h := playback.NewHandler(svc)
	mux.Route("/v1/playback", h.Mount)

	// Ask for a session; expect a Theta CDN URL back, NOT a gateway URL.
	reqBody, _ := json.Marshal(map[string]any{
		"submissionId": subID.String(),
	})
	resp, err := http.Post(srv.URL+"/v1/playback/sessions", "application/json", bytes.NewReader(reqBody))
	if err != nil {
		t.Fatalf("POST sessions: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("session status %d: %s", resp.StatusCode, body)
	}

	var sess playback.Session
	if err := json.NewDecoder(resp.Body).Decode(&sess); err != nil {
		t.Fatalf("decode: %v", err)
	}

	wantURL := fmt.Sprintf("%s/%s/master.m3u8", testTVAPlaybackBase, videoID)
	if sess.MasterPlaylistURL != wantURL {
		t.Fatalf("masterPlaylistUrl = %q want %q", sess.MasterPlaylistURL, wantURL)
	}
	if sess.Token == "" {
		t.Fatal("token should be minted even for TVA path (for future analytics)")
	}
	// The gateway URL shape (/v1/playback/...) must NOT leak for a TVA
	// session — the whole benefit is that our gateway is out of the hot path.
	if strings.Contains(sess.MasterPlaylistURL, "/v1/playback/") {
		t.Fatalf("tva session returned a gateway URL: %s", sess.MasterPlaylistURL)
	}
}
