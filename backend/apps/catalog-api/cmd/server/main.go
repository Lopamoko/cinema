package main

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"go.temporal.io/api/enums/v1"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
	tworkflow "go.temporal.io/sdk/workflow"
	"go.uber.org/zap"

	"github.com/cinema/catalog-api/internal/anilist"
	"github.com/cinema/catalog-api/internal/catalog"
	"github.com/cinema/catalog-api/internal/config"
	"github.com/cinema/catalog-api/internal/db"
	httpapi "github.com/cinema/catalog-api/internal/http"
	"github.com/cinema/catalog-api/internal/logger"
	"github.com/cinema/catalog-api/internal/search"
	cworkflow "github.com/cinema/catalog-api/internal/workflow"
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

	indexer, err := search.New(ctx, cfg.Meili)
	if err != nil {
		return err
	}
	log.Info("meilisearch ready",
		zap.String("host", cfg.Meili.Host),
		zap.String("index", cfg.Meili.IndexName),
	)

	repo := catalog.NewRepo(pool)

	// Worker + schedule for AniList sync. Both are optional — a deploy
	// that does read-only serving can set CATALOG_SYNC_ENABLED=false.
	var w worker.Worker
	var tclient client.Client
	if cfg.Sync.Enabled {
		tc, err := client.DialContext(ctx, client.Options{
			HostPort:  cfg.Temporal.HostPort,
			Namespace: cfg.Temporal.Namespace,
		})
		if err != nil {
			log.Warn("temporal dial failed; sync disabled", zap.Error(err))
		} else {
			tclient = tc
			defer tclient.Close()
			log.Info("temporal connected",
				zap.String("hostport", cfg.Temporal.HostPort),
				zap.String("task_queue", cworkflow.TaskQueue),
			)

			anilistClient := anilist.New(anilist.Config{
				Endpoint:    cfg.AniList.Endpoint,
				HTTPTimeout: cfg.AniList.HTTPTimeout,
				PerPage:     cfg.AniList.PerPage,
			})
			acts := &cworkflow.Activities{
				AniList: anilistClient,
				Repo:    repo,
				Indexer: indexer,
				Log:     log,
			}

			w = worker.New(tclient, cworkflow.TaskQueue, worker.Options{
				MaxConcurrentActivityExecutionSize:     cfg.Temporal.MaxConcurrent,
				MaxConcurrentWorkflowTaskExecutionSize: cfg.Temporal.MaxConcurrent,
				WorkerStopTimeout:                      30 * time.Second,
			})
			w.RegisterWorkflowWithOptions(cworkflow.CatalogSyncWorkflow,
				tworkflow.RegisterOptions{Name: cworkflow.SyncWorkflowName})
			w.RegisterActivityWithOptions(acts.FetchAniListPage,
				activity.RegisterOptions{Name: "FetchAniListPage"})
			w.RegisterActivityWithOptions(acts.UpsertTitles,
				activity.RegisterOptions{Name: "UpsertTitles"})

			if err := w.Start(); err != nil {
				return err
			}
			defer w.Stop()

			if err := ensureSchedule(ctx, tclient, cfg, log); err != nil {
				log.Warn("catalog schedule not installed", zap.Error(err))
			}
		}
	}

	server := httpapi.NewServer(cfg.HTTP, log, repo, indexer)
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

// ensureSchedule upserts the Temporal Schedule that fires the catalog
// sync workflow daily. Idempotent: "already exists" on restart is a
// success, not an error.
func ensureSchedule(ctx context.Context, c client.Client, cfg config.Config, log *zap.Logger) error {
	sc := c.ScheduleClient()
	_, err := sc.Create(ctx, client.ScheduleOptions{
		ID: cworkflow.SyncScheduleID,
		Spec: client.ScheduleSpec{
			Intervals: []client.ScheduleIntervalSpec{{Every: cfg.Sync.ScheduleInterval}},
		},
		Action: &client.ScheduleWorkflowAction{
			ID:        cworkflow.SyncScheduleID + "-run",
			Workflow:  cworkflow.SyncWorkflowName,
			TaskQueue: cworkflow.TaskQueue,
			Args:      []any{cworkflow.SyncAniListInput{MaxPages: cfg.AniList.MaxPages}},
		},
		Overlap: enums.SCHEDULE_OVERLAP_POLICY_SKIP,
	})
	if err == nil {
		log.Info("catalog sync schedule installed",
			zap.Duration("interval", cfg.Sync.ScheduleInterval))
		return nil
	}
	if strings.Contains(strings.ToLower(err.Error()), "already exists") {
		return nil
	}
	return errors.Join(errors.New("create schedule"), err)
}
