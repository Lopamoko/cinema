package activities

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"github.com/cinema/ingest-worker/internal/delivery"
)

// MasterPlaylistActivities builds and publishes the top-level HLS master
// playlist that references every rendition variant.
type MasterPlaylistActivities struct {
	Pool      *pgxpool.Pool
	Publisher delivery.Publisher
	Log       *zap.Logger
	TempDir   string
}

type MasterPlaylistInput struct {
	Renditions []RenditionResult
}

type MasterPlaylistResult struct {
	MasterPlaylistURL string
	Bucket            string
	Key               string
}

// GenerateMasterPlaylist writes a standards-compliant master playlist that
// lists every successfully-produced variant with a BANDWIDTH attribute.
// Player auto-selects the appropriate variant based on available throughput.
//
// The playlist file is tiny; we construct it in memory, write it to a
// scratch path, and publish via the delivery publisher so the URL layout
// matches the variant playlists.
func (m *MasterPlaylistActivities) GenerateMasterPlaylist(
	ctx context.Context, submissionID string, in MasterPlaylistInput,
) (MasterPlaylistResult, error) {
	id, err := uuid.Parse(submissionID)
	if err != nil {
		return MasterPlaylistResult{}, fmt.Errorf("bad submissionID: %w", err)
	}
	if len(in.Renditions) == 0 {
		return MasterPlaylistResult{}, fmt.Errorf("no renditions to publish")
	}

	body := buildMasterPlaylist(in.Renditions)

	base := m.TempDir
	if base == "" {
		base = os.TempDir()
	}
	localPath := filepath.Join(base, fmt.Sprintf("master-%s-%d.m3u8", submissionID, time.Now().UnixNano()))
	if err := os.WriteFile(localPath, []byte(body), 0o644); err != nil {
		return MasterPlaylistResult{}, fmt.Errorf("write master m3u8: %w", err)
	}
	defer func() { _ = os.Remove(localPath) }()

	pf, err := m.Publisher.PublishFile(ctx, submissionID, "master.m3u8", localPath, delivery.KindMasterPlaylist)
	if err != nil {
		return MasterPlaylistResult{}, fmt.Errorf("publish master: %w", err)
	}

	if err := upsertArtifact(ctx, m.Pool, id, artifactRow{
		Type:           "master_playlist",
		StorageBackend: m.Publisher.Backend(),
		StorageKey:     pf.Bucket + "/" + pf.Key,
		Bytes:          pf.Bytes,
		ContentType:    pf.ContentType,
		Metadata: map[string]any{
			"renditions":     renditionLabels(in.Renditions),
			"public_url":     pf.PublicURL,
		},
	}); err != nil {
		return MasterPlaylistResult{}, err
	}

	m.Log.Info("master playlist published",
		zap.String("submission_id", submissionID),
		zap.Int("variants", len(in.Renditions)),
	)
	return MasterPlaylistResult{
		MasterPlaylistURL: pf.PublicURL,
		Bucket:            pf.Bucket,
		Key:               pf.Key,
	}, nil
}

// buildMasterPlaylist produces a deterministic string for unit testing.
// Reference: https://datatracker.ietf.org/doc/html/rfc8216
func buildMasterPlaylist(rs []RenditionResult) string {
	var b strings.Builder
	b.WriteString("#EXTM3U\n")
	b.WriteString("#EXT-X-VERSION:6\n")
	for _, r := range rs {
		fmt.Fprintf(&b, "#EXT-X-STREAM-INF:BANDWIDTH=%d,NAME=\"%s\"\n",
			r.AverageBandwidth, r.Label)
		// The per-variant playlist lives at ./{label}/playlist.m3u8 relative
		// to the master file in the same bucket root.
		fmt.Fprintf(&b, "%s/playlist.m3u8\n", r.Label)
	}
	return b.String()
}

func renditionLabels(in []RenditionResult) []string {
	out := make([]string, 0, len(in))
	for _, r := range in {
		out = append(out, r.Label)
	}
	return out
}
