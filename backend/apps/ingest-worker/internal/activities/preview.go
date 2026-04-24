package activities

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"go.uber.org/zap"

	"github.com/cinema/ingest-worker/internal/config"
	"github.com/cinema/ingest-worker/internal/storage"
)

type PreviewActivities struct {
	Pool    *pgxpool.Pool
	Storage *storage.Client
	FFmpeg  config.FFmpeg
	MinIO   config.MinIO
	Cfg     config.Preview
	Log     *zap.Logger
	TempDir string
}

// PreviewResult tells downstream activities where the preview ended up.
type PreviewResult struct {
	Bucket     string `json:"bucket"`
	StorageKey string `json:"storageKey"`
	Bytes      int64  `json:"bytes"`
	DurationSec float64 `json:"durationSec"`
}

// GeneratePreview pulls the master from MinIO, produces a short watermarked
// low-res H.264 clip, and uploads it back to MinIO. Used by moderators to
// make approve/reject decisions without having to stream the 4K master.
func (p *PreviewActivities) GeneratePreview(ctx context.Context, submissionID, srcBucket, srcKey string, probe ProbeResult) (PreviewResult, error) {
	id, err := uuid.Parse(submissionID)
	if err != nil {
		return PreviewResult{}, fmt.Errorf("bad submissionID: %w", err)
	}

	localSrc, cleanupSrc, err := p.fetchSource(ctx, srcBucket, srcKey)
	if err != nil {
		return PreviewResult{}, err
	}
	defer cleanupSrc()

	localDst, cleanupDst := p.scratch("preview", submissionID, ".mp4")
	defer cleanupDst()

	duration := p.effectiveDuration(probe)
	if err := p.runFFmpeg(ctx, localSrc, localDst, duration); err != nil {
		return PreviewResult{}, fmt.Errorf("ffmpeg: %w", err)
	}

	key := fmt.Sprintf("previews/%s/preview.mp4", submissionID)
	bytes, err := p.Storage.PutFile(ctx, p.Storage.PreviewBucket(), key, localDst, "video/mp4")
	if err != nil {
		return PreviewResult{}, fmt.Errorf("upload preview: %w", err)
	}

	if err := upsertArtifact(ctx, p.Pool, id, artifactRow{
		Type:           "preview",
		StorageBackend: "minio",
		StorageKey:     p.Storage.PreviewBucket() + "/" + key,
		Bytes:          bytes,
		ContentType:    "video/mp4",
		Metadata: map[string]any{
			"height":        p.Cfg.Height,
			"duration_secs": duration,
			"watermark":     p.Cfg.WatermarkText,
		},
	}); err != nil {
		return PreviewResult{}, err
	}

	p.Log.Info("preview ready",
		zap.String("submission_id", submissionID),
		zap.Int64("bytes", bytes),
	)
	return PreviewResult{
		Bucket:      p.Storage.PreviewBucket(),
		StorageKey:  key,
		Bytes:       bytes,
		DurationSec: duration,
	}, nil
}

func (p *PreviewActivities) fetchSource(ctx context.Context, bucket, key string) (string, func(), error) {
	mc, err := minio.New(p.MinIO.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(p.MinIO.AccessKey, p.MinIO.SecretKey, ""),
		Secure: p.MinIO.Secure,
	})
	if err != nil {
		return "", nil, err
	}
	path, cleanup := p.scratch("master", filepath.Base(key), "")
	if err := mc.FGetObject(ctx, bucket, key, path, minio.GetObjectOptions{}); err != nil {
		cleanup()
		return "", nil, err
	}
	return path, cleanup, nil
}

func (p *PreviewActivities) scratch(kind, name, ext string) (string, func()) {
	dir := p.TempDir
	if dir == "" {
		dir = os.TempDir()
	}
	path := filepath.Join(dir, fmt.Sprintf("%s-%d-%s%s", kind, time.Now().UnixNano(), name, ext))
	return path, func() { _ = os.Remove(path) }
}

func (p *PreviewActivities) effectiveDuration(probe ProbeResult) float64 {
	max := float64(p.Cfg.MaxDurationSeconds)
	if max <= 0 {
		max = 60
	}
	if probe.DurationSec > 0 && probe.DurationSec < max {
		return probe.DurationSec
	}
	return max
}

func (p *PreviewActivities) runFFmpeg(ctx context.Context, src, dst string, duration float64) error {
	// Single-pass H.264 + AAC re-encode, downscaled to the preview height.
	// The drawtext filter stamps a watermark in the lower-right; keeps moderators
	// aware they are looking at a preview even if screenshots leak.
	vf := fmt.Sprintf(
		"scale=-2:%d,drawtext=text=%s:fontcolor=white@0.8:fontsize=18:box=1:boxcolor=black@0.5:boxborderw=6:x=w-tw-20:y=h-th-20",
		p.Cfg.Height,
		ffmpegEscape(p.Cfg.WatermarkText),
	)

	args := []string{
		"-y",
		"-hide_banner",
		"-loglevel", "error",
		"-i", src,
		"-t", strconv.FormatFloat(duration, 'f', 3, 64),
		"-vf", vf,
		"-c:v", "libx264",
		"-preset", "veryfast",
		"-crf", strconv.Itoa(p.Cfg.CRF),
		"-pix_fmt", "yuv420p",
		"-c:a", "aac",
		"-b:a", "96k",
		"-movflags", "+faststart",
		dst,
	}
	cmd := exec.CommandContext(ctx, p.FFmpeg.FFmpegBin, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return fmt.Errorf("exit: %s", string(out))
		}
		return err
	}
	return nil
}

// ffmpegEscape escapes characters that ffmpeg filter syntax treats specially.
// Watermark text is configured by operators, not user input — but keeping
// this honest means a future product decision (e.g. include a per-submission
// id in the watermark) cannot crash ffmpeg.
func ffmpegEscape(s string) string {
	r := strings.NewReplacer(
		`\`, `\\`,
		`:`, `\:`,
		`'`, `\'`,
		`,`, `\,`,
		`%`, `\%`,
	)
	return r.Replace(s)
}
