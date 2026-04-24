// Package tva is a minimal client for the Theta Video API.
//
// Flow we exercise, end-to-end:
//
//  1. CreateUpload — POST /upload with SA credentials. Returns an ID and
//     a presigned URL. One-shot: never log the presigned URL, it is a
//     write-capability token to Theta's storage.
//  2. PutObject    — PUT the master bytes to the presigned URL.
//  3. CreateVideo  — POST /video with the source_upload_id. Theta starts
//     its own transcoding pipeline and returns a video_id.
//  4. GetVideo     — GET /video/{id} polled until state == "success"
//     (or "error" — terminal failure).
//  5. Playback URL — derived as {PlaybackBase}/{video_id}/master.m3u8.
//
// Every API call carries x-tva-sa-id + x-tva-sa-secret. The client logs
// the endpoint and method but NEVER the credentials or the presigned URL.
package tva

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// TVA state strings. The full set is larger (queued, progress, preparing,
// uploading, transcoding...) but we only branch on terminal states.
const (
	StateSuccess = "success"
	StateFailed  = "error"
)

// Client is the thin HTTP wrapper. Safe for concurrent use.
type Client struct {
	http     *http.Client
	endpoint string
	playback string
	said     string
	sasec    string
}

// Config captures everything Client needs. Separate struct so tests can
// craft a client without importing the app's config package.
type Config struct {
	APIEndpoint  string
	PlaybackBase string
	SAID         string
	SASecret     string
	HTTPTimeout  time.Duration
}

// New builds a client. Returns an error on empty credentials so a
// misconfigured worker fails at boot, not on first request.
func New(cfg Config) (*Client, error) {
	if cfg.SAID == "" || cfg.SASecret == "" {
		return nil, errors.New("tva: credentials required (TVA_SA_ID + TVA_SA_SECRET)")
	}
	if cfg.APIEndpoint == "" {
		cfg.APIEndpoint = "https://api.thetavideoapi.com"
	}
	if cfg.PlaybackBase == "" {
		cfg.PlaybackBase = "https://media.thetavideoapi.com"
	}
	if cfg.HTTPTimeout <= 0 {
		cfg.HTTPTimeout = 60 * time.Second
	}
	return &Client{
		http:     &http.Client{Timeout: cfg.HTTPTimeout},
		endpoint: strings.TrimRight(cfg.APIEndpoint, "/"),
		playback: strings.TrimRight(cfg.PlaybackBase, "/"),
		said:     cfg.SAID,
		sasec:    cfg.SASecret,
	}, nil
}

// Upload is the presigned upload descriptor returned by CreateUpload.
// PresignedURL is short-lived and write-capability; treat it like a token.
type Upload struct {
	ID           string `json:"id"`
	PresignedURL string `json:"presigned_url"`
}

// CreateUpload asks TVA for an upload slot. Returns the upload id and a
// presigned URL the caller must PUT bytes to.
func (c *Client) CreateUpload(ctx context.Context) (Upload, error) {
	var body struct {
		Body []Upload `json:"body"`
	}
	if err := c.call(ctx, http.MethodPost, "/upload", nil, &body); err != nil {
		return Upload{}, err
	}
	if len(body.Body) == 0 {
		return Upload{}, errors.New("tva: empty upload body")
	}
	return body.Body[0], nil
}

// PutObject streams the master file bytes to TVA's presigned URL. The
// presigned URL comes from CreateUpload — it is NOT authenticated by the
// service account headers; do not add them, TVA's storage backend rejects
// them as unexpected.
func (c *Client) PutObject(ctx context.Context, presignedURL string, body io.Reader, size int64) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, presignedURL, body)
	if err != nil {
		return fmt.Errorf("tva put: build request: %w", err)
	}
	if size >= 0 {
		req.ContentLength = size
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("tva put: do: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		snippet := readSnippet(resp.Body)
		return fmt.Errorf("tva put: status %d: %s", resp.StatusCode, snippet)
	}
	return nil
}

// VideoRef is the handle TVA returns after we ask it to transcode an
// uploaded object. The ID is used in playback URLs and for polling.
type VideoRef struct {
	ID        string `json:"id"`
	State     string `json:"state"`
	CreatedAt int64  `json:"created_at,omitempty"`
}

// CreateVideo initiates Theta's transcoding pipeline for an uploaded
// master. The playbackPolicy controls whether the resulting video is
// publicly streamable or requires DRM. Phase 4b uses "public".
func (c *Client) CreateVideo(ctx context.Context, uploadID string, playbackPolicy string) (VideoRef, error) {
	if playbackPolicy == "" {
		playbackPolicy = "public"
	}
	reqBody := map[string]any{
		"source_upload_id": uploadID,
		"playback_policy":  playbackPolicy,
	}
	var respBody struct {
		Body VideoRef `json:"body"`
	}
	if err := c.call(ctx, http.MethodPost, "/video", reqBody, &respBody); err != nil {
		return VideoRef{}, err
	}
	if respBody.Body.ID == "" {
		return VideoRef{}, errors.New("tva: empty video id in response")
	}
	return respBody.Body, nil
}

// GetVideo polls for a video's current state. Terminal states are
// StateSuccess and StateFailed.
func (c *Client) GetVideo(ctx context.Context, videoID string) (VideoRef, error) {
	var body struct {
		Body VideoRef `json:"body"`
	}
	if err := c.call(ctx, http.MethodGet, "/video/"+videoID, nil, &body); err != nil {
		return VideoRef{}, err
	}
	return body.Body, nil
}

// PlaybackURL builds the HLS master URL for a finished video. The caller
// is responsible for passing a video id that reached StateSuccess.
func (c *Client) PlaybackURL(videoID string) string {
	return fmt.Sprintf("%s/%s/master.m3u8", c.playback, videoID)
}

// call issues an authenticated JSON request and decodes the response body
// into `out` (may be nil). Non-2xx statuses surface as errors including
// a trimmed response snippet for logs — the credentials are NEVER
// echoed back, only the endpoint + method + status.
func (c *Client) call(ctx context.Context, method, path string, body any, out any) error {
	var buf io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("tva: marshal body: %w", err)
		}
		buf = bytes.NewReader(raw)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.endpoint+path, buf)
	if err != nil {
		return fmt.Errorf("tva: build request: %w", err)
	}
	req.Header.Set("x-tva-sa-id", c.said)
	req.Header.Set("x-tva-sa-secret", c.sasec)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("tva: %s %s: %w", method, path, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		snippet := readSnippet(resp.Body)
		return fmt.Errorf("tva: %s %s: status %d: %s", method, path, resp.StatusCode, snippet)
	}
	if out != nil {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			return fmt.Errorf("tva: %s %s: decode: %w", method, path, err)
		}
	}
	return nil
}

// readSnippet reads up to 1 KiB of the response body and returns it as a
// string for error messages. Large error bodies (Theta's error pages)
// are truncated so log aggregators stay readable.
func readSnippet(r io.Reader) string {
	buf := make([]byte, 1024)
	n, _ := io.ReadFull(r, buf)
	return strings.TrimSpace(string(buf[:n]))
}
