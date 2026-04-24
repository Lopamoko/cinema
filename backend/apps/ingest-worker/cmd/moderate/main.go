// moderate is a dev helper that sends a moderation.decision signal to a
// running IngestSubmission workflow. It is a stand-in for Phase 3's
// moderation-api (NestJS) — good enough to exercise the approved/rejected
// branches end-to-end today.
//
// Usage:
//
//	moderate approve <submissionID> [reason] [--moderator <id>]
//	moderate reject  <submissionID> <reason> [--moderator <id>]
//
// Env:
//
//	TEMPORAL_HOSTPORT  (default localhost:58233)
//	TEMPORAL_NAMESPACE (default "default")
package main

import (
	"context"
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
	fs := flag.NewFlagSet("moderate", flag.ContinueOnError)
	moderator := fs.String("moderator", "dev-cli", "moderator id recorded on the signal")
	hostport := fs.String("temporal", envOr("TEMPORAL_HOSTPORT", "localhost:58233"), "Temporal frontend host:port")
	namespace := fs.String("namespace", envOr("TEMPORAL_NAMESPACE", "default"), "Temporal namespace")

	if len(os.Args) < 2 {
		return usageErr()
	}

	verb := os.Args[1]
	if err := fs.Parse(os.Args[2:]); err != nil {
		return err
	}
	positional := fs.Args()

	var decision contracts.ModerationDecision
	switch verb {
	case "approve":
		if len(positional) < 1 {
			return usageErr()
		}
		decision = contracts.ModerationDecision{Approved: true, ModeratorID: *moderator}
		if len(positional) >= 2 {
			decision.Reason = positional[1]
		}
	case "reject":
		if len(positional) < 2 {
			return fmt.Errorf("reject requires <submissionID> <reason>")
		}
		decision = contracts.ModerationDecision{Approved: false, Reason: positional[1], ModeratorID: *moderator}
	default:
		return usageErr()
	}

	submissionID := positional[0]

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

	wfID := contracts.WorkflowIDFor(submissionID)
	if err := c.SignalWorkflow(ctx, wfID, "", contracts.ModerationDecisionSignal, decision); err != nil {
		return fmt.Errorf("signal %s: %w", wfID, err)
	}

	action := "APPROVED"
	if !decision.Approved {
		action = "REJECTED"
	}
	fmt.Printf("%s submission %s (workflow %s)\n", action, submissionID, wfID)
	return nil
}

func usageErr() error {
	return fmt.Errorf(
		"usage:\n" +
			"  moderate approve <submissionID> [reason] [--moderator <id>]\n" +
			"  moderate reject  <submissionID> <reason> [--moderator <id>]")
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
