// Package temporalx wraps go.temporal.io/sdk/client with our config knobs and
// a thin interface that the submission layer can depend on without pulling
// the Temporal SDK into its tests.
package temporalx

import (
	"context"
	"fmt"
	"time"

	"go.temporal.io/sdk/client"
)

type Config struct {
	HostPort  string        `envconfig:"TEMPORAL_HOSTPORT" default:"localhost:58233"`
	Namespace string        `envconfig:"TEMPORAL_NAMESPACE" default:"default"`
	Enabled   bool          `envconfig:"TEMPORAL_ENABLED" default:"false"`
	Timeout   time.Duration `envconfig:"TEMPORAL_DIAL_TIMEOUT" default:"3s"`
}

// Dial returns a connected Temporal client or a nil client (with nil error)
// when Temporal is disabled in config. Callers must tolerate a nil client by
// falling back to a no-op starter.
func Dial(ctx context.Context, cfg Config) (client.Client, error) {
	if !cfg.Enabled {
		return nil, nil
	}

	dialCtx, cancel := context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()

	c, err := client.DialContext(dialCtx, client.Options{
		HostPort:  cfg.HostPort,
		Namespace: cfg.Namespace,
	})
	if err != nil {
		return nil, fmt.Errorf("dial temporal: %w", err)
	}
	return c, nil
}
