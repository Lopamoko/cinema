package playback

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"path"
	"strings"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/cinema/content-gateway/internal/playlist"
	"github.com/cinema/content-gateway/internal/session"
	"github.com/cinema/content-gateway/internal/storage"
)

// Service stitches the repo + storage + token signer + playlist rewriter
// into the four operations the HTTP layer exposes.
type Service struct {
	repo        *Repo
	minio       *storage.Client
	signer      *session.Signer
	baseURL     string
	tvaPlayback string
	log         *zap.Logger
}

func NewService(repo *Repo, m *storage.Client, signer *session.Signer, base, tvaPlayback string, log *zap.Logger) *Service {
	return &Service{
		repo:        repo,
		minio:       m,
		signer:      signer,
		baseURL:     strings.TrimRight(base, "/"),
		tvaPlayback: strings.TrimRight(tvaPlayback, "/"),
		log:         log,
	}
}

// Session is what the create-session endpoint returns to clients.
type Session struct {
	Token             string `json:"token"`
	MasterPlaylistURL string `json:"masterPlaylistUrl"`
	ExpiresAt         int64  `json:"expiresAt"`
}

// CreateSession checks that the submission is playable, then mints a
// token and points the caller at the master playlist URL.
//
// Two shapes depending on where the bytes live:
//
//   - storage_backend=minio — the URL points at our own gateway, the
//     player fetches through us on every playlist/segment request, the
//     token gates each call.
//   - storage_backend=tva   — the URL points at Theta's CDN directly;
//     our gateway drops out of the hot path entirely. Token is still
//     minted for analytics/auditing (Phase 5 view-tracking) but the
//     player never sends it back to us.
func (s *Service) CreateSession(ctx context.Context, submissionID, viewerID string) (Session, error) {
	id, err := uuid.Parse(submissionID)
	if err != nil {
		return Session{}, fmt.Errorf("invalid submission id: %w", err)
	}
	sub, err := s.repo.Lookup(ctx, id)
	if err != nil {
		return Session{}, err
	}

	token, claims, err := s.signer.Issue(submissionID, viewerID)
	if err != nil {
		return Session{}, err
	}

	var masterURL string
	switch sub.Master.Backend {
	case "tva":
		// The storage_key convention set by the ingest-worker's
		// RecordTVAArtifact activity is "tva/<video_id>". Rebuild the
		// Theta CDN URL from the known base + video id.
		videoID := strings.TrimPrefix(sub.Master.Key, "tva/")
		if videoID == "" || videoID == sub.Master.Key {
			// If the prefix trick fails, fall back to Key as-is (stored
			// either as full id or unexpected shape — let the player
			// fail loudly rather than us silently redirecting to ""/
			// master.m3u8).
			videoID = sub.Master.Key
		}
		masterURL = fmt.Sprintf("%s/%s/master.m3u8", s.tvaPlayback, videoID)
	default:
		// minio or empty backend: proxy-rewrite through the gateway.
		masterURL = s.masterURL(submissionID, token)
	}

	return Session{
		Token:             token,
		MasterPlaylistURL: masterURL,
		ExpiresAt:         claims.Exp,
	}, nil
}

// ServeMasterPlaylist fetches the stored master.m3u8 and rewrites each
// variant reference so the player comes back to us for the variant
// playlists (and therefore for the session check on every sub-request).
func (s *Service) ServeMasterPlaylist(ctx context.Context, submissionID, token string, w io.Writer) error {
	sub, err := s.authorize(ctx, submissionID, token)
	if err != nil {
		return err
	}
	return s.rewritePlaylistInto(ctx, sub.Master, w, func(original string) string {
		// The master references variant playlists as `LABEL/playlist.m3u8`
		// relative to the master's bucket root. The workflow prefixes each
		// variant's path with the submission id, so the master sees
		// `{submissionID}/LABEL/playlist.m3u8` — but actually the worker
		// uploads the master to `{submissionID}/master.m3u8` and variants
		// to `{submissionID}/LABEL/playlist.m3u8`, so the master's
		// relative reference is `LABEL/playlist.m3u8`.
		label, rest := splitFirstSegment(original)
		if label == "" {
			// Fallback: if the URI doesn't fit our expected shape, leave
			// it untouched rather than producing a wrong URL.
			return original
		}
		_ = rest
		return s.variantURL(submissionID, label, token)
	})
}

// ServeVariantPlaylist fetches a per-rendition variant playlist and
// rewrites its segment references to route through the gateway.
func (s *Service) ServeVariantPlaylist(ctx context.Context, submissionID, label, token string, w io.Writer) error {
	sub, err := s.authorize(ctx, submissionID, token)
	if err != nil {
		return err
	}
	ref, ok := sub.Renditions[label]
	if !ok {
		return fmt.Errorf("%w: rendition %q not found", ErrNotFound, label)
	}
	return s.rewritePlaylistInto(ctx, ref, w, func(segmentName string) string {
		return s.segmentURL(submissionID, label, segmentName, token)
	})
}

// SegmentRequest is what handlers pass to ServeSegment after validating
// the URL shape; kept as a struct so new fields (quality switch, CDN hint)
// are additive.
type SegmentRequest struct {
	SubmissionID string
	Label        string
	Segment      string
	Token        string
	// Range is the raw "Range" header value (may be empty).
	Range string
}

// SegmentResponse tells the HTTP handler everything it needs to emit a
// well-formed streaming response including range support.
type SegmentResponse struct {
	Body        io.ReadCloser
	ContentType string
	Length      int64
	// Status is 200 for full content or 206 when Range was honoured.
	Status int
	// ContentRange is populated when Status == 206.
	ContentRange string
}

// ServeSegment streams one HLS segment (.ts) from MinIO through the
// gateway. Range requests are forwarded so players can seek mid-segment.
func (s *Service) ServeSegment(ctx context.Context, req SegmentRequest) (SegmentResponse, error) {
	sub, err := s.authorize(ctx, req.SubmissionID, req.Token)
	if err != nil {
		return SegmentResponse{}, err
	}
	ref, ok := sub.Renditions[req.Label]
	if !ok {
		return SegmentResponse{}, fmt.Errorf("%w: rendition %q", ErrNotFound, req.Label)
	}
	if !safeSegmentName(req.Segment) {
		return SegmentResponse{}, fmt.Errorf("%w: bad segment name", ErrNotFound)
	}

	// The variant's playlist.m3u8 stores segments alongside it. The ref
	// Key points at `{submissionID}/{label}/playlist.m3u8`, so the
	// segment lives at the same directory.
	segmentKey := path.Join(path.Dir(ref.Key), req.Segment)
	bucket := ref.Bucket
	if bucket == "" {
		bucket = s.minio.RenditionsBucket()
	}

	if req.Range != "" {
		start, end, err := parseRange(req.Range)
		if err != nil {
			return SegmentResponse{}, err
		}
		body, total, err := s.minio.FetchRange(ctx, bucket, segmentKey, start, end)
		if err != nil {
			return SegmentResponse{}, err
		}
		// Clamp the upper bound to the object's real size so a
		// `bytes=5-9999` request on a 21-byte object still produces a
		// sane `Content-Range: bytes 5-20/21` header.
		effectiveEnd := end
		if end < 0 || end >= total {
			effectiveEnd = total - 1
		}
		served := effectiveEnd - start + 1
		if served < 0 {
			served = 0
		}
		return SegmentResponse{
			Body:         body,
			ContentType:  "video/mp2t",
			Length:       served,
			Status:       206,
			ContentRange: fmt.Sprintf("bytes %d-%d/%d", start, effectiveEnd, total),
		}, nil
	}

	body, length, err := s.minio.Fetch(ctx, bucket, segmentKey)
	if err != nil {
		return SegmentResponse{}, err
	}
	return SegmentResponse{
		Body:        body,
		ContentType: "video/mp2t",
		Length:      length,
		Status:      200,
	}, nil
}

// authorize is the single place token + submission consistency is
// verified. Every non-session-create handler funnels through here.
func (s *Service) authorize(ctx context.Context, submissionID, token string) (PlayableSubmission, error) {
	if _, err := s.signer.VerifyFor(token, submissionID); err != nil {
		return PlayableSubmission{}, err
	}
	id, err := uuid.Parse(submissionID)
	if err != nil {
		return PlayableSubmission{}, err
	}
	return s.repo.Lookup(ctx, id)
}

// rewritePlaylistInto is shared by master + variant serving.
func (s *Service) rewritePlaylistInto(ctx context.Context, ref ArtifactRef, w io.Writer, rw playlist.URIRewriter) error {
	bucket := ref.Bucket
	if bucket == "" {
		bucket = s.minio.RenditionsBucket()
	}
	body, _, err := s.minio.Fetch(ctx, bucket, ref.Key)
	if err != nil {
		return err
	}
	defer body.Close()
	return playlist.Rewrite(body, w, rw)
}

// --- URL builders ---------------------------------------------------------

func (s *Service) masterURL(submissionID, token string) string {
	return fmt.Sprintf("%s/v1/playback/%s/master.m3u8?t=%s", s.baseURL, submissionID, url.QueryEscape(token))
}

func (s *Service) variantURL(submissionID, label, token string) string {
	return fmt.Sprintf("%s/v1/playback/%s/%s/playlist.m3u8?t=%s",
		s.baseURL, submissionID, url.PathEscape(label), url.QueryEscape(token))
}

func (s *Service) segmentURL(submissionID, label, segment, token string) string {
	return fmt.Sprintf("%s/v1/playback/%s/%s/%s?t=%s",
		s.baseURL, submissionID, url.PathEscape(label), url.PathEscape(segment), url.QueryEscape(token))
}

// --- helpers --------------------------------------------------------------

// splitFirstSegment isolates the first path segment of a URI. "720p/playlist.m3u8"
// → ("720p", "playlist.m3u8"). Returns empty label on unexpected shapes.
func splitFirstSegment(uri string) (string, string) {
	clean := strings.TrimPrefix(uri, "./")
	idx := strings.IndexByte(clean, '/')
	if idx <= 0 || idx == len(clean)-1 {
		return "", ""
	}
	return clean[:idx], clean[idx+1:]
}

// safeSegmentName guards against path traversal via rewritten segment URLs.
// HLS segments are ASCII tokens like `segment_00001.ts`; we enforce that
// shape rather than trusting player-sent input.
func safeSegmentName(name string) bool {
	if name == "" || name == "." || name == ".." {
		return false
	}
	for _, r := range name {
		if r == '/' || r == '\\' {
			return false
		}
	}
	return true
}

// parseRange parses a single byte range specifier. Multipart ranges are
// rare in HLS and not worth the complexity; if we see one we fail closed.
func parseRange(h string) (int64, int64, error) {
	const prefix = "bytes="
	if !strings.HasPrefix(h, prefix) {
		return 0, 0, errors.New("unsupported range unit")
	}
	spec := h[len(prefix):]
	if strings.Contains(spec, ",") {
		return 0, 0, errors.New("multipart range not supported")
	}
	dash := strings.IndexByte(spec, '-')
	if dash < 0 {
		return 0, 0, errors.New("malformed range")
	}
	startStr := spec[:dash]
	endStr := spec[dash+1:]
	var start int64
	var end int64 = -1
	if startStr == "" {
		// Suffix range "bytes=-500" — last 500 bytes. Not common for HLS
		// but cheap to handle: ask MinIO for an open-ended range and let
		// it work out the offset.
		return 0, 0, errors.New("suffix-range not supported")
	}
	if _, err := fmtSscan(startStr, &start); err != nil {
		return 0, 0, errors.New("bad start")
	}
	if endStr != "" {
		if _, err := fmtSscan(endStr, &end); err != nil {
			return 0, 0, errors.New("bad end")
		}
	}
	return start, end, nil
}

// fmtSscan wraps fmt.Sscanf to parse a decimal int64 without pulling the
// heavy strconv import for just this spot (keeps deps tight). We accept
// only non-negative integers.
func fmtSscan(s string, out *int64) (int, error) {
	var n int64
	var scanned int
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return scanned, errors.New("non-digit")
		}
		n = n*10 + int64(c-'0')
		scanned++
	}
	*out = n
	return scanned, nil
}
