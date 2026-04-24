// Package http wires chi-based HTTP handlers for catalog-api. The server
// is anonymous for reads (catalog is public browsing); write endpoints
// do not exist here — catalog changes flow only through the sync
// workflow.
package http

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/cinema/catalog-api/internal/catalog"
	"github.com/cinema/catalog-api/internal/config"
	"github.com/cinema/catalog-api/internal/search"
)

// Server owns the http.Server plus the refs it needs to serve requests.
// Kept as a single struct so main.go stays a six-line composition root.
type Server struct {
	cfg     config.HTTP
	log     *zap.Logger
	server  *http.Server
	repo    *catalog.Repo
	indexer *search.Indexer
}

func NewServer(cfg config.HTTP, log *zap.Logger, repo *catalog.Repo, indexer *search.Indexer) *Server {
	s := &Server{cfg: cfg, log: log, repo: repo, indexer: indexer}

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(requestLogger(log))

	r.Get("/healthz", s.healthz)
	r.Get("/readyz", s.readyz)

	r.Route("/v1/catalog", func(r chi.Router) {
		r.Get("/featured", s.featured)
		r.Get("/genres", s.genres)
		r.Get("/search", s.search)
		r.Get("/titles/{id}", s.detail)
	})

	s.server = &http.Server{
		Addr:         net.JoinHostPort("", strconv.Itoa(cfg.Port)),
		Handler:      r,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	}
	return s
}

func (s *Server) Start() error {
	s.log.Info("http server listening", zap.String("addr", s.server.Addr))
	if err := s.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("listen: %w", err)
	}
	return nil
}

func (s *Server) Shutdown(ctx context.Context) error {
	shutdownCtx, cancel := context.WithTimeout(ctx, s.cfg.ShutdownTimeout)
	defer cancel()
	return s.server.Shutdown(shutdownCtx)
}

// --- handlers ------------------------------------------------------------

func (s *Server) healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"time":   time.Now().UTC().Format(time.RFC3339Nano),
	})
}

func (s *Server) readyz(w http.ResponseWriter, r *http.Request) {
	meiliUp := s.indexer.Health(r.Context())
	status := "ready"
	code := http.StatusOK
	if !meiliUp {
		status = "degraded"
		code = http.StatusServiceUnavailable
	}
	writeJSON(w, code, map[string]any{
		"status":       status,
		"meilisearch":  meiliUp,
	})
}

// genres returns every genre present in the catalog with its title count,
// used to populate Home-page chips and Search facets. Sorted desc by
// count — the most useful filters float to the top without client-side
// re-sorting.
func (s *Server) genres(w http.ResponseWriter, r *http.Request) {
	limit := parseLimit(r.URL.Query().Get("limit"), 200, 500)
	gs, err := s.repo.Genres(r.Context(), limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", err.Error())
		return
	}
	items := make([]map[string]any, 0, len(gs))
	for _, g := range gs {
		items = append(items, map[string]any{
			"slug":       g.Slug,
			"label":      g.Label,
			"titleCount": g.TitleCount,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) featured(w http.ResponseWriter, r *http.Request) {
	kind := catalog.Kind(r.URL.Query().Get("kind"))
	limit := parseLimit(r.URL.Query().Get("limit"), 20, 100)

	titles, err := s.repo.Featured(r.Context(), kind, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items": titlesToResponse(titles),
	})
}

func (s *Server) search(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	filter := catalog.SearchFilter{
		Kind:   catalog.Kind(r.URL.Query().Get("kind")),
		Limit:  parseLimit(r.URL.Query().Get("limit"), 20, 100),
		Offset: parseOffset(r.URL.Query().Get("offset")),
	}
	if ys := r.URL.Query().Get("year"); ys != "" {
		if y, err := strconv.Atoi(ys); err == nil {
			filter.Year = &y
		}
	}
	for _, g := range r.URL.Query()["genre"] {
		filter.Genres = append(filter.Genres, g)
	}

	result, err := s.indexer.Search(r.Context(), q, filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "search_failed", err.Error())
		return
	}
	ids := make([]uuid.UUID, 0, len(result.IDs))
	for _, raw := range result.IDs {
		if id, err := uuid.Parse(raw); err == nil {
			ids = append(ids, id)
		}
	}
	titles, err := s.repo.ByIDs(r.Context(), ids)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "hydrate_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items":           titlesToResponse(titles),
		"estimatedTotal":  result.EstimatedTotal,
	})
}

func (s *Server) detail(w http.ResponseWriter, r *http.Request) {
	raw := chi.URLParam(r, "id")
	id, err := uuid.Parse(raw)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "id must be uuid")
		return
	}
	detail, err := s.repo.GetDetail(r.Context(), id)
	if errors.Is(err, catalog.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "title not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, detailToResponse(detail))
}

// --- response shapes -----------------------------------------------------

type titleResponse struct {
	ID              string   `json:"id"`
	Kind            string   `json:"kind"`
	Title           string   `json:"title"`
	TitleNative     string   `json:"titleNative,omitempty"`
	Synopsis        string   `json:"synopsis,omitempty"`
	PosterURL       string   `json:"posterUrl,omitempty"`
	BackdropURL     string   `json:"backdropUrl,omitempty"`
	ReleaseYear     *int     `json:"releaseYear,omitempty"`
	RuntimeMinutes  *int     `json:"runtimeMinutes,omitempty"`
	AverageRating   *float64 `json:"averageRating,omitempty"`
	PopularityScore float64  `json:"popularityScore"`
	Status          string   `json:"status,omitempty"`
	AgeRating       string   `json:"ageRating,omitempty"`
	EpisodeCount    *int     `json:"episodeCount,omitempty"`
	Genres          []string `json:"genres"`
}

type creditResponse struct {
	Name          string `json:"name"`
	PhotoURL      string `json:"photoUrl,omitempty"`
	Role          string `json:"role"`
	CharacterName string `json:"characterName,omitempty"`
}

type imageResponse struct {
	Kind string `json:"kind"`
	URL  string `json:"url"`
}

type detailResponse struct {
	titleResponse
	Credits []creditResponse `json:"credits"`
	Images  []imageResponse  `json:"images"`
}

func titleToResponse(t catalog.Title) titleResponse {
	return titleResponse{
		ID: t.ID, Kind: string(t.Kind), Title: t.Title,
		TitleNative: t.TitleNative, Synopsis: t.Synopsis,
		PosterURL: t.PosterURL, BackdropURL: t.BackdropURL,
		ReleaseYear: t.ReleaseYear, RuntimeMinutes: t.RuntimeMinutes,
		AverageRating: t.AverageRating, PopularityScore: t.PopularityScore,
		Status: string(t.Status), AgeRating: t.AgeRating,
		EpisodeCount: t.EpisodeCount,
		Genres:       nonNilStrings(t.Genres),
	}
}

func titlesToResponse(in []catalog.Title) []titleResponse {
	out := make([]titleResponse, 0, len(in))
	for _, t := range in {
		out = append(out, titleToResponse(t))
	}
	return out
}

func detailToResponse(d catalog.TitleDetail) detailResponse {
	credits := make([]creditResponse, 0, len(d.People))
	for _, p := range d.People {
		credits = append(credits, creditResponse{
			Name: p.Name, PhotoURL: p.PhotoURL,
			Role: string(p.Role), CharacterName: p.CharacterName,
		})
	}
	images := make([]imageResponse, 0, len(d.Images))
	for _, img := range d.Images {
		images = append(images, imageResponse{Kind: img.Kind, URL: img.URL})
	}
	return detailResponse{
		titleResponse: titleToResponse(d.Title),
		Credits:       credits,
		Images:        images,
	}
}

func nonNilStrings(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// --- helpers -------------------------------------------------------------

func parseLimit(raw string, def, max int) int {
	if raw == "" {
		return def
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return def
	}
	if n > max {
		return max
	}
	return n
}

func parseOffset(raw string) int {
	if raw == "" {
		return 0
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 {
		return 0
	}
	return n
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	// Catalog responses are public, cache-friendly.
	w.Header().Set("Cache-Control", "public, max-age=60")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

type errorBody struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, errorBody{Error: code, Message: msg})
}
