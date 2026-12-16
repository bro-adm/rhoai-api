// Package api wires up the HTTP API server.
package api

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// Server is the API server. It owns the chi router; route groups are
// mounted on it by the various routers.
type Server struct {
	router *chi.Mux
	http   *http.Server
}

// NewServer creates a Server with the base middleware stack applied.
func NewServer() *Server {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	// RealIP trusts X-Forwarded-For/X-Real-IP blindly: only correct when
	// the server sits behind a trusted load balancer or reverse proxy.
	// Drop it if the server is ever exposed directly to clients.
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))

	// TODO: mount routers here.

	return &Server{
		router: r,
		http: &http.Server{
			Addr:              ":8080",
			Handler:           r,
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       15 * time.Second,
			IdleTimeout:       60 * time.Second,
		},
	}
}

// Router exposes the underlying chi router so routers can mount their
// routes on it.
func (s *Server) Router() chi.Router {
	return s.router
}

// Start serves the API until ctx is cancelled or a ListenAndServe error
// occurs, then shuts down gracefully.
func (s *Server) Start(ctx context.Context) error {
	errCh := make(chan error, 1)

	go func() {
		log.Printf("API server listening on %s", s.http.Addr)
		if err := s.http.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case <-ctx.Done():
	case err := <-errCh:
		return err
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	return s.http.Shutdown(shutdownCtx)
}
