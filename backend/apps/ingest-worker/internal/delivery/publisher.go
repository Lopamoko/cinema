// Package delivery abstracts the publication of HLS renditions and
// thumbnails. The MinIO implementation is used in dev and as the default
// production fallback; the Theta implementation is a stub until we have
// production credentials (see ADR-0005).
package delivery

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
)

// ArtifactKind classifies what we are publishing. The publisher uses it to
// pick bucket, cache-control, and in future Theta vs other backends.
type ArtifactKind string

const (
	KindRenditionSegment ArtifactKind = "rendition.segment"  // .ts or .m4s segment
	KindRenditionPlaylist ArtifactKind = "rendition.playlist" // per-quality .m3u8
	KindMasterPlaylist    ArtifactKind = "master.playlist"    // top-level .m3u8
	KindPoster            ArtifactKind = "thumbnail.poster"
	KindSprite            ArtifactKind = "thumbnail.sprite"
)

// PublishedFile is the result of a single Put.
type PublishedFile struct {
	Bucket     string
	Key        string
	PublicURL  string // ready-to-use URL for players / UI
	Bytes      int64
	ContentType string
}

// Publisher is the backend-agnostic upload interface. Per-rendition or
// per-file granularity — the workflow decides.
type Publisher interface {
	// PublishFile uploads a single local file under a logical path rooted
	// at the submission. Concrete implementations choose the target
	// bucket and URL layout based on ArtifactKind.
	PublishFile(ctx context.Context, submissionID string, logicalPath string, localPath string, kind ArtifactKind) (PublishedFile, error)

	// Backend returns a short label recorded on submission_artifacts rows
	// so downstream consumers (playback gateway, admin UI) know where the
	// object actually lives.
	Backend() string
}

// ContentTypeFor maps an extension to the canonical content-type used by
// HLS players. Exported so both publishers and activity code agree.
func ContentTypeFor(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".m3u8":
		return "application/vnd.apple.mpegurl"
	case ".ts":
		return "video/mp2t"
	case ".m4s":
		return "video/iso.segment"
	case ".mp4":
		return "video/mp4"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".webp":
		return "image/webp"
	case ".vtt":
		return "text/vtt"
	default:
		return "application/octet-stream"
	}
}

// keyFor is a shared path helper: renditions/{submissionID}/{logicalPath}.
func keyFor(submissionID, logicalPath string) string {
	return fmt.Sprintf("%s/%s", submissionID, strings.TrimLeft(logicalPath, "/"))
}
