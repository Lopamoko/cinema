package cache

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type Config struct {
	Addr     string        `envconfig:"INGEST_API_REDIS_ADDR" default:"localhost:58379"`
	Password string        `envconfig:"INGEST_API_REDIS_PASSWORD" default:""`
	DB       int           `envconfig:"INGEST_API_REDIS_DB" default:"0"`
	Timeout  time.Duration `envconfig:"INGEST_API_REDIS_TIMEOUT" default:"2s"`
}

func Open(ctx context.Context, cfg Config) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:         cfg.Addr,
		Password:     cfg.Password,
		DB:           cfg.DB,
		DialTimeout:  cfg.Timeout,
		ReadTimeout:  cfg.Timeout,
		WriteTimeout: cfg.Timeout,
	})

	pingCtx, cancel := context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()
	if err := client.Ping(pingCtx).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("ping redis: %w", err)
	}
	return client, nil
}
