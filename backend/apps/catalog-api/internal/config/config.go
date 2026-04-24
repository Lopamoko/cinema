package config

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Service  Service
	HTTP     HTTP
	Log      Log
	DB       DB
	Meili    Meili
	AniList  AniList
	Temporal Temporal
	Sync     Sync
}

type Service struct {
	Name    string `envconfig:"SERVICE_NAME" default:"catalog-api"`
	Version string `envconfig:"SERVICE_VERSION" default:"dev"`
	Env     string `envconfig:"SERVICE_ENV" default:"dev"`
}

type HTTP struct {
	Port            int           `envconfig:"CATALOG_API_PORT" default:"8300"`
	ReadTimeout     time.Duration `envconfig:"CATALOG_API_READ_TIMEOUT" default:"15s"`
	WriteTimeout    time.Duration `envconfig:"CATALOG_API_WRITE_TIMEOUT" default:"30s"`
	IdleTimeout     time.Duration `envconfig:"CATALOG_API_IDLE_TIMEOUT" default:"60s"`
	ShutdownTimeout time.Duration `envconfig:"CATALOG_API_SHUTDOWN_TIMEOUT" default:"20s"`
}

type Log struct {
	Level  string `envconfig:"CATALOG_API_LOG_LEVEL" default:"info"`
	Format string `envconfig:"CATALOG_API_LOG_FORMAT" default:"json"`
}

type DB struct {
	DSN             string        `envconfig:"CATALOG_API_PG_DSN" default:"postgres://cinema:cinema_dev@localhost:58432/cinema?sslmode=disable"`
	MaxConns        int32         `envconfig:"CATALOG_API_PG_MAX_CONNS" default:"15"`
	MinConns        int32         `envconfig:"CATALOG_API_PG_MIN_CONNS" default:"2"`
	MaxConnLifetime time.Duration `envconfig:"CATALOG_API_PG_MAX_CONN_LIFETIME" default:"30m"`
	ConnectTimeout  time.Duration `envconfig:"CATALOG_API_PG_CONNECT_TIMEOUT" default:"5s"`
}

// Meili configures the Meilisearch client we use for catalog search.
type Meili struct {
	Host      string        `envconfig:"MEILI_HOST" default:"http://localhost:58700"`
	APIKey    string        `envconfig:"MEILI_MASTER_KEY" default:"cinema_dev_master_key"`
	IndexName string        `envconfig:"MEILI_CATALOG_INDEX" default:"catalog_titles"`
	Timeout   time.Duration `envconfig:"MEILI_TIMEOUT" default:"5s"`
}

// AniList configures the GraphQL client for anime metadata.
type AniList struct {
	Endpoint    string        `envconfig:"ANILIST_ENDPOINT" default:"https://graphql.anilist.co"`
	HTTPTimeout time.Duration `envconfig:"ANILIST_HTTP_TIMEOUT" default:"30s"`
	// PerPage is AniList's page size for the Page() query. 50 is their cap.
	PerPage int `envconfig:"ANILIST_PER_PAGE" default:"50"`
	// MaxPages caps the number of pages fetched per sync run — keeps the
	// sync bounded even if we ever crank perPage higher or AniList grows.
	MaxPages int `envconfig:"ANILIST_MAX_PAGES" default:"20"`
}

type Temporal struct {
	HostPort      string        `envconfig:"TEMPORAL_HOSTPORT" default:"localhost:58233"`
	Namespace     string        `envconfig:"TEMPORAL_NAMESPACE" default:"default"`
	Timeout       time.Duration `envconfig:"TEMPORAL_DIAL_TIMEOUT" default:"10s"`
	MaxConcurrent int           `envconfig:"CATALOG_API_MAX_CONCURRENT" default:"4"`
}

type Sync struct {
	// Enabled controls whether the HTTP service boots a Temporal worker
	// + installs the sync schedule. In prod the sync can live in its own
	// deployable; in dev we run it in-process.
	Enabled bool `envconfig:"CATALOG_SYNC_ENABLED" default:"true"`
	// ScheduleInterval is the cadence between full sync runs. Daily is
	// plenty for a catalog whose upstream sources update hourly-at-most.
	ScheduleInterval time.Duration `envconfig:"CATALOG_SYNC_INTERVAL" default:"24h"`
}

func Load() (Config, error) {
	var cfg Config
	if err := envconfig.Process("", &cfg); err != nil {
		return Config{}, fmt.Errorf("load config: %w", err)
	}
	return cfg, nil
}
