package config

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Service Service
	HTTP    HTTP
	Log     Log
	DB      DB
	MinIO   MinIO
	Session Session
	TVA     TVA
}

type Service struct {
	Name    string `envconfig:"SERVICE_NAME" default:"content-gateway"`
	Version string `envconfig:"SERVICE_VERSION" default:"dev"`
	Env     string `envconfig:"SERVICE_ENV" default:"dev"`
}

type HTTP struct {
	Port            int           `envconfig:"CONTENT_GATEWAY_PORT" default:"8200"`
	ReadTimeout     time.Duration `envconfig:"CONTENT_GATEWAY_READ_TIMEOUT" default:"15s"`
	WriteTimeout    time.Duration `envconfig:"CONTENT_GATEWAY_WRITE_TIMEOUT" default:"60s"`
	IdleTimeout     time.Duration `envconfig:"CONTENT_GATEWAY_IDLE_TIMEOUT" default:"120s"`
	ShutdownTimeout time.Duration `envconfig:"CONTENT_GATEWAY_SHUTDOWN_TIMEOUT" default:"20s"`
	// BaseURL is the externally-visible origin content-gateway is reachable at.
	// Playlist rewrites embed this so players can loop back to us for segments.
	BaseURL string `envconfig:"CONTENT_GATEWAY_BASE_URL" default:"http://localhost:8200"`
}

type Log struct {
	Level  string `envconfig:"CONTENT_GATEWAY_LOG_LEVEL" default:"info"`
	Format string `envconfig:"CONTENT_GATEWAY_LOG_FORMAT" default:"json"`
}

type DB struct {
	DSN             string        `envconfig:"CONTENT_GATEWAY_PG_DSN" default:"postgres://cinema:cinema_dev@localhost:58432/cinema?sslmode=disable"`
	MaxConns        int32         `envconfig:"CONTENT_GATEWAY_PG_MAX_CONNS" default:"15"`
	MinConns        int32         `envconfig:"CONTENT_GATEWAY_PG_MIN_CONNS" default:"2"`
	MaxConnLifetime time.Duration `envconfig:"CONTENT_GATEWAY_PG_MAX_CONN_LIFETIME" default:"30m"`
	ConnectTimeout  time.Duration `envconfig:"CONTENT_GATEWAY_PG_CONNECT_TIMEOUT" default:"5s"`
}

type MinIO struct {
	Endpoint         string `envconfig:"MINIO_ENDPOINT" default:"localhost:58900"`
	AccessKey        string `envconfig:"MINIO_ROOT_USER" default:"cinema"`
	SecretKey        string `envconfig:"MINIO_ROOT_PASSWORD" default:"cinema_dev_secret"`
	Secure           bool   `envconfig:"MINIO_SECURE" default:"false"`
	RenditionsBucket string `envconfig:"MINIO_RENDITIONS_BUCKET" default:"cinema-renditions"`
	ThumbnailsBucket string `envconfig:"MINIO_THUMBNAILS_BUCKET" default:"cinema-thumbnails"`
}

// Session governs the playback session tokens that gate playlist + segment
// access. A short TTL keeps signed URLs from leaking into long-term link
// dumps; a long enough window prevents the player from having to renew
// mid-movie for reasonable feature length.
type Session struct {
	// SigningKey is the HMAC secret used to authenticate tokens. MUST be
	// rotated on compromise; changing invalidates every live session.
	// At least 32 random bytes in prod (dev default is a readable string
	// for human inspection of token internals).
	SigningKey string `envconfig:"CONTENT_GATEWAY_SIGNING_KEY" default:"cinema-dev-signing-key-change-me-in-prod"`
	// TTL how long a session is valid after issuing. Most films fit in 3h;
	// pushing to 6h gives headroom for pause/resume viewing.
	TTL time.Duration `envconfig:"CONTENT_GATEWAY_SESSION_TTL" default:"6h"`
}

// TVA is the delivery origin we hand players for submissions that were
// published via Theta Video API (storage_backend=tva on master_playlist).
// content-gateway does NOT proxy TVA bytes — Theta's CDN handles delivery
// directly — so all we need is the URL template.
type TVA struct {
	PlaybackBase string `envconfig:"TVA_PLAYBACK_BASE" default:"https://media.thetavideoapi.com"`
}

func Load() (Config, error) {
	var cfg Config
	if err := envconfig.Process("", &cfg); err != nil {
		return Config{}, fmt.Errorf("load config: %w", err)
	}
	return cfg, nil
}
