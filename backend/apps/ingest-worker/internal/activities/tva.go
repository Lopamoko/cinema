package activities

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"go.temporal.io/sdk/activity"
	"go.uber.org/zap"

	"github.com/cinema/ingest-worker/internal/config"
	"github.com/cinema/ingest-worker/internal/tva"
)

// TVAActivities bundles the three activities that drive the Theta Video
// API delivery path: upload, wait, and record artifact.
//
// The client is constructed once and reused across activity invocations —
// TVA's service-account auth is stateless per-request, but reusing the
// http.Client's connection pool matters for large uploads.
type TVAActivities struct {
	Pool   *pgxpool.Pool
	Client *tva.Client
	MinIO  config.MinIO
	Poll   PollConfig
	Log    *zap.Logger
}

// PollConfig controls WaitForTVA's retry loop. Kept as a struct so tests
// can pass short values without monkey-patching globals.
type PollConfig struct {
	Interval time.Duration
	Timeout  time.Duration
}

// UploadToTVAResult carries the TVA identifiers needed by the next step.
type UploadToTVAResult struct {
	UploadID string `json:"uploadId"`
	VideoID  string `json:"videoId"`
}

// UploadToTVA streams the submission's master file from MinIO staging to
// the Theta Video API:
//
//  1. Ask TVA for a presigned upload URL.
//  2. Open a ranged stream from MinIO (stat first, get a reader).
//  3. PUT the bytes to the presigned URL.
//  4. POST /video to kick off TVA-side transcoding.
//
// Activity is idempotent by accident: Temporal retries re-run the full
// sequence, TVA allocates a fresh upload each time. The VideoID recorded
// on the artifact row reflects the latest successful run.
func (a *TVAActivities) UploadToTVA(ctx context.Context, submissionID, srcBucket, srcKey string) (UploadToTVAResult, error) {
	// Heartbeat during the long steps. TVA uploads can be multi-GB and
	// multi-minute; without this the activity times out even if bytes are
	// flowing.
	heart := time.NewTicker(15 * time.Second)
	defer heart.Stop()
	go func() {
		for range heart.C {
			activity.RecordHeartbeat(ctx, time.Now())
		}
	}()

	upload, err := a.Client.CreateUpload(ctx)
	if err != nil {
		return UploadToTVAResult{}, fmt.Errorf("tva create upload: %w", err)
	}

	mc, err := minio.New(a.MinIO.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(a.MinIO.AccessKey, a.MinIO.SecretKey, ""),
		Secure: a.MinIO.Secure,
	})
	if err != nil {
		return UploadToTVAResult{}, fmt.Errorf("minio client: %w", err)
	}

	stat, err := mc.StatObject(ctx, srcBucket, srcKey, minio.StatObjectOptions{})
	if err != nil {
		return UploadToTVAResult{}, fmt.Errorf("minio stat %s/%s: %w", srcBucket, srcKey, err)
	}

	obj, err := mc.GetObject(ctx, srcBucket, srcKey, minio.GetObjectOptions{})
	if err != nil {
		return UploadToTVAResult{}, fmt.Errorf("minio get %s/%s: %w", srcBucket, srcKey, err)
	}
	defer obj.Close()

	if err := a.Client.PutObject(ctx, upload.PresignedURL, obj, stat.Size); err != nil {
		return UploadToTVAResult{}, fmt.Errorf("tva put object: %w", err)
	}

	video, err := a.Client.CreateVideo(ctx, upload.ID, "public")
	if err != nil {
		return UploadToTVAResult{}, fmt.Errorf("tva create video: %w", err)
	}

	a.Log.Info("master pushed to TVA",
		zap.String("submission_id", submissionID),
		zap.String("tva_upload_id", upload.ID),
		zap.String("tva_video_id", video.ID),
		zap.Int64("bytes", stat.Size),
	)
	return UploadToTVAResult{UploadID: upload.ID, VideoID: video.ID}, nil
}

// WaitForTVATranscode polls TVA until the video reaches a terminal state.
// Returns a typed error for transcode failure so the workflow can treat
// it as invalid_media (the user's master was unencodable) rather than a
// retriable system error.
var ErrTVATranscodeFailed = errors.New("tva: transcoding failed")

func (a *TVAActivities) WaitForTVATranscode(ctx context.Context, videoID string) error {
	interval := a.Poll.Interval
	if interval <= 0 {
		interval = 15 * time.Second
	}
	timeout := a.Poll.Timeout
	if timeout <= 0 {
		timeout = 2 * time.Hour
	}

	deadline := time.Now().Add(timeout)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// First check is immediate; no point waiting `interval` before the
	// first probe of a just-queued video.
	for {
		video, err := a.Client.GetVideo(ctx, videoID)
		if err != nil {
			return fmt.Errorf("tva get video %s: %w", videoID, err)
		}
		switch video.State {
		case tva.StateSuccess:
			return nil
		case tva.StateFailed:
			return fmt.Errorf("%w: video %s", ErrTVATranscodeFailed, videoID)
		}
		// Let Temporal know we are still alive between polls.
		activity.RecordHeartbeat(ctx, video.State)

		if time.Now().After(deadline) {
			return fmt.Errorf("tva: poll timed out after %s (last state %q)", timeout, video.State)
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

// RecordTVAArtifact writes the `master_playlist` artifact row with
// storage_backend=tva and the TVA playback URL. The content-gateway
// session handler branches on this backend to return the Theta CDN URL
// directly rather than rewriting playlists locally.
func (a *TVAActivities) RecordTVAArtifact(ctx context.Context, submissionID, videoID string) error {
	id, err := uuid.Parse(submissionID)
	if err != nil {
		return fmt.Errorf("bad submissionID: %w", err)
	}
	playbackURL := a.Client.PlaybackURL(videoID)

	return upsertArtifact(ctx, a.Pool, id, artifactRow{
		Type:           "master_playlist",
		StorageBackend: "tva",
		// Key layout matches the MinIO convention "<bucket>/<key>" so the
		// gateway parser stays one implementation. For TVA there is no
		// bucket — we use "tva" as a logical bucket and the video id as
		// the key; the gateway reassembles the playback URL from these.
		StorageKey:  "tva/" + videoID,
		ContentType: "application/vnd.apple.mpegurl",
		Metadata: map[string]any{
			"tva_video_id": videoID,
			"public_url":   playbackURL,
		},
	})
}
