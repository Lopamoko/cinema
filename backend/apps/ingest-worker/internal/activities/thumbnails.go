package activities

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"github.com/cinema/ingest-worker/internal/config"
	"github.com/cinema/ingest-worker/internal/delivery"
	"github.com/cinema/ingest-worker/internal/storage"
)

type ThumbnailActivities struct {
	Pool      *pgxpool.Pool
	Storage   *storage.Client
	Publisher delivery.Publisher
	FFmpeg    config.FFmpeg
	Cfg       config.Thumbnail
	MinIO     config.MinIO
	Log       *zap.Logger
	TempDir   string
}

type ThumbnailsResult struct {
	PosterURLs []string
	SpriteURL  string
}

// GenerateThumbnails produces:
//   - N "poster" JPEGs at evenly spaced timestamps for UI tiles
//   - One sprite sheet (grid of small frames) used by the scrubber preview
//     in the player
//
// Both rely on ffmpeg; the activity skips gracefully if the source duration
// is so short the spacing degenerates (under 2s → single poster only).
func (ta *ThumbnailActivities) GenerateThumbnails(
	ctx context.Context, submissionID, srcBucket, srcKey string, probe ProbeResult,
) (ThumbnailsResult, error) {
	id, err := uuid.Parse(submissionID)
	if err != nil {
		return ThumbnailsResult{}, fmt.Errorf("bad submissionID: %w", err)
	}

	if probe.DurationSec <= 0 {
		return ThumbnailsResult{}, fmt.Errorf("probe has no duration")
	}

	scratch, cleanup, err := ta.scratchDir(submissionID)
	if err != nil {
		return ThumbnailsResult{}, err
	}
	defer cleanup()

	localSrc := filepath.Join(scratch, "master")
	if err := ta.Storage.FGet(ctx, srcBucket, srcKey, localSrc); err != nil {
		return ThumbnailsResult{}, fmt.Errorf("fetch master: %w", err)
	}

	result := ThumbnailsResult{}

	posters, err := ta.generatePosters(ctx, localSrc, scratch, probe)
	if err != nil {
		return ThumbnailsResult{}, fmt.Errorf("poster: %w", err)
	}
	for i, posterPath := range posters {
		pf, err := ta.Publisher.PublishFile(ctx, submissionID,
			fmt.Sprintf("posters/poster_%d.jpg", i),
			posterPath,
			delivery.KindPoster,
		)
		if err != nil {
			return ThumbnailsResult{}, fmt.Errorf("publish poster %d: %w", i, err)
		}
		result.PosterURLs = append(result.PosterURLs, pf.PublicURL)
	}

	spritePath, err := ta.generateSprite(ctx, localSrc, scratch, probe)
	if err != nil {
		return ThumbnailsResult{}, fmt.Errorf("sprite: %w", err)
	}
	if spritePath != "" {
		pf, err := ta.Publisher.PublishFile(ctx, submissionID, "sprite.jpg",
			spritePath, delivery.KindSprite)
		if err != nil {
			return ThumbnailsResult{}, fmt.Errorf("publish sprite: %w", err)
		}
		result.SpriteURL = pf.PublicURL
	}

	if err := upsertArtifact(ctx, ta.Pool, id, artifactRow{
		Type:           "thumbnails",
		StorageBackend: ta.Publisher.Backend(),
		StorageKey:     fmt.Sprintf("%s/%s/thumbnails", ta.Storage.ThumbnailsBucket(), submissionID),
		ContentType:    "image/jpeg",
		Metadata: map[string]any{
			"poster_count":  len(result.PosterURLs),
			"poster_urls":   result.PosterURLs,
			"sprite_url":    result.SpriteURL,
			"sprite_cols":   ta.Cfg.SpriteCols,
			"sprite_rows":   ta.Cfg.SpriteRows,
		},
	}); err != nil {
		return ThumbnailsResult{}, err
	}

	ta.Log.Info("thumbnails published",
		zap.String("submission_id", submissionID),
		zap.Int("posters", len(result.PosterURLs)),
		zap.Bool("sprite", result.SpriteURL != ""),
	)
	return result, nil
}

func (ta *ThumbnailActivities) scratchDir(submissionID string) (string, func(), error) {
	base := ta.TempDir
	if base == "" {
		base = os.TempDir()
	}
	dir := filepath.Join(base, fmt.Sprintf("thumbs-%s-%d", submissionID, time.Now().UnixNano()))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", nil, fmt.Errorf("mkdir scratch: %w", err)
	}
	return dir, func() { _ = os.RemoveAll(dir) }, nil
}

// generatePosters emits `PosterCount` JPEGs at evenly spaced timestamps.
// We avoid the first and last 2% of the video to sidestep title cards and
// credits which tend to be plain text on solid backgrounds (bad posters).
func (ta *ThumbnailActivities) generatePosters(ctx context.Context, src, dst string, probe ProbeResult) ([]string, error) {
	count := ta.Cfg.PosterCount
	if count <= 0 {
		count = 4
	}

	inner := probe.DurationSec * 0.96
	start := probe.DurationSec * 0.02

	out := make([]string, 0, count)
	for i := 0; i < count; i++ {
		t := start + inner*float64(i)/float64(max(1, count-1))
		path := filepath.Join(dst, fmt.Sprintf("poster_%d.jpg", i))

		vf := fmt.Sprintf("scale=-2:%d", ta.Cfg.PosterHeight)
		args := []string{
			"-y",
			"-hide_banner",
			"-loglevel", "error",
			"-ss", strconv.FormatFloat(t, 'f', 3, 64),
			"-i", src,
			"-frames:v", "1",
			"-vf", vf,
			"-q:v", "3",
			path,
		}
		cmd := exec.CommandContext(ctx, ta.FFmpeg.FFmpegBin, args...)
		if combined, err := cmd.CombinedOutput(); err != nil {
			var ee *exec.ExitError
			if errors.As(err, &ee) {
				return nil, fmt.Errorf("ffmpeg poster exit: %s", string(combined))
			}
			return nil, err
		}
		out = append(out, path)
	}
	return out, nil
}

// generateSprite tiles cols×rows frames into a single JPEG. Used by web
// players for scrub-bar previews (VTT index is a future addition).
func (ta *ThumbnailActivities) generateSprite(ctx context.Context, src, dst string, probe ProbeResult) (string, error) {
	cols := ta.Cfg.SpriteCols
	rows := ta.Cfg.SpriteRows
	tiles := cols * rows
	if cols <= 0 || rows <= 0 || tiles <= 0 {
		return "", nil
	}

	// fps such that the whole video fits in `tiles` frames.
	// Guard against very short sources: fps capped at 1 (one frame per second
	// minimum so short clips still produce a sensible grid).
	fps := float64(tiles) / probe.DurationSec
	if fps > 1 {
		fps = 1
	}
	if fps <= 0 {
		return "", nil
	}

	path := filepath.Join(dst, "sprite.jpg")
	vf := fmt.Sprintf("fps=%s,scale=-2:%d,tile=%dx%d",
		strconv.FormatFloat(fps, 'f', 4, 64),
		ta.Cfg.SpriteTileHeight,
		cols, rows,
	)
	args := []string{
		"-y",
		"-hide_banner",
		"-loglevel", "error",
		"-i", src,
		"-vf", vf,
		"-frames:v", "1",
		"-q:v", "4",
		path,
	}
	cmd := exec.CommandContext(ctx, ta.FFmpeg.FFmpegBin, args...)
	if combined, err := cmd.CombinedOutput(); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return "", fmt.Errorf("ffmpeg sprite exit: %s", string(combined))
		}
		return "", err
	}
	return path, nil
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
