// Package api implements the gRPC/REST API server
package api

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/Kenbark42/aether/internal/config"
	"github.com/rs/zerolog/log"
)

// Server implements the API server
type Server struct {
	config config.APIConfig
	daemon daemonInterface
}

// daemonInterface defines methods needed from daemon
type daemonInterface interface {
	GetStatus() interface{}
}

// NewServer creates a new API server
func NewServer(cfg config.APIConfig, daemon daemonInterface) *Server {
	return &Server{
		config: cfg,
		daemon: daemon,
	}
}

// Run starts the API server
func (s *Server) Run(ctx context.Context) error {
	mux := http.NewServeMux()
	
	// Register handlers
	mux.HandleFunc("/api/v1/status", s.handleStatus)
	mux.HandleFunc("/api/v1/health", s.handleHealth)

	srv := &http.Server{
		Addr:    s.config.ListenAddr,
		Handler: mux,
	}

	// Start server in background
	go func() {
		log.Info().Str("addr", s.config.ListenAddr).Msg("Starting API server")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error().Err(err).Msg("API server failed")
		}
	}()

	// Wait for shutdown
	<-ctx.Done()
	
	// Graceful shutdown
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5)
	defer cancel()
	
	return srv.Shutdown(shutdownCtx)
}

// handleStatus returns daemon status
func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	status := s.daemon.GetStatus()
	
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(status); err != nil {
		log.Error().Err(err).Msg("Failed to encode status")
		http.Error(w, "Internal error", http.StatusInternalServerError)
	}
}

// handleHealth returns health check
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"ok"}`))
}