package tva_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/cinema/ingest-worker/internal/tva"
)

// mockTVA captures requests so tests can assert on auth headers and
// request bodies. It is intentionally opinionated about path shapes so
// typos in the client surface as 404s.
type mockTVA struct {
	srv          *httptest.Server
	uploadReqs   int
	videoReqs    int
	getStateLog  []string
	putBodyBytes int
	// returnState drives the sequence of states GET /video/:id returns;
	// tests fill it with e.g. ["queued", "progress", "success"].
	returnState []string
}

func newMockTVA(t *testing.T, putTarget *string) *mockTVA {
	t.Helper()
	m := &mockTVA{}

	// Start the "presigned PUT" target first so we can embed its URL in
	// the upload response.
	putServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Errorf("put server: wrong method %s", r.Method)
		}
		body, _ := io.ReadAll(r.Body)
		m.putBodyBytes = len(body)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(putServer.Close)
	*putTarget = putServer.URL

	m.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Auth headers MUST be present on every control-plane call.
		if r.Header.Get("x-tva-sa-id") == "" || r.Header.Get("x-tva-sa-secret") == "" {
			http.Error(w, "missing creds", http.StatusUnauthorized)
			return
		}

		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/upload":
			m.uploadReqs++
			_ = json.NewEncoder(w).Encode(map[string]any{
				"body": []map[string]any{
					{"id": "upl_abc", "presigned_url": *putTarget},
				},
			})
		case r.Method == http.MethodPost && r.URL.Path == "/video":
			m.videoReqs++
			var req map[string]any
			_ = json.NewDecoder(r.Body).Decode(&req)
			if req["source_upload_id"] != "upl_abc" {
				http.Error(w, "upload id mismatch", http.StatusBadRequest)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"body": map[string]any{"id": "vid_xyz", "state": "queued"},
			})
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/video/"):
			idx := len(m.getStateLog)
			state := "success"
			if idx < len(m.returnState) {
				state = m.returnState[idx]
			}
			m.getStateLog = append(m.getStateLog, state)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"body": map[string]any{"id": "vid_xyz", "state": state},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(m.srv.Close)
	return m
}

func newTestClient(t *testing.T, endpoint string) *tva.Client {
	t.Helper()
	c, err := tva.New(tva.Config{
		APIEndpoint:  endpoint,
		PlaybackBase: "https://media.example",
		SAID:         "sa-id",
		SASecret:     "sa-secret",
		HTTPTimeout:  5 * time.Second,
	})
	if err != nil {
		t.Fatalf("new client: %v", err)
	}
	return c
}

func TestNew_MissingCredsFails(t *testing.T) {
	if _, err := tva.New(tva.Config{APIEndpoint: "https://x"}); err == nil {
		t.Fatal("expected error on empty creds")
	}
}

func TestCreateUpload_ReturnsIDAndPresignedURL(t *testing.T) {
	var putURL string
	m := newMockTVA(t, &putURL)
	c := newTestClient(t, m.srv.URL)

	up, err := c.CreateUpload(context.Background())
	if err != nil {
		t.Fatalf("CreateUpload: %v", err)
	}
	if up.ID != "upl_abc" || up.PresignedURL != putURL {
		t.Fatalf("unexpected upload: %+v", up)
	}
	if m.uploadReqs != 1 {
		t.Fatalf("expected 1 upload call, got %d", m.uploadReqs)
	}
}

func TestPutObject_SendsBytesToPresignedURL(t *testing.T) {
	var putURL string
	m := newMockTVA(t, &putURL)
	c := newTestClient(t, m.srv.URL)

	body := strings.NewReader("fake master bytes 0123456789")
	if err := c.PutObject(context.Background(), putURL, body, int64(body.Len())); err != nil {
		t.Fatalf("PutObject: %v", err)
	}
	if m.putBodyBytes != 28 {
		t.Fatalf("expected 28 bytes put, got %d", m.putBodyBytes)
	}
}

func TestCreateVideo_ReturnsVideoRef(t *testing.T) {
	var putURL string
	m := newMockTVA(t, &putURL)
	c := newTestClient(t, m.srv.URL)

	v, err := c.CreateVideo(context.Background(), "upl_abc", "public")
	if err != nil {
		t.Fatalf("CreateVideo: %v", err)
	}
	if v.ID != "vid_xyz" {
		t.Fatalf("video id: %q", v.ID)
	}
	if m.videoReqs != 1 {
		t.Fatalf("expected 1 video call, got %d", m.videoReqs)
	}
}

func TestGetVideo_ReflectsServerState(t *testing.T) {
	var putURL string
	m := newMockTVA(t, &putURL)
	m.returnState = []string{"progress", "success"}
	c := newTestClient(t, m.srv.URL)

	v1, err := c.GetVideo(context.Background(), "vid_xyz")
	if err != nil || v1.State != "progress" {
		t.Fatalf("first get: %+v err=%v", v1, err)
	}
	v2, err := c.GetVideo(context.Background(), "vid_xyz")
	if err != nil || v2.State != "success" {
		t.Fatalf("second get: %+v err=%v", v2, err)
	}
}

func TestPlaybackURL_UsesPlaybackBase(t *testing.T) {
	var putURL string
	m := newMockTVA(t, &putURL)
	c := newTestClient(t, m.srv.URL)

	u := c.PlaybackURL("vid_xyz")
	want := "https://media.example/vid_xyz/master.m3u8"
	if u != want {
		t.Fatalf("url = %q want %q", u, want)
	}
}

func TestCreateUpload_MissingAuthRejected(t *testing.T) {
	// A client with empty creds cannot even be constructed — we verify
	// that indirectly by forcing a non-2xx response from a server that
	// requires creds.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-tva-sa-id") == "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	c, err := tva.New(tva.Config{
		APIEndpoint: srv.URL, PlaybackBase: "https://media.x",
		SAID: "id", SASecret: "secret",
	})
	if err != nil {
		t.Fatalf("new: %v", err)
	}

	// Client SHOULD always send creds, so this call 404s (no handler
	// matches), not 401s. Confirms the client never accidentally drops
	// headers.
	if _, err := c.CreateUpload(context.Background()); err == nil {
		t.Fatalf("expected error (non-2xx) from mock")
	} else if strings.Contains(err.Error(), "401") || strings.Contains(err.Error(), "unauthorized") {
		t.Fatalf("client dropped auth headers: %v", err)
	}
}

func TestCall_ReturnsSnippetOnError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "the master encoding is unsupported", http.StatusUnprocessableEntity)
	}))
	defer srv.Close()

	c, _ := tva.New(tva.Config{
		APIEndpoint: srv.URL, PlaybackBase: "x", SAID: "a", SASecret: "b",
	})
	_, err := c.CreateUpload(context.Background())
	if err == nil {
		t.Fatalf("expected error")
	}
	if !strings.Contains(err.Error(), "422") {
		t.Fatalf("status not in error: %v", err)
	}
	if !strings.Contains(err.Error(), "unsupported") {
		t.Fatalf("body snippet not in error: %v", err)
	}
}

// ensure stable error for network issues
func TestCall_NetworkError(t *testing.T) {
	c, _ := tva.New(tva.Config{
		APIEndpoint: "http://127.0.0.1:1", // unlikely to be listening
		PlaybackBase: "x", SAID: "a", SASecret: "b",
		HTTPTimeout: 500 * time.Millisecond,
	})
	_, err := c.CreateUpload(context.Background())
	if err == nil {
		t.Fatal("expected network error")
	}
	if errors.Is(err, context.DeadlineExceeded) {
		t.Skip("system-specific timing; either refused or timed out is fine")
	}
}
