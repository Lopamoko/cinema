package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"

	"github.com/cinema/content-gateway/internal/config"
	"github.com/cinema/content-gateway/internal/db"
	httpapi "github.com/cinema/content-gateway/internal/http"
	"github.com/cinema/content-gateway/internal/logger"
	"github.com/cinema/content-gateway/internal/playback"
	"github.com/cinema/content-gateway/internal/session"
	"github.com/cinema/content-gateway/internal/storage"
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

	pool, err := db.Open(ctx, cfg.DB)
	if err != nil {
		return err
	}
	defer pool.Close()
	log.Info("postgres connected")

	minioClient, err := storage.New(cfg.MinIO)
	if err != nil {
		return err
	}
	log.Info("minio client ready",
		zap.String("endpoint", cfg.MinIO.Endpoint),
		zap.String("renditions_bucket", cfg.MinIO.RenditionsBucket),
	)

	signer := session.NewSigner(cfg.Session.SigningKey, cfg.Session.TTL)
	log.Info("session signer ready",
		zap.Duration("ttl", cfg.Session.TTL),
	)

	repo := playback.NewRepo(pool)
	svc := playback.NewService(repo, minioClient, signer, cfg.HTTP.BaseURL, cfg.TVA.PlaybackBase, log)
	handler := playback.NewHandler(svc)

	registerAPI := func(r chi.Router) {
		r.Route("/playback", handler.Mount)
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

	log.Info("shutdown complete")
	return nil
}
