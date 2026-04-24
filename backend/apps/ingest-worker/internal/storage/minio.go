// Package storage owns the MinIO client used by ingest-worker activities to
// write downloaded masters and moderator previews to the staging bucket.
package storage

import (
	"context"
	"fmt"
	"io"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"github.com/cinema/ingest-worker/internal/config"
)

type Client struct {
	c   *minio.Client
	cfg config.MinIO
}

func New(ctx context.Context, cfg config.MinIO) (*Client, error) {
	mc, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.Secure,
	})
	if err != nil {
		return nil, fmt.Errorf("minio new: %w", err)
	}

	// Ensure all buckets we plan to write to exist. The compose init job
	// creates them, but being resilient to a wiped volume keeps the worker
	// bootable without extra manual steps.
	for _, bucket := range dedup(cfg.StagingBucket, cfg.PreviewBucket, cfg.RenditionsBucket, cfg.ThumbnailsBucket) {
		if err := ensureBucket(ctx, mc, bucket); err != nil {
			return nil, err
		}
	}
	return &Client{c: mc, cfg: cfg}, nil
}

// PutStream uploads an unbounded reader to a bucket. size=-1 lets MinIO stream
// with automatic multipart; use this when we do not know the exact byte count
// up front (e.g. Arweave downloads with chunked-encoded responses).
func (c *Client) PutStream(ctx context.Context, bucket, key string, r io.Reader, size int64, contentType string) error {
	opts := minio.PutObjectOptions{ContentType: contentType}
	_, err := c.c.PutObject(ctx, bucket, key, r, size, opts)
	if err != nil {
		return fmt.Errorf("put %s/%s: %w", bucket, key, err)
	}
	return nil
}

// PutFile uploads a file from the local filesystem. Used for ffmpeg outputs
// that live on disk before upload.
func (c *Client) PutFile(ctx context.Context, bucket, key, localPath, contentType string) (int64, error) {
	info, err := c.c.FPutObject(ctx, bucket, key, localPath, minio.PutObjectOptions{ContentType: contentType})
	if err != nil {
		return 0, fmt.Errorf("fput %s/%s: %w", bucket, key, err)
	}
	return info.Size, nil
}

// StatObject returns size & metadata. Returns a boolean for existence to keep
// callers from having to inspect error codes.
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

// StagingBucket is a convenience accessor for the configured master bucket.
func (c *Client) StagingBucket() string { return c.cfg.StagingBucket }

// PreviewBucket is a convenience accessor for the configured preview bucket.
func (c *Client) PreviewBucket() string { return c.cfg.PreviewBucket }

// RenditionsBucket is where HLS ladder segments + playlists land.
func (c *Client) RenditionsBucket() string { return c.cfg.RenditionsBucket }

// ThumbnailsBucket is where poster thumbnails + sprite sheets land.
func (c *Client) ThumbnailsBucket() string { return c.cfg.ThumbnailsBucket }

// FGet downloads an object to a local file path.
func (c *Client) FGet(ctx context.Context, bucket, key, localPath string) error {
	return c.c.FGetObject(ctx, bucket, key, localPath, minio.GetObjectOptions{})
}

func ensureBucket(ctx context.Context, mc *minio.Client, bucket string) error {
	exists, err := mc.BucketExists(ctx, bucket)
	if err != nil {
		return fmt.Errorf("bucket exists %s: %w", bucket, err)
	}
	if exists {
		return nil
	}
	if err := mc.MakeBucket(ctx, bucket, minio.MakeBucketOptions{}); err != nil {
		return fmt.Errorf("make bucket %s: %w", bucket, err)
	}
	return nil
}

func dedup(in ...string) []string {
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, v := range in {
		if v == "" {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}
