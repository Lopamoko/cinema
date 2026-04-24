package activities

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"go.uber.org/zap"

	"github.com/cinema/ingest-worker/internal/config"
	"github.com/cinema/ingest-worker/internal/storage"
)

// ProbeResult is what ffprobe tells us about the master. Anything structured
// goes back to the workflow (so downstream activities can branch on it) and
// also lands in submissions.probe_result as JSONB for operators.
type ProbeResult struct {
	Format      string  `json:"format"`
	ContentType string  `json:"contentType"`
	DurationSec float64 `json:"durationSec"`
	Bitrate     int64   `json:"bitrate"`
	Width       int     `json:"width"`
	Height      int     `json:"height"`
	VideoCodec  string  `json:"videoCodec"`
	AudioCodec  string  `json:"audioCodec,omitempty"`
	HasAudio    bool    `json:"hasAudio"`
	HasVideo    bool    `json:"hasVideo"`
}

type ProbeActivities struct {
	Pool     *pgxpool.Pool
	Storage  *storage.Client
	FFprobe  config.FFmpeg
	MinIO    config.MinIO
	Log      *zap.Logger
	// TempDir is where we stage files for ffprobe/ffmpeg. Defaults to os.TempDir().
	TempDir string
}

// ErrInvalidMedia is returned when ffprobe cannot decode the file or the
// media fails our acceptance rules. The workflow catches this and transitions
// to invalid_media (terminal, no retry).
var ErrInvalidMedia = errors.New("invalid media")

// Probe downloads the master from MinIO to a local scratch file, runs
// ffprobe, validates the result, and stores the parsed JSON on the
// submission row.
func (p *ProbeActivities) Probe(ctx context.Context, submissionID, bucket, key string) (ProbeResult, error) {
	id, err := uuid.Parse(submissionID)
	if err != nil {
		return ProbeResult{}, fmt.Errorf("bad submissionID: %w", err)
	}

	localPath, cleanup, err := p.download(ctx, bucket, key)
	if err != nil {
		return ProbeResult{}, fmt.Errorf("fetch master from minio: %w", err)
	}
	defer cleanup()

	result, raw, err := runFFprobe(ctx, p.FFprobe.FFprobeBin, localPath)
	if err != nil {
		return ProbeResult{}, fmt.Errorf("%w: %v", ErrInvalidMedia, err)
	}
	if err := validateProbe(result); err != nil {
		return ProbeResult{}, fmt.Errorf("%w: %v", ErrInvalidMedia, err)
	}

	if err := saveProbe(ctx, p.Pool, id, raw); err != nil {
		return ProbeResult{}, err
	}

	p.Log.Info("probe complete",
		zap.String("submission_id", submissionID),
		zap.Int("width", result.Width),
		zap.Int("height", result.Height),
		zap.Float64("duration_sec", result.DurationSec),
		zap.String("video_codec", result.VideoCodec),
	)
	return result, nil
}

func (p *ProbeActivities) download(ctx context.Context, bucket, key string) (string, func(), error) {
	mc, err := minio.New(p.MinIO.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(p.MinIO.AccessKey, p.MinIO.SecretKey, ""),
		Secure: p.MinIO.Secure,
	})
	if err != nil {
		return "", nil, err
	}

	dir := p.TempDir
	if dir == "" {
		dir = os.TempDir()
	}
	localPath := filepath.Join(dir, fmt.Sprintf("probe-%d-%s", time.Now().UnixNano(), filepath.Base(key)))

	if err := mc.FGetObject(ctx, bucket, key, localPath, minio.GetObjectOptions{}); err != nil {
		return "", nil, err
	}
	cleanup := func() { _ = os.Remove(localPath) }
	return localPath, cleanup, nil
}

// ffprobeOutput mirrors the subset of ffprobe JSON we care about. ffprobe is
// verbose; this keeps the decoder narrow.
type ffprobeOutput struct {
	Format struct {
		FormatName string `json:"format_name"`
		Duration   string `json:"duration"`
		BitRate    string `json:"bit_rate"`
	} `json:"format"`
	Streams []struct {
		CodecType string `json:"codec_type"`
		CodecName string `json:"codec_name"`
		Width     int    `json:"width"`
		Height    int    `json:"height"`
	} `json:"streams"`
}

func runFFprobe(ctx context.Context, bin, path string) (ProbeResult, []byte, error) {
	cmd := exec.CommandContext(ctx, bin,
		"-v", "error",
		"-print_format", "json",
		"-show_format",
		"-show_streams",
		path,
	)
	out, err := cmd.Output()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return ProbeResult{}, nil, fmt.Errorf("ffprobe exit: %s", string(ee.Stderr))
		}
		return ProbeResult{}, nil, err
	}

	var o ffprobeOutput
	if err := json.Unmarshal(out, &o); err != nil {
		return ProbeResult{}, nil, fmt.Errorf("parse ffprobe json: %w", err)
	}

	r := ProbeResult{Format: o.Format.FormatName}
	if o.Format.Duration != "" {
		if d, err := strconv.ParseFloat(o.Format.Duration, 64); err == nil {
			r.DurationSec = d
		}
	}
	if o.Format.BitRate != "" {
		if b, err := strconv.ParseInt(o.Format.BitRate, 10, 64); err == nil {
			r.Bitrate = b
		}
	}
	for _, s := range o.Streams {
		switch s.CodecType {
		case "video":
			if r.HasVideo {
				continue
			}
			r.HasVideo = true
			r.VideoCodec = s.CodecName
			r.Width = s.Width
			r.Height = s.Height
		case "audio":
			if r.HasAudio {
				continue
			}
			r.HasAudio = true
			r.AudioCodec = s.CodecName
		}
	}
	return r, out, nil
}

func validateProbe(r ProbeResult) error {
	if !r.HasVideo {
		return errors.New("no video stream")
	}
	if r.Width < 16 || r.Height < 16 {
		return fmt.Errorf("implausible resolution %dx%d", r.Width, r.Height)
	}
	if r.DurationSec < 0.1 {
		return fmt.Errorf("duration too short: %.3fs", r.DurationSec)
	}
	return nil
}

func saveProbe(ctx context.Context, pool *pgxpool.Pool, submissionID uuid.UUID, raw []byte) error {
	_, err := pool.Exec(ctx, `UPDATE submissions SET probe_result = $2 WHERE id = $1`, submissionID, raw)
	if err != nil {
		return fmt.Errorf("save probe: %w", err)
	}
	return nil
}

// compile-time sanity: io.Reader is satisfied (kept here so unused-import goes away if future refactors drop it).
var _ io.Reader = (*os.File)(nil)
