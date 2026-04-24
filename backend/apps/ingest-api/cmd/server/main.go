package main

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"

	"github.com/cinema/ingest-api/internal/arweave"
	"github.com/cinema/ingest-api/internal/auth"
	"github.com/cinema/ingest-api/internal/cache"
	"github.com/cinema/ingest-api/internal/config"
	"github.com/cinema/ingest-api/internal/db"
	httpapi "github.com/cinema/ingest-api/internal/http"
	"github.com/cinema/ingest-api/internal/logger"
	"github.com/cinema/ingest-api/internal/nonce"
	"github.com/cinema/ingest-api/internal/submission"
	"github.com/cinema/ingest-api/internal/telemetry"
	"github.com/cinema/ingest-api/internal/temporalx"
)

func main() {
	if err := run(); err != nil {
		os.Stderr.WriteString("fatal: " + err.Error() + "\n")
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	log, err := logger.New(cfg.Log, cfg.Service)
	if err != nil {
		return err
	}
	defer func() { _ = log.Sync() }()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	shutdownTelemetry, err := telemetry.Setup(ctx, cfg.Telemetry, cfg.Service)
	if err != nil {
		log.Warn("telemetry setup failed; continuing without tracing", zap.Error(err))
		shutdownTelemetry = func(context.Context) error { return nil }
	}

	// ------------------------------------------------------------------
	// Infra clients
	// ------------------------------------------------------------------
	pool, err := db.Open(ctx, cfg.DB)
	if err != nil {
		return err
	}
	defer pool.Close()
	log.Info("postgres connected", zap.String("dsn", maskDSN(cfg.DB.DSN)))

	redisClient, err := cache.Open(ctx, cfg.Redis)
	if err != nil {
		return err
	}
	defer func() { _ = redisClient.Close() }()
	log.Info("redis connected", zap.String("addr", cfg.Redis.Addr))

	arClient, err := arweave.New(arweave.Config{
		GatewayURL:       cfg.Arweave.GatewayURL,
		MinConfirmations: cfg.Arweave.MinConfirmations,
		HTTPTimeout:      cfg.Arweave.HTTPTimeout,
	})
	if err != nil {
		return err
	}

	temporalClient, err := temporalx.Dial(ctx, cfg.Temporal)
	if err != nil {
		log.Warn("temporal dial failed; submissions will persist but no workflow kick-off",
			zap.Error(err))
	}
	if temporalClient != nil {
		log.Info("temporal connected",
			zap.String("hostport", cfg.Temporal.HostPort),
			zap.String("namespace", cfg.Temporal.Namespace))
		defer temporalClient.Close()
	}

	// ------------------------------------------------------------------
	// Domain wiring
	// ------------------------------------------------------------------
	nonceSvc := nonce.New(redisClient, cfg.Nonce)
	siweVerifier := auth.New(cfg.SIWE)

	submissionRepo := submission.NewRepo(pool)
	starter := submission.NewTemporalStarter(temporalClient, log)
	submitter := submission.NewSubmitter(submissionRepo, nonceSvc, siweVerifier, arClient, starter, log, cfg.Delivery.Backend)
	submissionHandler := submission.NewHandler(nonceSvc, submitter, submissionRepo)

	// ------------------------------------------------------------------
	// HTTP server
	// ------------------------------------------------------------------
	registerAPI := func(r chi.Router) {
		r.Route("/submissions", submissionHandler.Mount)
	}

	server := httpapi.NewServer(cfg.HTTP, log, registerAPI)

	serverErr := make(chan error, 1)
	go func() { serverErr <- server.Start() }()

	select {
	case <-ctx.Done():
		log.Info("shutdown signal received")
	case err := <-serverErr:
		if err != nil {
			log.Error("http server exited", zap.Error(err))
			return err
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.HTTP.ShutdownTimeout+5*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Error("graceful shutdown failed", zap.Error(err))
	}
	if err := shutdownTelemetry(shutdownCtx); err != nil && !errors.Is(err, context.Canceled) {
		log.Warn("telemetry shutdown failed", zap.Error(err))
	}

	log.Info("shutdown complete")
	return nil
}

// maskDSN strips the password from a Postgres DSN for safe logging.
// We only need a rough hint for ops (host+db), not full fidelity.
func maskDSN(dsn string) string {
	const mask = "***"
	at := -1
	colon := -1
	for i := 0; i < len(dsn); i++ {
		if dsn[i] == '@' {
			at = i
		}
		if dsn[i] == ':' && at == -1 {
			if i+2 < len(dsn) && dsn[i:i+3] == "://" {
				i += 2
				continue
			}
			colon = i
		}
	}
	if at == -1 || colon == -1 || colon >= at {
		return dsn
	}
	return dsn[:colon+1] + mask + dsn[at:]
}
