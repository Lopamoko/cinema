package activities_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"go.uber.org/zap"

	"github.com/cinema/ingest-worker/internal/activities"
	"github.com/cinema/ingest-worker/internal/config"
	"github.com/cinema/ingest-worker/internal/storage"
)

const testPayload = "hello cinema master bytes"

func stubArweaveGateway(t *testing.T, txID string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/"+txID) {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "video/mp4")
		w.Header().Set("Content-Length", fmt.Sprintf("%d", len(testPayload)))
		_, _ = io.Copy(w, strings.NewReader(testPayload))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func newMinIOTestClient(t *testing.T, bucket string) (*storage.Client, config.MinIO) {
	t.Helper()
	cfg := config.MinIO{
		Endpoint:      "localhost:58900",
		AccessKey:     "cinema",
		SecretKey:     "cinema_dev_secret",
		Secure:        false,
		StagingBucket: bucket,
		PreviewBucket: bucket,
	}
	if v := os.Getenv("MINIO_ENDPOINT"); v != "" {
		cfg.Endpoint = v
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	client, err := storage.New(ctx, cfg)
	if err != nil {
		t.Skipf("minio unavailable: %v", err)
	}
	return client, cfg
}

func TestDownloadActivities_StreamsToMinIOAndRecordsArtifact(t *testing.T) {
	pool := openPool(t)
	id := insertTestSubmission(t, pool)
	store, minCfg := newMinIOTestClient(t, "cinema-test-downloads")

	txID := "downloadTestIddownloadTestIddownloadTestId_"
	stub := stubArweaveGateway(t, txID)

	act := &activities.DownloadActivities{
		Pool:    pool,
		Storage: store,
		HTTP:    &http.Client{Timeout: 5 * time.Second},
		Arweave: config.Arweave{GatewayURL: stub.URL, HTTPTimeout: 5 * time.Second},
		Log:     zap.NewNop(),
	}

	res, err := act.DownloadMaster(context.Background(), id.String(), txID)
	if err != nil {
		t.Fatalf("DownloadMaster: %v", err)
	}
	if res.Bytes != int64(len(testPayload)) {
		t.Fatalf("bytes = %d, want %d", res.Bytes, len(testPayload))
	}
	if res.StorageKey == "" || res.Bucket != minCfg.StagingBucket {
		t.Fatalf("unexpected result: %+v", res)
	}

	// Confirm bytes actually landed in MinIO.
	mc, err := minio.New(minCfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(minCfg.AccessKey, minCfg.SecretKey, ""),
		Secure: minCfg.Secure,
	})
	if err != nil {
		t.Fatalf("minio new: %v", err)
	}
	obj, err := mc.GetObject(context.Background(), res.Bucket, res.StorageKey, minio.GetObjectOptions{})
	if err != nil {
		t.Fatalf("minio get: %v", err)
	}
	defer obj.Close()
	got, err := io.ReadAll(obj)
	if err != nil {
		t.Fatalf("read object: %v", err)
	}
	if string(got) != testPayload {
		t.Fatalf("payload mismatch: %q", got)
	}

	// Artifact row must exist with type=master_staging.
	var typeGot string
	var bytes int64
	if err := pool.QueryRow(context.Background(),
		`SELECT type, bytes FROM submission_artifacts WHERE submission_id = $1`, id).Scan(&typeGot, &bytes); err != nil {
		t.Fatalf("select artifact: %v", err)
	}
	if typeGot != "master_staging" || bytes != int64(len(testPayload)) {
		t.Fatalf("artifact row wrong: type=%s bytes=%d", typeGot, bytes)
	}
}
