package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.temporal.io/api/enums/v1"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
	tworkflow "go.temporal.io/sdk/workflow"
	"go.uber.org/zap"

	"github.com/cinema/contracts"
	"github.com/cinema/ingest-worker/internal/activities"
	"github.com/cinema/ingest-worker/internal/config"
	"github.com/cinema/ingest-worker/internal/db"
	"github.com/cinema/ingest-worker/internal/delivery"
	"github.com/cinema/ingest-worker/internal/logger"
	"github.com/cinema/ingest-worker/internal/reconcile"
	"github.com/cinema/ingest-worker/internal/storage"
	"github.com/cinema/ingest-worker/internal/tva"
	"github.com/cinema/ingest-worker/internal/workflow"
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

	store, err := storage.New(ctx, cfg.MinIO)
	if err != nil {
		return err
	}
	log.Info("minio ready",
		zap.String("endpoint", cfg.MinIO.Endpoint),
		zap.String("staging_bucket", cfg.MinIO.StagingBucket),
		zap.String("renditions_bucket", cfg.MinIO.RenditionsBucket),
	)

	publisher, err := buildPublisher(ctx, cfg)
	if err != nil {
		return err
	}
	log.Info("delivery publisher selected", zap.String("backend", publisher.Backend()))

	tclient, err := client.DialContext(ctx, client.Options{
		HostPort:  cfg.Temporal.HostPort,
		Namespace: cfg.Temporal.Namespace,
	})
	if err != nil {
		return err
	}
	defer tclient.Close()
	log.Info("temporal connected",
		zap.String("hostport", cfg.Temporal.HostPort),
		zap.String("task_queue", contracts.IngestTaskQueue),
	)

	// ------------------------------------------------------------------
	// Activity structs — shared clients injected once.
	// ------------------------------------------------------------------
	statusAct := &activities.StatusActivities{Pool: pool}
	downloadAct := &activities.DownloadActivities{
		Pool:    pool,
		Storage: store,
		HTTP:    &http.Client{Timeout: cfg.Arweave.HTTPTimeout},
		Arweave: cfg.Arweave,
		Log:     log,
	}
	probeAct := &activities.ProbeActivities{
		Pool: pool, Storage: store, FFprobe: cfg.FFmpeg, MinIO: cfg.MinIO, Log: log,
	}
	previewAct := &activities.PreviewActivities{
		Pool: pool, Storage: store, FFmpeg: cfg.FFmpeg, MinIO: cfg.MinIO,
		Cfg: cfg.Preview, Log: log,
	}
	transcodeAct := &activities.TranscodeActivities{
		Pool: pool, Storage: store, Publisher: publisher,
		FFmpeg: cfg.FFmpeg, Transcode: cfg.Transcode, MinIO: cfg.MinIO, Log: log,
	}
	masterAct := &activities.MasterPlaylistActivities{
		Pool: pool, Publisher: publisher, Log: log,
	}
	thumbAct := &activities.ThumbnailActivities{
		Pool: pool, Storage: store, Publisher: publisher,
		FFmpeg: cfg.FFmpeg, Cfg: cfg.Thumbnail, MinIO: cfg.MinIO, Log: log,
	}

	w := worker.New(tclient, contracts.IngestTaskQueue, worker.Options{
		MaxConcurrentActivityExecutionSize:     cfg.Temporal.MaxConcurrent,
		MaxConcurrentWorkflowTaskExecutionSize: cfg.Temporal.MaxConcurrent,
		WorkerStopTimeout:                      30 * time.Second,
	})

	w.RegisterWorkflowWithOptions(workflow.IngestSubmission,
		tworkflow.RegisterOptions{Name: contracts.IngestSubmissionWorkflowName})

	// Status transitions
	w.RegisterActivityWithOptions(statusAct.SetStatus, activity.RegisterOptions{Name: "SetStatus"})
	w.RegisterActivityWithOptions(statusAct.MarkInvalidMedia, activity.RegisterOptions{Name: "MarkInvalidMedia"})
	w.RegisterActivityWithOptions(statusAct.MarkFailed, activity.RegisterOptions{Name: "MarkFailed"})
	w.RegisterActivityWithOptions(statusAct.MarkRejected, activity.RegisterOptions{Name: "MarkRejected"})

	// Phase 2a
	w.RegisterActivityWithOptions(downloadAct.DownloadMaster, activity.RegisterOptions{Name: "DownloadMaster"})
	w.RegisterActivityWithOptions(probeAct.Probe, activity.RegisterOptions{Name: "Probe"})
	w.RegisterActivityWithOptions(previewAct.GeneratePreview, activity.RegisterOptions{Name: "GeneratePreview"})

	// Phase 2b
	w.RegisterActivityWithOptions(transcodeAct.TranscodeRendition, activity.RegisterOptions{Name: "TranscodeRendition"})
	w.RegisterActivityWithOptions(masterAct.GenerateMasterPlaylist, activity.RegisterOptions{Name: "GenerateMasterPlaylist"})
	w.RegisterActivityWithOptions(thumbAct.GenerateThumbnails, activity.RegisterOptions{Name: "GenerateThumbnails"})

	// Phase 4b — Theta Video API delivery (registered only when
	// credentials are configured; a worker without TVA creds still
	// handles minio-backed submissions without surprising at runtime).
	if cfg.Delivery.TVA.SAID != "" && cfg.Delivery.TVA.SASecret != "" {
		tvaClient, err := tva.New(tva.Config{
			APIEndpoint:  cfg.Delivery.TVA.APIEndpoint,
			PlaybackBase: cfg.Delivery.TVA.PlaybackBase,
			SAID:         cfg.Delivery.TVA.SAID,
			SASecret:     cfg.Delivery.TVA.SASecret,
			HTTPTimeout:  cfg.Delivery.TVA.HTTPTimeout,
		})
		if err != nil {
			return fmt.Errorf("tva client: %w", err)
		}
		tvaAct := &activities.TVAActivities{
			Pool:   pool,
			Client: tvaClient,
			MinIO:  cfg.MinIO,
			Poll: activities.PollConfig{
				Interval: cfg.Delivery.TVA.PollInterval,
				Timeout:  cfg.Delivery.TVA.PollTimeout,
			},
			Log: log,
		}
		w.RegisterActivityWithOptions(tvaAct.UploadToTVA, activity.RegisterOptions{Name: "UploadToTVA"})
		w.RegisterActivityWithOptions(tvaAct.WaitForTVATranscode, activity.RegisterOptions{Name: "WaitForTVATranscode"})
		w.RegisterActivityWithOptions(tvaAct.RecordTVAArtifact, activity.RegisterOptions{Name: "RecordTVAArtifact"})
		log.Info("TVA activities registered", zap.String("endpoint", cfg.Delivery.TVA.APIEndpoint))
	} else if cfg.Delivery.Backend == "tva" {
		return fmt.Errorf("DELIVERY_BACKEND=tva but TVA_SA_ID / TVA_SA_SECRET not set")
	}

	// Phase 2c — reconciler.
	reconcileAct := &reconcile.Activities{
		Pool:     pool,
		Temporal: tclient,
		Log:      log,
	}
	w.RegisterWorkflowWithOptions(workflow.ReconcileIngestWorkflow,
		tworkflow.RegisterOptions{Name: contracts.ReconcileIngestWorkflowName})
	w.RegisterActivityWithOptions(wrapFindOrphans(reconcileAct, cfg.Reconcile),
		activity.RegisterOptions{Name: "FindOrphans"})
	w.RegisterActivityWithOptions(wrapFindStalled(reconcileAct, cfg.Reconcile),
		activity.RegisterOptions{Name: "FindStalled"})
	w.RegisterActivityWithOptions(reconcileAct.DescribeIngestWorkflow,
		activity.RegisterOptions{Name: "DescribeIngestWorkflow"})
	w.RegisterActivityWithOptions(reconcileAct.RestartIngestWorkflow,
		activity.RegisterOptions{Name: "RestartIngestWorkflow"})
	w.RegisterActivityWithOptions(reconcileAct.SurfaceStalled,
		activity.RegisterOptions{Name: "SurfaceStalled"})
	w.RegisterActivityWithOptions(reconcileAct.RecordInconsistency,
		activity.RegisterOptions{Name: "RecordInconsistency"})

	if cfg.Reconcile.Enabled {
		if err := ensureReconcileSchedule(ctx, tclient, cfg.Reconcile, log); err != nil {
			log.Warn("reconcile schedule not installed; runs must be triggered manually",
				zap.Error(err))
		}
	}

	log.Info("worker starting")
	if err := w.Start(); err != nil {
		return err
	}
	defer w.Stop()

	<-ctx.Done()
	log.Info("shutdown signal received")
	return nil
}

// buildPublisher resolves the static-publisher used by the MinIO delivery
// path (ladder segments + master playlist + thumbnails). The TVA path does
// NOT use a Publisher — Theta owns both storage and delivery there.
//
// For a tva-only deployment we still construct the MinIO publisher because
// previews are always served through MinIO; for a minio-only deployment we
// construct the publisher unconditionally as well. Either way, this is the
// right abstraction.
func buildPublisher(ctx context.Context, cfg config.Config) (delivery.Publisher, error) {
	switch cfg.Delivery.Backend {
	case "minio", "tva", "":
		return delivery.NewMinIOPublisher(ctx, cfg.MinIO, cfg.Delivery)
	default:
		return nil, fmt.Errorf("unknown delivery backend %q", cfg.Delivery.Backend)
	}
}

// wrapFindOrphans injects the configured OrphanAge into the activity input.
// The workflow stays free of environment lookups (determinism) and the
// activity body stays free of config imports (unit-testability) — config
// binding happens right here, once, at registration time.
func wrapFindOrphans(a *reconcile.Activities, rc config.Reconcile) func(context.Context, reconcile.FindOrphansInput) ([]reconcile.SubmissionRef, error) {
	return func(ctx context.Context, in reconcile.FindOrphansInput) ([]reconcile.SubmissionRef, error) {
		if in.OrphanAge == 0 {
			in.OrphanAge = rc.OrphanAge
		}
		if in.Limit == 0 {
			in.Limit = rc.BatchSize
		}
		return a.FindOrphans(ctx, in)
	}
}

// wrapFindStalled mirrors wrapFindOrphans for the stalled query.
func wrapFindStalled(a *reconcile.Activities, rc config.Reconcile) func(context.Context, reconcile.FindStalledInput) ([]reconcile.SubmissionRef, error) {
	return func(ctx context.Context, in reconcile.FindStalledInput) ([]reconcile.SubmissionRef, error) {
		if in.StallAge == 0 {
			in.StallAge = rc.StallAge
		}
		if in.Limit == 0 {
			in.Limit = rc.BatchSize
		}
		return a.FindStalled(ctx, in)
	}
}

// ensureReconcileSchedule upserts the Temporal Schedule that fires the
// reconciler on a recurring cadence. Creating is idempotent: we attempt
// Create and tolerate an "already exists" error. Updating on interval
// change is a future enhancement — operators can delete the schedule
// manually and let the worker recreate it.
func ensureReconcileSchedule(ctx context.Context, c client.Client, rc config.Reconcile, log *zap.Logger) error {
	sc := c.ScheduleClient()
	_, err := sc.Create(ctx, client.ScheduleOptions{
		ID: contracts.ReconcileScheduleID,
		Spec: client.ScheduleSpec{
			Intervals: []client.ScheduleIntervalSpec{{Every: rc.ScheduleInterval}},
		},
		Action: &client.ScheduleWorkflowAction{
			ID:        contracts.ReconcileScheduleID + "-run",
			Workflow:  contracts.ReconcileIngestWorkflowName,
			TaskQueue: contracts.IngestTaskQueue,
			Args:      []any{contracts.ReconcileInput{}},
		},
		Overlap: enums.SCHEDULE_OVERLAP_POLICY_SKIP,
	})
	if err != nil {
		if isScheduleAlreadyExists(err) {
			log.Info("reconcile schedule already exists",
				zap.String("schedule_id", contracts.ReconcileScheduleID))
			return nil
		}
		return err
	}
	log.Info("reconcile schedule installed",
		zap.String("schedule_id", contracts.ReconcileScheduleID),
		zap.Duration("interval", rc.ScheduleInterval),
	)
	return nil
}

// isScheduleAlreadyExists matches Temporal's error text for schedule
// conflicts. The SDK does not expose a typed error for this as of v1.42,
// so string matching is the pragmatic fallback.
func isScheduleAlreadyExists(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return containsCaseInsensitive(msg, "already exists")
}

func containsCaseInsensitive(s, sub string) bool {
	// Small helper to avoid pulling strings into this file just for one
	// check; rolling our own keeps the top of the file tidy.
	if len(sub) == 0 {
		return true
	}
	sl := len(sub)
	for i := 0; i+sl <= len(s); i++ {
		if equalFold(s[i:i+sl], sub) {
			return true
		}
	}
	return false
}

func equalFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		if lower(a[i]) != lower(b[i]) {
			return false
		}
	}
	return true
}

func lower(c byte) byte {
	if c >= 'A' && c <= 'Z' {
		return c + ('a' - 'A')
	}
	return c
}
