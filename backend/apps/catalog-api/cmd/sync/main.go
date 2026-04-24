// sync triggers an ad-hoc run of the catalog sync workflow. Used during
// the first-populate (fresh DB → "go grab some anime right now") and
// after changing sync knobs.
//
// Usage:
//
//	sync                           # default 10 pages
//	sync --max-pages 40            # bigger batch
//	sync --wait 5m                 # longer wait for the report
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

	cworkflow "github.com/cinema/catalog-api/internal/workflow"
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
		maxPages  = flag.Int("max-pages", 10, "AniList pages to fetch")
		wait      = flag.Duration("wait", 2*time.Minute, "how long to wait for the report")
	)
	flag.Parse()

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	dialCtx, dialCancel := context.WithTimeout(ctx, 10*time.Second)
	defer dialCancel()

	c, err := client.DialContext(dialCtx, client.Options{
		HostPort: *hostport, Namespace: *namespace,
	})
	if err != nil {
		return fmt.Errorf("dial temporal: %w", err)
	}
	defer c.Close()

	wfID := fmt.Sprintf("%s-adhoc-%d", cworkflow.SyncScheduleID, time.Now().UnixNano())
	run, err := c.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
		ID:        wfID,
		TaskQueue: cworkflow.TaskQueue,
	}, cworkflow.SyncWorkflowName, cworkflow.SyncAniListInput{MaxPages: *maxPages})
	if err != nil {
		return fmt.Errorf("start workflow: %w", err)
	}
	fmt.Printf("started %s, waiting up to %s for report...\n", wfID, *wait)

	waitCtx, waitCancel := context.WithTimeout(ctx, *wait)
	defer waitCancel()

	var report cworkflow.SyncReport
	if err := run.Get(waitCtx, &report); err != nil {
		return fmt.Errorf("wait: %w", err)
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
