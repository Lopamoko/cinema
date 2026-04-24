// reconcile is a dev/ops CLI that triggers an ad-hoc run of the reconciler
// workflow. Use it when you want an immediate sweep instead of waiting for
// the next Temporal Schedule firing.
//
// Usage:
//
//	reconcile          # start a fresh run and wait for the report
//	reconcile --dry-run
//	reconcile --batch 50
//
// Env:
//
//	TEMPORAL_HOSTPORT  (default localhost:58233)
//	TEMPORAL_NAMESPACE (default "default")
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.temporal.io/sdk/client"

	"github.com/cinema/contracts"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "fatal:", err)
		os.Exit(1)
	}
}

func run() error {
	var (
		hostport  = flag.String("temporal", envOr("TEMPORAL_HOSTPORT", "localhost:58233"), "Temporal host:port")
		namespace = flag.String("namespace", envOr("TEMPORAL_NAMESPACE", "default"), "Temporal namespace")
		dryRun    = flag.Bool("dry-run", false, "scan and report without taking corrective action")
		batch     = flag.Int("batch", 0, "override reconcile batch size (0 = worker default)")
		wait      = flag.Duration("wait", 30*time.Second, "how long to wait for the report")
	)
	flag.Parse()

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	dialCtx, dialCancel := context.WithTimeout(ctx, 10*time.Second)
	defer dialCancel()

	c, err := client.DialContext(dialCtx, client.Options{
		HostPort:  *hostport,
		Namespace: *namespace,
	})
	if err != nil {
		return fmt.Errorf("dial temporal: %w", err)
	}
	defer c.Close()

	// Deterministic ad-hoc workflow id. Allows concurrent one-off runs
	// without colliding with the scheduled instance by including a
	// timestamp suffix.
	wfID := fmt.Sprintf("%s-adhoc-%d", contracts.ReconcileScheduleID, time.Now().UnixNano())

	run, err := c.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
		ID:        wfID,
		TaskQueue: contracts.IngestTaskQueue,
	}, contracts.ReconcileIngestWorkflowName, contracts.ReconcileInput{
		DryRun:    *dryRun,
		BatchSize: *batch,
	})
	if err != nil {
		return fmt.Errorf("start reconcile: %w", err)
	}

	waitCtx, waitCancel := context.WithTimeout(ctx, *wait)
	defer waitCancel()

	var report contracts.ReconcileReport
	if err := run.Get(waitCtx, &report); err != nil {
		return fmt.Errorf("wait for report: %w", err)
	}

	out, _ := json.MarshalIndent(report, "", "  ")
	fmt.Println(string(out))
	return nil
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
