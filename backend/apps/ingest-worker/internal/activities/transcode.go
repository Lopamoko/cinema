package activities

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"github.com/cinema/ingest-worker/internal/config"
	"github.com/cinema/ingest-worker/internal/delivery"
	"github.com/cinema/ingest-worker/internal/ladder"
	"github.com/cinema/ingest-worker/internal/storage"
)

// RenditionInput is passed from the workflow to the transcode activity. A
// plain struct (rather than ladder.Rendition) keeps the Temporal wire
// payload stable even if the ladder package adds internal fields later.
type RenditionInput struct {
	Label        string
	Height       int
	VideoBitrate int
	AudioBitrate int
	MaxRate      int
	BufSize      int
}

// RenditionResult describes a completed per-quality HLS variant. The
// workflow collects these into the master playlist.
type RenditionResult struct {
	Label            string
	PlaylistURL      string
	PlaylistKey      string // logical key (bucket-relative)
	Bytes            int64
	AverageBandwidth int // bps — used in master playlist BANDWIDTH attribute
}

type TranscodeActivities struct {
	Pool      *pgxpool.Pool
	Storage   *storage.Client
	Publisher delivery.Publisher
	FFmpeg    config.FFmpeg
	Transcode config.Transcode
	MinIO     config.MinIO
	Log       *zap.Logger
	TempDir   string
}

// TranscodeRendition produces a single HLS variant (one .m3u8 + N .ts
// segments) and publishes every output file via the delivery publisher.
//
// The activity is idempotent: re-running it overwrites the same object
// keys; MinIO PutObject is idempotent, and we record artifact rows via
// ON CONFLICT DO UPDATE.
func (t *TranscodeActivities) TranscodeRendition(
	ctx context.Context,
	submissionID, srcBucket, srcKey string,
	r RenditionInput,
) (RenditionResult, error) {
	id, err := uuid.Parse(submissionID)
	if err != nil {
		return RenditionResult{}, fmt.Errorf("bad submissionID: %w", err)
	}

	scratch, cleanup, err := t.prepareScratch(submissionID, r.Label)
	if err != nil {
		return RenditionResult{}, err
	}
	defer cleanup()

	localSrc := filepath.Join(scratch, "master")
	if err := t.Storage.FGet(ctx, srcBucket, srcKey, localSrc); err != nil {
		return RenditionResult{}, fmt.Errorf("fetch master: %w", err)
	}

	playlistPath := filepath.Join(scratch, "playlist.m3u8")
	segmentPattern := filepath.Join(scratch, "segment_%05d.ts")

	if err := t.runFFmpeg(ctx, localSrc, playlistPath, segmentPattern, r); err != nil {
		return RenditionResult{}, fmt.Errorf("ffmpeg: %w", err)
	}

	result, err := t.publishVariant(ctx, submissionID, r.Label, scratch)
	if err != nil {
		return RenditionResult{}, err
	}
	result.AverageBandwidth = r.VideoBitrate + r.AudioBitrate

	if err := upsertArtifact(ctx, t.Pool, id, artifactRow{
		Type:           "rendition_" + r.Label,
		StorageBackend: t.Publisher.Backend(),
		StorageKey:     result.PlaylistKey,
		Bytes:          result.Bytes,
		ContentType:    "application/vnd.apple.mpegurl",
		Metadata: map[string]any{
			"height":         r.Height,
			"video_bitrate":  r.VideoBitrate,
			"audio_bitrate":  r.AudioBitrate,
			"playlist_url":   result.PlaylistURL,
		},
	}); err != nil {
		return RenditionResult{}, err
	}

	t.Log.Info("rendition published",
		zap.String("submission_id", submissionID),
		zap.String("label", r.Label),
		zap.Int64("bytes", result.Bytes),
	)
	return result, nil
}

// prepareScratch creates a per-rendition working directory. The Temporal
// StartToCloseTimeout on this activity is tight enough that leaks from
// panics are unlikely, but we still clean up via defer.
func (t *TranscodeActivities) prepareScratch(submissionID, label string) (string, func(), error) {
	base := t.TempDir
	if base == "" {
		base = os.TempDir()
	}
	dir := filepath.Join(base, fmt.Sprintf("rendition-%s-%s-%d", submissionID, label, time.Now().UnixNano()))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", nil, fmt.Errorf("mkdir scratch: %w", err)
	}
	cleanup := func() { _ = os.RemoveAll(dir) }
	return dir, cleanup, nil
}

func (t *TranscodeActivities) runFFmpeg(
	ctx context.Context,
	src, playlistPath, segmentPattern string,
	r RenditionInput,
) error {
	seg := strconv.Itoa(t.Transcode.SegmentDurationSecs)
	kf := strconv.Itoa(t.Transcode.KeyframeIntervalSecs)

	// scale=-2:H preserves aspect ratio and forces width to an even number,
	// which h.264 requires.
	vf := fmt.Sprintf("scale=-2:%d", r.Height)

	args := []string{
		"-y",
		"-hide_banner",
		"-loglevel", "error",
		"-i", src,
		"-vf", vf,
		"-c:v", "libx264",
		"-preset", t.Transcode.Preset,
		"-profile:v", t.Transcode.Profile,
		"-b:v", strconv.Itoa(r.VideoBitrate),
		"-maxrate", strconv.Itoa(r.MaxRate),
		"-bufsize", strconv.Itoa(r.BufSize),
		"-g", kf,
		"-keyint_min", kf,
		"-sc_threshold", "0",
		"-pix_fmt", "yuv420p",
		"-c:a", "aac",
		"-b:a", strconv.Itoa(r.AudioBitrate),
		"-ac", "2",
		"-f", "hls",
		"-hls_time", seg,
		"-hls_playlist_type", "vod",
		"-hls_segment_filename", segmentPattern,
		playlistPath,
	}

	cmd := exec.CommandContext(ctx, t.FFmpeg.FFmpegBin, args...)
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

// publishVariant walks the scratch dir, uploads playlist + segments, and
// returns the playlist's PublishedFile decorated with a total-bytes count.
// Segment uploads happen first so the playlist only becomes visible once
// every segment it references is fetchable (strict HLS semantics on CDNs).
func (t *TranscodeActivities) publishVariant(ctx context.Context, submissionID, label, scratch string) (RenditionResult, error) {
	entries, err := os.ReadDir(scratch)
	if err != nil {
		return RenditionResult{}, fmt.Errorf("read scratch: %w", err)
	}

	var segments []os.DirEntry
	var playlistEntry os.DirEntry
	for _, e := range entries {
		name := e.Name()
		switch {
		case name == "playlist.m3u8":
			playlistEntry = e
		case strings.HasPrefix(name, "segment_") && strings.HasSuffix(name, ".ts"):
			segments = append(segments, e)
		}
	}
	if playlistEntry == nil {
		return RenditionResult{}, fmt.Errorf("ffmpeg produced no playlist")
	}

	sort.Slice(segments, func(i, j int) bool { return segments[i].Name() < segments[j].Name() })

	var totalBytes int64
	for _, s := range segments {
		pf, err := t.Publisher.PublishFile(ctx, submissionID,
			fmt.Sprintf("%s/%s", label, s.Name()),
			filepath.Join(scratch, s.Name()),
			delivery.KindRenditionSegment,
		)
		if err != nil {
			return RenditionResult{}, fmt.Errorf("publish segment %s: %w", s.Name(), err)
		}
		totalBytes += pf.Bytes
	}

	playlistPf, err := t.Publisher.PublishFile(ctx, submissionID,
		fmt.Sprintf("%s/%s", label, playlistEntry.Name()),
		filepath.Join(scratch, playlistEntry.Name()),
		delivery.KindRenditionPlaylist,
	)
	if err != nil {
		return RenditionResult{}, fmt.Errorf("publish playlist: %w", err)
	}
	totalBytes += playlistPf.Bytes

	return RenditionResult{
		Label:       label,
		PlaylistURL: playlistPf.PublicURL,
		PlaylistKey: playlistPf.Bucket + "/" + playlistPf.Key,
		Bytes:       totalBytes,
	}, nil
}

// Ladder returns renditions as RenditionInput for the workflow to pass into
// this activity. The workflow calls it via workflow.SideEffect-safe logic
// (it is pure), but keeping it on the activity struct avoids a circular
// package dep between ladder and workflow.
func Ladder(sourceHeight int) []RenditionInput {
	raw := ladder.Compute(sourceHeight)
	out := make([]RenditionInput, 0, len(raw))
	for _, r := range raw {
		out = append(out, RenditionInput{
			Label:        r.Label,
			Height:       r.Height,
			VideoBitrate: r.VideoBitrate,
			AudioBitrate: r.AudioBitrate,
			MaxRate:      r.MaxRate,
			BufSize:      r.BufSize,
		})
	}
	return out
}
