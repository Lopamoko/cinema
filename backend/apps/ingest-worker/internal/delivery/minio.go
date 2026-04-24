package delivery

import (
	"context"
	"fmt"
	"strings"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"github.com/cinema/ingest-worker/internal/config"
)

// MinIOPublisher writes renditions and thumbnails to the two MinIO buckets
// (cinema-renditions, cinema-thumbnails) and builds playback URLs pointing
// at the configured MinIOPublicBaseURL. Suitable for dev and a no-CDN
// production topology.
type MinIOPublisher struct {
	mc                *minio.Client
	renditionsBucket  string
	thumbnailsBucket  string
	publicBase        string
}

func NewMinIOPublisher(ctx context.Context, m config.MinIO, d config.Delivery) (*MinIOPublisher, error) {
	mc, err := minio.New(m.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(m.AccessKey, m.SecretKey, ""),
		Secure: m.Secure,
	})
	if err != nil {
		return nil, fmt.Errorf("minio new: %w", err)
	}
	return &MinIOPublisher{
		mc:               mc,
		renditionsBucket: m.RenditionsBucket,
		thumbnailsBucket: m.ThumbnailsBucket,
		publicBase:       strings.TrimRight(d.MinIOPublicBaseURL, "/"),
	}, nil
}

func (p *MinIOPublisher) Backend() string { return "minio" }

func (p *MinIOPublisher) PublishFile(ctx context.Context, submissionID, logicalPath, localPath string, kind ArtifactKind) (PublishedFile, error) {
	bucket := p.pickBucket(kind)
	key := keyFor(submissionID, logicalPath)
	contentType := ContentTypeFor(logicalPath)

	opts := minio.PutObjectOptions{
		ContentType:  contentType,
		CacheControl: cacheControlFor(kind),
	}
	info, err := p.mc.FPutObject(ctx, bucket, key, localPath, opts)
	if err != nil {
		return PublishedFile{}, fmt.Errorf("fput %s/%s: %w", bucket, key, err)
	}

	return PublishedFile{
		Bucket:      bucket,
		Key:         key,
		PublicURL:   p.publicBase + "/" + bucket + "/" + key,
		Bytes:       info.Size,
		ContentType: contentType,
	}, nil
}

func (p *MinIOPublisher) pickBucket(kind ArtifactKind) string {
	switch kind {
	case KindPoster, KindSprite:
		return p.thumbnailsBucket
	default:
		return p.renditionsBucket
	}
}

// cacheControlFor picks HTTP Cache-Control headers per artifact type.
// Playlists change (manifest updates if we rebuild ladder) so short TTL;
// segments are immutable under a stable URL so long TTL.
func cacheControlFor(kind ArtifactKind) string {
	switch kind {
	case KindRenditionSegment:
		return "public, max-age=31536000, immutable"
	case KindRenditionPlaylist, KindMasterPlaylist:
		return "public, max-age=60"
	case KindPoster, KindSprite:
		return "public, max-age=86400"
	default:
		return "public, max-age=300"
	}
}
