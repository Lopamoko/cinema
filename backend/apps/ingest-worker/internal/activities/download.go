package activities

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.temporal.io/sdk/activity"
	"go.uber.org/zap"

	"github.com/cinema/ingest-worker/internal/config"
	"github.com/cinema/ingest-worker/internal/storage"
)

// DownloadResult is the serialized output of DownloadMaster. Workflow
// subsequent activities get the storage key and probed metadata we already
// extracted from HTTP headers (size, content-type), avoiding redundant
// STAT calls downstream.
type DownloadResult struct {
	Bucket       string `json:"bucket"`
	StorageKey   string `json:"storageKey"`
	Bytes        int64  `json:"bytes"`
	ContentType  string `json:"contentType"`
	GatewayURL   string `json:"gatewayUrl"`
	DurationSecs int    `json:"durationSecs,omitempty"`
}

type DownloadActivities struct {
	Pool     *pgxpool.Pool
	Storage  *storage.Client
	HTTP     *http.Client
	Arweave  config.Arweave
	Log      *zap.Logger
}

// DownloadMaster streams the master file from an Arweave gateway to the
// staging MinIO bucket and records the artifact in the DB.
//
// The activity is idempotent: retries re-upload the object under the same
// content-addressed key. MinIO will happily overwrite; Postgres UPSERTs.
// Temporal's heartbeat mechanism is used so long downloads do not time out
// mid-transfer.
func (d *DownloadActivities) DownloadMaster(ctx context.Context, submissionID, arweaveTxID string) (DownloadResult, error) {
	id, err := uuid.Parse(submissionID)
	if err != nil {
		return DownloadResult{}, fmt.Errorf("bad submissionID: %w", err)
	}

	gatewayURL, err := joinURL(d.Arweave.GatewayURL, "/"+arweaveTxID)
	if err != nil {
		return DownloadResult{}, err
	}

	key := fmt.Sprintf("masters/%s/%s", submissionID, arweaveTxID)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, gatewayURL, nil)
	if err != nil {
		return DownloadResult{}, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Accept", "*/*")

	resp, err := d.HTTP.Do(req)
	if err != nil {
		return DownloadResult{}, fmt.Errorf("arweave gateway fetch: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return DownloadResult{}, fmt.Errorf("arweave gateway status %d", resp.StatusCode)
	}

	// Heartbeat periodically. The wrapped reader forwards bytes while
	// reminding Temporal that the activity is still making progress.
	pr := &progressReader{
		r:         resp.Body,
		ctx:       ctx,
		beat:      15 * time.Second,
		lastBeat:  time.Now(),
	}

	contentType := resp.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	if err := d.Storage.PutStream(ctx, d.Storage.StagingBucket(), key, pr, resp.ContentLength, contentType); err != nil {
		return DownloadResult{}, fmt.Errorf("minio put: %w", err)
	}

	if err := upsertArtifact(ctx, d.Pool, id, artifactRow{
		Type:           "master_staging",
		StorageBackend: "minio",
		StorageKey:     d.Storage.StagingBucket() + "/" + key,
		Bytes:          pr.bytes,
		ContentType:    contentType,
		Metadata: map[string]any{
			"arweave_tx_id":  arweaveTxID,
			"gateway_url":    gatewayURL,
			"http_status":    resp.StatusCode,
		},
	}); err != nil {
		return DownloadResult{}, err
	}

	d.Log.Info("master downloaded",
		zap.String("submission_id", submissionID),
		zap.String("tx_id", arweaveTxID),
		zap.Int64("bytes", pr.bytes),
	)

	return DownloadResult{
		Bucket:      d.Storage.StagingBucket(),
		StorageKey:  key,
		Bytes:       pr.bytes,
		ContentType: contentType,
		GatewayURL:  gatewayURL,
	}, nil
}

// progressReader wraps an io.Reader and heartbeats the Temporal activity
// periodically while bytes are flowing. Without this, large downloads would
// hit StartToCloseTimeout even though they are making progress.
type progressReader struct {
	r        io.Reader
	ctx      context.Context
	beat     time.Duration
	lastBeat time.Time
	bytes    int64
}

func (p *progressReader) Read(b []byte) (int, error) {
	n, err := p.r.Read(b)
	p.bytes += int64(n)
	if time.Since(p.lastBeat) >= p.beat {
		activity.RecordHeartbeat(p.ctx, p.bytes)
		p.lastBeat = time.Now()
	}
	return n, err
}

func joinURL(base, path string) (string, error) {
	u, err := url.Parse(base)
	if err != nil {
		return "", fmt.Errorf("parse base: %w", err)
	}
	u.Path = strings.TrimRight(u.Path, "/") + path
	return u.String(), nil
}

type artifactRow struct {
	Type           string
	StorageBackend string
	StorageKey     string
	Bytes          int64
	ContentType    string
	Metadata       map[string]any
}

func upsertArtifact(ctx context.Context, pool *pgxpool.Pool, submissionID uuid.UUID, row artifactRow) error {
	meta, err := json.Marshal(row.Metadata)
	if err != nil {
		return fmt.Errorf("marshal artifact metadata: %w", err)
	}
	_, err = pool.Exec(ctx, `
		INSERT INTO submission_artifacts
			(submission_id, type, storage_backend, storage_key, bytes, content_type, metadata)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (submission_id, type) DO UPDATE SET
			storage_backend = EXCLUDED.storage_backend,
			storage_key     = EXCLUDED.storage_key,
			bytes           = EXCLUDED.bytes,
			content_type    = EXCLUDED.content_type,
			metadata        = EXCLUDED.metadata
	`, submissionID, row.Type, row.StorageBackend, row.StorageKey, row.Bytes, row.ContentType, meta)
	if err != nil {
		return fmt.Errorf("upsert artifact: %w", err)
	}
	return nil
}
