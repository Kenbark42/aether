// Package api implements the gRPC/REST API server
package api

import (
	"context"
	"encoding/json"
	"io/ioutil"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Kenbark42/aether/internal/config"
	"github.com/rs/zerolog/log"
)

// Server implements the API server
type Server struct {
	config config.APIConfig
	daemon daemonInterface
	
	// Metrics tracking
	mu sync.RWMutex
	metrics struct {
		eventsProcessed int64
		aiRequests      int64
		aiDecisions     int64
		lastAIRequest   time.Time
		memoryHistory   []float64
		responseHistory []float64
		decisionHistory []map[string]interface{}
		currentMemory  float64
		currentDecision string
		aiInteractions  []map[string]interface{} // Detailed AI interactions
	}
	startTime time.Time
}

// daemonInterface defines methods needed from daemon
type daemonInterface interface {
	GetStatus() interface{}
	GetMetrics() map[string]interface{}
	UpdateSettings(map[string]interface{}) error
}

// NewServer creates a new API server
func NewServer(cfg config.APIConfig, daemon daemonInterface) *Server {
	s := &Server{
		config:    cfg,
		daemon:    daemon,
		startTime: time.Now(),
	}
	s.metrics.decisionHistory = make([]map[string]interface{}, 0)
	s.metrics.memoryHistory = make([]float64, 0)
	s.metrics.responseHistory = make([]float64, 0)
	s.metrics.currentDecision = "maintain"
	return s
}

// Run starts the API server
func (s *Server) Run(ctx context.Context) error {
	mux := http.NewServeMux()
	
	// Add CORS middleware
	handler := s.corsMiddleware(mux)
	
	// Register handlers
	mux.HandleFunc("/api/v1/status", s.handleStatus)
	mux.HandleFunc("/api/v1/health", s.handleHealth)
	mux.HandleFunc("/api/v1/metrics", s.handleMetrics)
	mux.HandleFunc("/api/v1/settings", s.handleSettings)
	mux.HandleFunc("/api/v1/ai/stats", s.handleAIStats)
	mux.HandleFunc("/api/v1/ai/interactions", s.handleAIInteractions)
	mux.HandleFunc("/api/v1/system", s.handleSystemMetrics)

	srv := &http.Server{
		Addr:    s.config.ListenAddr,
		Handler: handler,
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
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	return srv.Shutdown(shutdownCtx)
}

// handleStatus returns daemon status
func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get base status from daemon
	baseStatus := s.daemon.GetStatus()
	
	// Enhance with metrics
	s.mu.RLock()
	status := map[string]interface{}{
		"state": "running",
		"uptime": time.Since(s.startTime).Seconds(),
		"components": baseStatus,
		"telemetry": map[string]interface{}{
			"memory_used_percent": s.metrics.currentMemory,
			"events_processed":    s.metrics.eventsProcessed,
			"active_programs":     1, // eBPF programs running
		},
		"ai": map[string]interface{}{
			"total_requests":       s.metrics.aiRequests,
			"total_decisions":      s.metrics.aiDecisions,
			"requests_per_hour":    s.calculateRequestRate(),
			"last_analysis":        s.metrics.lastAIRequest,
			"current_recommendation": s.metrics.currentDecision,
		},
		"recent_events": s.getRecentEvents(),
	}
	s.mu.RUnlock()
	
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(status); err != nil {
		log.Error().Err(err).Msg("Failed to encode status")
		http.Error(w, "Internal error", http.StatusInternalServerError)
	}
}

// calculateRequestRate calculates requests per hour
func (s *Server) calculateRequestRate() float64 {
	uptime := time.Since(s.startTime).Hours()
	if uptime < 0.001 {
		return 0
	}
	return float64(s.metrics.aiRequests) / uptime
}

// getRecentEvents returns recent events
func (s *Server) getRecentEvents() []string {
	events := make([]string, 0, 5)
	for i := len(s.metrics.decisionHistory) - 1; i >= 0 && len(events) < 5; i-- {
		if desc, ok := s.metrics.decisionHistory[i]["description"].(string); ok {
			events = append(events, desc)
		}
	}
	return events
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

// corsMiddleware adds CORS headers
func (s *Server) corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		
		next.ServeHTTP(w, r)
	})
}

// handleMetrics returns telemetry metrics
func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	s.mu.RLock()
	metrics := map[string]interface{}{
		"response_times": s.metrics.responseHistory,
		"memory_history": s.metrics.memoryHistory,
	}
	s.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(metrics)
}

// handleSettings updates daemon settings
func (s *Server) handleSettings(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var settings map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&settings); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	if err := s.daemon.UpdateSettings(settings); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"ok"}`))
}

// handleAIStats returns AI statistics
func (s *Server) handleAIStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	s.mu.RLock()
	stats := map[string]interface{}{
		"total_requests":    s.metrics.aiRequests,
		"total_decisions":   s.metrics.aiDecisions,
		"successful":        s.metrics.aiDecisions,
		"failed":           s.metrics.aiRequests - s.metrics.aiDecisions,
		"avg_response_time": s.getAvgResponseTime(),
		"last_request_time": s.metrics.lastAIRequest,
		"decision_history":  s.metrics.decisionHistory,
	}
	s.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

// getAvgResponseTime calculates average response time
func (s *Server) getAvgResponseTime() float64 {
	if len(s.metrics.responseHistory) == 0 {
		return 0
	}
	var sum float64
	for _, t := range s.metrics.responseHistory {
		sum += t
	}
	return sum / float64(len(s.metrics.responseHistory))
}

// UpdateMetrics updates server metrics (called by daemon)
func (s *Server) UpdateMetrics(eventType string, data map[string]interface{}) {
	s.mu.Lock()
	defer s.mu.Unlock()

	switch eventType {
	case "memory":
		if memPercent, ok := data["MemUsedPercent"].(float64); ok {
			s.metrics.currentMemory = memPercent
			s.metrics.memoryHistory = append(s.metrics.memoryHistory, memPercent)
			if len(s.metrics.memoryHistory) > 100 {
				s.metrics.memoryHistory = s.metrics.memoryHistory[1:]
			}
		}
	case "ai_request":
		s.metrics.aiRequests++
		s.metrics.lastAIRequest = time.Now()
	case "ai_response":
		s.metrics.aiDecisions++
		if responseTime, ok := data["response_time"].(float64); ok {
			s.metrics.responseHistory = append(s.metrics.responseHistory, responseTime)
			if len(s.metrics.responseHistory) > 20 {
				s.metrics.responseHistory = s.metrics.responseHistory[1:]
			}
		}
		if decision, ok := data["decision"].(string); ok {
			s.metrics.currentDecision = decision
		}
		s.metrics.decisionHistory = append(s.metrics.decisionHistory, data)
		if len(s.metrics.decisionHistory) > 50 {
			s.metrics.decisionHistory = s.metrics.decisionHistory[1:]
		}
	case "ai_interaction":
		// Store detailed AI interaction
		s.metrics.aiInteractions = append(s.metrics.aiInteractions, data)
		if len(s.metrics.aiInteractions) > 100 {
			s.metrics.aiInteractions = s.metrics.aiInteractions[1:]
		}
	case "event":
		s.metrics.eventsProcessed++
	}
}

// handleAIInteractions returns detailed AI interaction history
func (s *Server) handleAIInteractions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	s.mu.RLock()
	interactions := make([]map[string]interface{}, len(s.metrics.aiInteractions))
	copy(interactions, s.metrics.aiInteractions)
	s.mu.RUnlock()

	response := map[string]interface{}{
		"interactions": interactions,
		"count":        len(interactions),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// handleSystemMetrics returns detailed system metrics
func (s *Server) handleSystemMetrics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	// Get comprehensive metrics from daemon
	daemonMetrics := s.daemon.GetMetrics()
	systemMetrics := daemonMetrics["system_metrics"]
	
	// Fallback to basic metrics if comprehensive not available
	if systemMetrics == nil {
		// Read current memory info
		memInfo := s.readCurrentMemInfo()
		
		// Get CPU info
		cpuInfo := s.readCPUInfo()
		
		s.mu.RLock()
		metrics := map[string]interface{}{
			"memory": map[string]interface{}{
				"current_percent": s.metrics.currentMemory,
				"history":        s.metrics.memoryHistory,
				"details":        memInfo,
			},
			"cpu": cpuInfo,
			"events": map[string]interface{}{
				"total_processed": s.metrics.eventsProcessed,
				"per_minute":      float64(s.metrics.eventsProcessed) / time.Since(s.startTime).Minutes(),
			},
			"uptime": time.Since(s.startTime).Seconds(),
		}
		s.mu.RUnlock()
		
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(metrics)
		return
	}
	
	// Return comprehensive system metrics
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(systemMetrics)
}

// readCurrentMemInfo reads current memory information
func (s *Server) readCurrentMemInfo() map[string]interface{} {
	content, err := ioutil.ReadFile("/proc/meminfo")
	if err != nil {
		return map[string]interface{}{"error": err.Error()}
	}
	
	info := make(map[string]interface{})
	lines := strings.Split(string(content), "\n")
	for _, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) >= 2 {
			key := strings.TrimSuffix(parts[0], ":")
			val, _ := strconv.ParseInt(parts[1], 10, 64)
			if len(parts) >= 3 && parts[2] == "kB" {
				info[key+"_MB"] = val / 1024
			} else {
				info[key] = val
			}
		}
	}
	return info
}

// readCPUInfo reads current CPU information
func (s *Server) readCPUInfo() map[string]interface{} {
	content, err := ioutil.ReadFile("/proc/stat")
	if err != nil {
		return map[string]interface{}{"error": err.Error()}
	}
	
	info := make(map[string]interface{})
	lines := strings.Split(string(content), "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "cpu ") {
			fields := strings.Fields(line)
			if len(fields) >= 5 {
				user, _ := strconv.ParseInt(fields[1], 10, 64)
				nice, _ := strconv.ParseInt(fields[2], 10, 64)
				system, _ := strconv.ParseInt(fields[3], 10, 64)
				idle, _ := strconv.ParseInt(fields[4], 10, 64)
				
				total := user + nice + system + idle
				if total > 0 {
					info["usage_percent"] = float64(user+nice+system) / float64(total) * 100
				}
				info["user"] = user
				info["system"] = system
				info["idle"] = idle
			}
			break
		}
	}
	return info
}