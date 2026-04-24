// Package storage wraps MinIO reads for the content-gateway. Unlike the
// ingest-worker's writer this module only reads — serving playlists and
// streaming segments on demand.
package storage

import (
	"context"
	"fmt"
	"io"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"github.com/cinema/content-gateway/internal/config"
)

type Client struct {
	c   *minio.Client
	cfg config.MinIO
}

func New(cfg config.MinIO) (*Client, error) {
	mc, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.Secure,
	})
	if err != nil {
		return nil, fmt.Errorf("minio new: %w", err)
	}
	return &Client{c: mc, cfg: cfg}, nil
}

// Fetch returns the full object body. Caller is responsible for closing.
// Used for playlists — tiny files, no range support needed.
func (c *Client) Fetch(ctx context.Context, bucket, key string) (io.ReadCloser, int64, error) {
	obj, err := c.c.GetObject(ctx, bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, 0, fmt.Errorf("get %s/%s: %w", bucket, key, err)
	}
	info, err := obj.Stat()
	if err != nil {
		_ = obj.Close()
		return nil, 0, fmt.Errorf("stat %s/%s: %w", bucket, key, err)
	}
	return obj, info.Size, nil
}

// FetchRange returns a byte range and the object's TOTAL size. The caller
// computes the served length from the requested (start, end) — minio-go's
// Stat() on a ranged reader is ambiguous, so we do one cheap StatObject
// up front to resolve it.
//
// If `end` is negative the range is open-ended (start..EOF).
func (c *Client) FetchRange(ctx context.Context, bucket, key string, start, end int64) (io.ReadCloser, int64, error) {
	info, err := c.c.StatObject(ctx, bucket, key, minio.StatObjectOptions{})
	if err != nil {
		return nil, 0, fmt.Errorf("stat %s/%s: %w", bucket, key, err)
	}
	total := info.Size

	opts := minio.GetObjectOptions{}
	if end < 0 {
		if err := opts.SetRange(start, 0); err != nil {
			return nil, 0, fmt.Errorf("range open: %w", err)
		}
	} else {
		if err := opts.SetRange(start, end); err != nil {
			return nil, 0, fmt.Errorf("range: %w", err)
		}
	}
	obj, err := c.c.GetObject(ctx, bucket, key, opts)
	if err != nil {
		return nil, 0, fmt.Errorf("get %s/%s: %w", bucket, key, err)
	}
	return obj, total, nil
}

// Bucket helpers so callers can stay in this package's vocabulary rather
// than reaching into config.
func (c *Client) RenditionsBucket() string { return c.cfg.RenditionsBucket }
func (c *Client) ThumbnailsBucket() string { return c.cfg.ThumbnailsBucket }

// Stat tells you whether an object exists and its metadata without
// downloading. Useful for readiness probes and pre-flight checks.
func (c *Client) Stat(ctx context.Context, bucket, key string) (minio.ObjectInfo, bool, error) {
	info, err := c.c.StatObject(ctx, bucket, key, minio.StatObjectOptions{})
	if err != nil {
		errResp := minio.ToErrorResponse(err)
		if errResp.Code == "NoSuchKey" || errResp.StatusCode == 404 {
			return minio.ObjectInfo{}, false, nil
		}
		return minio.ObjectInfo{}, false, err
	}
	return info, true, nil
}
