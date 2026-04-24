package config

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Service   Service
	Log       Log
	DB        DB
	Temporal  Temporal
	Arweave   Arweave
	MinIO     MinIO
	Preview   Preview
	Transcode Transcode
	Thumbnail Thumbnail
	Delivery  Delivery
	FFmpeg    FFmpeg
	Reconcile Reconcile
}

type Service struct {
	Name    string `envconfig:"SERVICE_NAME" default:"ingest-worker"`
	Version string `envconfig:"SERVICE_VERSION" default:"dev"`
	Env     string `envconfig:"SERVICE_ENV" default:"dev"`
}

type Log struct {
	Level  string `envconfig:"INGEST_WORKER_LOG_LEVEL" default:"info"`
	Format string `envconfig:"INGEST_WORKER_LOG_FORMAT" default:"json"`
}

type DB struct {
	DSN             string        `envconfig:"INGEST_WORKER_PG_DSN" default:"postgres://cinema:cinema_dev@localhost:58432/cinema?sslmode=disable"`
	MaxConns        int32         `envconfig:"INGEST_WORKER_PG_MAX_CONNS" default:"10"`
	MinConns        int32         `envconfig:"INGEST_WORKER_PG_MIN_CONNS" default:"2"`
	MaxConnLifetime time.Duration `envconfig:"INGEST_WORKER_PG_MAX_CONN_LIFETIME" default:"30m"`
	ConnectTimeout  time.Duration `envconfig:"INGEST_WORKER_PG_CONNECT_TIMEOUT" default:"5s"`
}

type Temporal struct {
	HostPort       string        `envconfig:"TEMPORAL_HOSTPORT" default:"localhost:58233"`
	Namespace      string        `envconfig:"TEMPORAL_NAMESPACE" default:"default"`
	Timeout        time.Duration `envconfig:"TEMPORAL_DIAL_TIMEOUT" default:"10s"`
	MaxConcurrent  int           `envconfig:"INGEST_WORKER_MAX_CONCURRENT" default:"4"`
}

type Arweave struct {
	GatewayURL  string        `envconfig:"ARWEAVE_GATEWAY_URL" default:"https://arweave.net"`
	HTTPTimeout time.Duration `envconfig:"ARWEAVE_HTTP_TIMEOUT" default:"30m"`
}

type MinIO struct {
	Endpoint  string `envconfig:"MINIO_ENDPOINT" default:"localhost:58900"`
	AccessKey string `envconfig:"MINIO_ROOT_USER" default:"cinema"`
	SecretKey string `envconfig:"MINIO_ROOT_PASSWORD" default:"cinema_dev_secret"`
	Secure    bool   `envconfig:"MINIO_SECURE" default:"false"`
	// Bucket for user-uploaded masters we pull from Arweave for transcoding.
	StagingBucket string `envconfig:"MINIO_STAGING_BUCKET" default:"cinema-staging"`
	// Bucket for moderator previews.
	PreviewBucket string `envconfig:"MINIO_PREVIEW_BUCKET" default:"cinema-staging"`
	// Bucket for published HLS renditions (ladder segments + playlists).
	RenditionsBucket string `envconfig:"MINIO_RENDITIONS_BUCKET" default:"cinema-renditions"`
	// Bucket for thumbnails and sprite sheets (public-read).
	ThumbnailsBucket string `envconfig:"MINIO_THUMBNAILS_BUCKET" default:"cinema-thumbnails"`
}

// Preview controls the watermarked preview produced for moderators.
// Small, quick, just enough to make an approve/reject call.
type Preview struct {
	// Height in pixels. Width follows source aspect ratio.
	Height int `envconfig:"PREVIEW_HEIGHT" default:"360"`
	// Max preview duration. Longer masters get sampled across their span.
	MaxDurationSeconds int `envconfig:"PREVIEW_MAX_DURATION_SECONDS" default:"60"`
	// Target H.264 CRF. Lower is better quality, larger file.
	CRF int `envconfig:"PREVIEW_CRF" default:"28"`
	// Watermark text placed in the lower-right corner.
	WatermarkText string `envconfig:"PREVIEW_WATERMARK_TEXT" default:"CINEMA MODERATION PREVIEW"`
}

// Transcode governs the per-rendition HLS ladder output.
type Transcode struct {
	// Segment target duration in seconds. 6s is the HLS/Apple recommendation.
	SegmentDurationSecs int `envconfig:"TRANSCODE_SEGMENT_DURATION_SECS" default:"6"`
	// H.264 preset: slower = better compression; faster = quicker encode.
	// "medium" balances quality and wall-clock.
	Preset string `envconfig:"TRANSCODE_PRESET" default:"medium"`
	// H.264 profile. "high" is the modern default for OTT.
	Profile string `envconfig:"TRANSCODE_PROFILE" default:"high"`
	// Key-frame interval in seconds. Should match segment duration so every
	// segment starts on a keyframe (required by HLS).
	KeyframeIntervalSecs int `envconfig:"TRANSCODE_KEYFRAME_INTERVAL_SECS" default:"6"`
}

// Thumbnail config controls poster + sprite outputs.
type Thumbnail struct {
	// Height for poster thumbnails (width scales by source aspect ratio).
	PosterHeight int `envconfig:"THUMBNAIL_POSTER_HEIGHT" default:"360"`
	// Number of poster thumbnails to produce at even intervals.
	PosterCount int `envconfig:"THUMBNAIL_POSTER_COUNT" default:"4"`
	// Sprite sheet grid: columns × rows. 10x10 = 100 scrubber frames.
	SpriteCols int `envconfig:"THUMBNAIL_SPRITE_COLS" default:"10"`
	SpriteRows int `envconfig:"THUMBNAIL_SPRITE_ROWS" default:"10"`
	// Per-tile height on the sprite sheet (width scales by source AR).
	SpriteTileHeight int `envconfig:"THUMBNAIL_SPRITE_TILE_HEIGHT" default:"90"`
}

// Delivery picks the publish target for playback.
//
//   - "minio" — we transcode locally (Phase 2b ladder) and serve via our
//     own content-gateway. Fully self-hosted, predictable costs.
//   - "tva"   — we skip the local ladder and upload the master to Theta
//     Video API. Theta transcodes + serves via its edge CDN. See ADR-0009.
//
// Switching is a config-only change; the workflow branches on this value
// to route submissions through the right set of activities.
type Delivery struct {
	Backend string `envconfig:"DELIVERY_BACKEND" default:"minio"`

	// MinIOPublicBaseURL is the externally-visible origin for the
	// renditions bucket when Backend=minio. Rewritten into playlists.
	MinIOPublicBaseURL string `envconfig:"DELIVERY_MINIO_PUBLIC_URL" default:"http://localhost:58900"`

	// TVA credentials — required when Backend=tva. Values belong in
	// .env.local, never in .env committed to the repo.
	TVA TVA
}

// TVA holds the Theta Video API configuration. Credentials come from
// backend/.env.local and are passed on every request as headers
// x-tva-sa-id / x-tva-sa-secret.
type TVA struct {
	// APIEndpoint is the upload / transcode control plane.
	APIEndpoint string `envconfig:"TVA_API_ENDPOINT" default:"https://api.thetavideoapi.com"`
	// PlaybackBase is the media delivery origin — player URLs are
	// derived as {PlaybackBase}/{video_id}/master.m3u8.
	PlaybackBase string `envconfig:"TVA_PLAYBACK_BASE" default:"https://media.thetavideoapi.com"`

	SAID     string `envconfig:"TVA_SA_ID"`
	SASecret string `envconfig:"TVA_SA_SECRET"`

	// PollInterval / PollTimeout govern how we wait for TVA transcoding
	// to finish before marking the submission published. Reasonable for
	// short-to-medium-length films; very long uploads may need lifting.
	PollInterval time.Duration `envconfig:"TVA_POLL_INTERVAL" default:"15s"`
	PollTimeout  time.Duration `envconfig:"TVA_POLL_TIMEOUT" default:"2h"`

	// HTTPTimeout applies to each individual API call.
	HTTPTimeout time.Duration `envconfig:"TVA_HTTP_TIMEOUT" default:"60s"`
}

type FFmpeg struct {
	// Absolute paths or binaries resolvable via $PATH.
	FFmpegBin  string `envconfig:"FFMPEG_BIN" default:"ffmpeg"`
	FFprobeBin string `envconfig:"FFPROBE_BIN" default:"ffprobe"`
}

// Reconcile controls the periodic reconciler that finds orphaned / stalled
// submissions and nudges them forward.
type Reconcile struct {
	// Enabled controls whether the worker creates/maintains the Temporal
	// Schedule that fires the reconcile workflow. Disabling is useful in
	// tests or when a dedicated ops machine owns the schedule instead.
	Enabled bool `envconfig:"RECONCILE_ENABLED" default:"true"`
	// ScheduleInterval is the cadence between reconcile runs. 10 minutes
	// picks up genuine orphans quickly without hammering the DB.
	ScheduleInterval time.Duration `envconfig:"RECONCILE_SCHEDULE_INTERVAL" default:"10m"`
	// OrphanAge — a submission is considered orphaned if it sits in
	// pending_download at least this long without a live workflow. Short
	// enough that users do not notice, long enough to avoid a race with a
	// fresh submission still in flight through ingest-api.
	OrphanAge time.Duration `envconfig:"RECONCILE_ORPHAN_AGE" default:"5m"`
	// StallAge — a submission is considered stalled if it sits in an
	// in-flight state (downloading, probing, publishing) this long. Picks
	// up zombie workflows; legitimate 4K encodes should finish well inside.
	StallAge time.Duration `envconfig:"RECONCILE_STALL_AGE" default:"2h"`
	// BatchSize caps how many submissions each run considers — keeps a
	// single sweep bounded even when a backlog accumulates.
	BatchSize int `envconfig:"RECONCILE_BATCH_SIZE" default:"100"`
}

func Load() (Config, error) {
	var cfg Config
	if err := envconfig.Process("", &cfg); err != nil {
		return Config{}, fmt.Errorf("load config: %w", err)
	}
	return cfg, nil
}
