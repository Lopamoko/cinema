package playback

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/cinema/content-gateway/internal/session"
)

// Handler exposes the playback routes. Routes intentionally allow
// anonymous access — entitlement is submission.status == 'published', not
// a per-request auth check. Paid/gated content plugs into CreateSession
// by passing a viewer id the signer encodes into the token.
type Handler struct {
	service *Service
}

func NewHandler(s *Service) *Handler { return &Handler{service: s} }

func (h *Handler) Mount(r chi.Router) {
	r.Post("/sessions", h.createSession)
	r.Get("/{submissionID}/master.m3u8", h.master)
	r.Get("/{submissionID}/{label}/playlist.m3u8", h.variant)
	r.Get("/{submissionID}/{label}/{segment}", h.segment)
}

type createSessionReq struct {
	SubmissionID string `json:"submissionId"`
	ViewerID     string `json:"viewerId,omitempty"`
}

func (h *Handler) createSession(w http.ResponseWriter, r *http.Request) {
	var req createSessionReq
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	if req.SubmissionID == "" {
		writeError(w, http.StatusBadRequest, "invalid_input", "submissionId required")
		return
	}
	s, err := h.service.CreateSession(r.Context(), req.SubmissionID, req.ViewerID)
	if err != nil {
		mapServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, s)
}

func (h *Handler) master(w http.ResponseWriter, r *http.Request) {
	subID := chi.URLParam(r, "submissionID")
	token := r.URL.Query().Get("t")

	// Build into a buffer so we can set Content-Length — players tolerate
	// chunked m3u8 but some edge proxies strip incomplete streams on
	// disconnect, so a correct Content-Length is worth the extra copy.
	var buf bytes.Buffer
	if err := h.service.ServeMasterPlaylist(r.Context(), subID, token, &buf); err != nil {
		mapServiceError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Length", strconv.Itoa(buf.Len()))
	_, _ = w.Write(buf.Bytes())
}

func (h *Handler) variant(w http.ResponseWriter, r *http.Request) {
	subID := chi.URLParam(r, "submissionID")
	label := chi.URLParam(r, "label")
	token := r.URL.Query().Get("t")

	var buf bytes.Buffer
	if err := h.service.ServeVariantPlaylist(r.Context(), subID, label, token, &buf); err != nil {
		mapServiceError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Length", strconv.Itoa(buf.Len()))
	_, _ = w.Write(buf.Bytes())
}

func (h *Handler) segment(w http.ResponseWriter, r *http.Request) {
	req := SegmentRequest{
		SubmissionID: chi.URLParam(r, "submissionID"),
		Label:        chi.URLParam(r, "label"),
		Segment:      chi.URLParam(r, "segment"),
		Token:        r.URL.Query().Get("t"),
		Range:        r.Header.Get("Range"),
	}
	resp, err := h.service.ServeSegment(r.Context(), req)
	if err != nil {
		mapServiceError(w, err)
		return
	}
	defer resp.Body.Close()

	w.Header().Set("Content-Type", resp.ContentType)
	w.Header().Set("Accept-Ranges", "bytes")
	// Segments are content-addressed by filename, safe to cache long.
	// Short TTL here because the session itself expires; the player will
	// reacquire the URL after TTL anyway.
	w.Header().Set("Cache-Control", "private, max-age=3600")
	if resp.Length > 0 {
		w.Header().Set("Content-Length", strconv.FormatInt(resp.Length, 10))
	}
	if resp.ContentRange != "" {
		w.Header().Set("Content-Range", resp.ContentRange)
	}
	w.WriteHeader(resp.Status)
	_, _ = io.Copy(w, resp.Body)
}

// --- error mapping --------------------------------------------------------

func mapServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", err.Error())
	case errors.Is(err, ErrNotPlayable):
		writeError(w, http.StatusConflict, "not_playable", err.Error())
	case errors.Is(err, ErrNoMaster):
		writeError(w, http.StatusInternalServerError, "no_master", err.Error())
	case errors.Is(err, session.ErrExpired):
		writeError(w, http.StatusUnauthorized, "session_expired", err.Error())
	case errors.Is(err, session.ErrBadSig), errors.Is(err, session.ErrMalformed), errors.Is(err, session.ErrMismatch):
		writeError(w, http.StatusUnauthorized, "invalid_token", err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "internal", err.Error())
	}
}

type errorBody struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorBody{Error: code, Message: message})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
