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
	"go.uber.org/zap"

	"github.com/cinema/content-gateway/internal/config"
)

// APIRegistrar attaches service-specific routes under /v1.
type APIRegistrar func(chi.Router)

type Server struct {
	cfg    config.HTTP
	log    *zap.Logger
	server *http.Server
}

func NewServer(cfg config.HTTP, log *zap.Logger, registerAPI APIRegistrar) *Server {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(requestLogger(log))
	// Do NOT apply a short global timeout — segment downloads for slow
	// clients can legitimately take minutes. Per-route timeouts would go
	// on the session-create/playlist paths; segments stay open.
	r.Get("/healthz", healthHandler)
	r.Get("/readyz", readyHandler)

	if registerAPI != nil {
		r.Route("/v1", func(r chi.Router) {
			registerAPI(r)
		})
	}

	return &Server{
		cfg: cfg,
		log: log,
		server: &http.Server{
			Addr:         net.JoinHostPort("", strconv.Itoa(cfg.Port)),
			Handler:      r,
			ReadTimeout:  cfg.ReadTimeout,
			WriteTimeout: cfg.WriteTimeout,
			IdleTimeout:  cfg.IdleTimeout,
		},
	}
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

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"time":   time.Now().UTC().Format(time.RFC3339Nano),
	})
}

func readyHandler(w http.ResponseWriter, _ *http.Request) {
	// TODO: ping Postgres + MinIO when wired in (low risk omission for
	// Phase 4a — both are exercised on the hot path and failures surface
	// via logs + downstream monitoring).
	writeJSON(w, http.StatusOK, map[string]any{"status": "ready"})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
