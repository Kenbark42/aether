// Package analysis implements telemetry analysis and pattern detection
package analysis

import (
	"context"
	"time"

	"github.com/Kenbark42/aether/internal/config"
	"github.com/Kenbark42/aether/internal/inference"
	"github.com/Kenbark42/aether/internal/telemetry"
	"github.com/rs/zerolog/log"
)

// Result represents an analysis result
type Result struct {
	Timestamp   time.Time              `json:"timestamp"`
	Type        string                 `json:"type"`
	Severity    string                 `json:"severity"`
	Description string                 `json:"description"`
	Data        map[string]interface{} `json:"data"`
}

// Engine performs telemetry analysis
type Engine struct {
	config config.DaemonConfig
}

// NewEngine creates a new analysis engine
func NewEngine(cfg config.DaemonConfig) *Engine {
	return &Engine{
		config: cfg,
	}
}

// Run starts the analysis engine
func (e *Engine) Run(ctx context.Context, events <-chan *telemetry.Event, results chan<- *Result, inferenceReq chan<- *inference.Request) {
	log.Info().Msg("Starting analysis engine")

	// Process incoming telemetry events
	for {
		select {
		case <-ctx.Done():
			log.Info().Msg("Stopping analysis engine")
			return

		case event := <-events:
			if event == nil {
				continue
			}

			// Analyze the event
			e.analyzeEvent(event, results, inferenceReq)
		}
	}
}

// analyzeEvent analyzes a single telemetry event
func (e *Engine) analyzeEvent(event *telemetry.Event, results chan<- *Result, inferenceReq chan<- *inference.Request) {
	// Basic analysis based on event type
	switch event.Type {
	case "process":
		e.analyzeProcessEvent(event, results)
	case "memory":
		e.analyzeMemoryEvent(event, results)
	default:
		// Unknown event type
	}

	// TODO: Implement pattern detection
	// TODO: Implement anomaly detection
	// TODO: Build context for AI inference
}

// analyzeProcessEvent analyzes process events
func (e *Engine) analyzeProcessEvent(event *telemetry.Event, results chan<- *Result) {
	// Extract process info
	eventType, _ := event.Data["event_type"].(string)
	pid, _ := event.Data["pid"].(string)
	comm, _ := event.Data["comm"].(string)

	// Check for suspicious processes
	if eventType == "EXEC" && isSuspiciousProcess(comm) {
		result := &Result{
			Timestamp:   event.Timestamp,
			Type:        "suspicious_process",
			Severity:    "medium",
			Description: "Potentially suspicious process detected",
			Data: map[string]interface{}{
				"pid":     pid,
				"command": comm,
			},
		}

		select {
		case results <- result:
		default:
			log.Warn().Msg("Analysis results channel full")
		}
	}
}

// analyzeMemoryEvent analyzes memory events
func (e *Engine) analyzeMemoryEvent(event *telemetry.Event, results chan<- *Result) {
	// Check memory pressure
	memTotal, _ := event.Data["MemTotal"].(float64)
	memAvailable, _ := event.Data["MemAvailable"].(float64)

	if memTotal > 0 && memAvailable/memTotal < 0.1 {
		result := &Result{
			Timestamp:   event.Timestamp,
			Type:        "memory_pressure",
			Severity:    "high",
			Description: "System under memory pressure",
			Data: map[string]interface{}{
				"available_percent": (memAvailable / memTotal) * 100,
			},
		}

		select {
		case results <- result:
		default:
			log.Warn().Msg("Analysis results channel full")
		}
	}
}

// isSuspiciousProcess checks if a process name is suspicious
func isSuspiciousProcess(comm string) bool {
	// Simple heuristics for demo
	suspicious := []string{
		"cryptominer",
		"ransomware",
		"backdoor",
	}

	for _, s := range suspicious {
		if comm == s {
			return true
		}
	}
	return false
}