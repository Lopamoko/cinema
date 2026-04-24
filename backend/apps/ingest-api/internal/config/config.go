package config

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"

	"github.com/cinema/ingest-api/internal/auth"
	"github.com/cinema/ingest-api/internal/cache"
	"github.com/cinema/ingest-api/internal/db"
	"github.com/cinema/ingest-api/internal/nonce"
	"github.com/cinema/ingest-api/internal/temporalx"
)

type Config struct {
	Service   Service
	HTTP      HTTP
	Log       Log
	Telemetry Telemetry
	Arweave   Arweave
	DB        db.Config
	Redis     cache.Config
	Nonce     nonce.Config
	SIWE      auth.VerifierConfig
	Temporal  temporalx.Config
	Delivery  Delivery
}

// Delivery selects which downstream delivery backend the workflow should
// use after moderator approval. Read once at boot and passed through
// IngestSubmissionInput on every workflow start — the workflow itself
// stays deterministic.
type Delivery struct {
	Backend string `envconfig:"DELIVERY_BACKEND" default:"minio"`
}

type Service struct {
	Name    string `envconfig:"SERVICE_NAME" default:"ingest-api"`
	Version string `envconfig:"SERVICE_VERSION" default:"dev"`
	Env     string `envconfig:"SERVICE_ENV" default:"dev"`
}

type HTTP struct {
	Port            int           `envconfig:"INGEST_API_PORT" default:"8090"`
	ReadTimeout     time.Duration `envconfig:"INGEST_API_READ_TIMEOUT" default:"15s"`
	WriteTimeout    time.Duration `envconfig:"INGEST_API_WRITE_TIMEOUT" default:"30s"`
	IdleTimeout     time.Duration `envconfig:"INGEST_API_IDLE_TIMEOUT" default:"60s"`
	ShutdownTimeout time.Duration `envconfig:"INGEST_API_SHUTDOWN_TIMEOUT" default:"20s"`
}

type Log struct {
	Level  string `envconfig:"INGEST_API_LOG_LEVEL" default:"info"`
	Format string `envconfig:"INGEST_API_LOG_FORMAT" default:"json"` // json|console
}

type Telemetry struct {
	OTLPEndpoint string `envconfig:"OTEL_EXPORTER_OTLP_ENDPOINT" default:"localhost:4317"`
	Enabled      bool   `envconfig:"OTEL_ENABLED" default:"true"`
}

type Arweave struct {
	GatewayURL       string        `envconfig:"ARWEAVE_GATEWAY_URL" default:"https://arweave.net"`
	IrysNode         string        `envconfig:"IRYS_NODE_URL" default:"https://node1.irys.xyz"`
	MinConfirmations int           `envconfig:"ARWEAVE_MIN_CONFIRMATIONS" default:"3"`
	HTTPTimeout      time.Duration `envconfig:"ARWEAVE_HTTP_TIMEOUT" default:"10s"`
}

func Load() (Config, error) {
	var cfg Config
	if err := envconfig.Process("", &cfg); err != nil {
		return Config{}, fmt.Errorf("load config: %w", err)
	}
	return cfg, nil
}
