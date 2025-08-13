// Package analysis implements telemetry analysis and pattern detection
package analysis

import (
	"context"
	"fmt"
	"strings"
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
	lastAIAnalysis time.Time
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
	log.Debug().Str("type", event.Type).Interface("data", event.Data).Msg("Analyzing event")
	
	// Basic analysis based on event type
	if strings.HasPrefix(event.Type, "process") {
		e.analyzeProcessEvent(event, results)
	} else if event.Type == "memory" {
		e.analyzeMemoryEvent(event, results, inferenceReq)
	} else if event.Type == "system_metrics" {
		e.analyzeSystemMetrics(event, results, inferenceReq)
	} else {
		// Unknown event type
		log.Debug().Str("type", event.Type).Msg("Unknown event type")
	}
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
func (e *Engine) analyzeMemoryEvent(event *telemetry.Event, results chan<- *Result, inferenceReq chan<- *inference.Request) {
	// Check memory pressure - handle both int64 and float64
	var memTotal, memAvailable float64
	
	switch v := event.Data["MemTotal"].(type) {
	case float64:
		memTotal = v
	case int64:
		memTotal = float64(v)
	}
	
	switch v := event.Data["MemAvailable"].(type) {
	case float64:
		memAvailable = v
	case int64:
		memAvailable = float64(v)
	}
	
	usedPercent, _ := event.Data["MemUsedPercent"].(float64)
	
	// Log memory stats
	if memTotal > 0 {
		log.Debug().
			Float64("total_mb", memTotal/(1024*1024)).
			Float64("available_mb", memAvailable/(1024*1024)).
			Float64("used_percent", usedPercent).
			Msg("Memory stats")
	}

	// Check for memory usage threshold
	if usedPercent > 70 {
		result := &Result{
			Timestamp:   event.Timestamp,
			Type:        "memory_pressure",
			Severity:    "high",
			Description: "System under memory pressure",
			Data: map[string]interface{}{
				"used_percent": usedPercent,
				"available_mb": memAvailable / (1024 * 1024),
			},
		}

		select {
		case results <- result:
			log.Debug().Float64("used_percent", usedPercent).Msg("Memory pressure detected")
		default:
			log.Warn().Msg("Analysis results channel full")
		}
		
		// Send to AI for analysis
		req := &inference.Request{
			Context: "memory_analysis",
			Query:   "System memory usage is high. Should we take action?",
			Data:    event.Data,
		}
		
		select {
		case inferenceReq <- req:
			log.Debug().Msg("Sent memory analysis to inference engine")
		default:
			log.Warn().Msg("Inference request channel full")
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

// analyzeSystemMetrics performs holistic system analysis
func (e *Engine) analyzeSystemMetrics(event *telemetry.Event, results chan<- *Result, inferenceReq chan<- *inference.Request) {
	data := event.Data

	// Extract metrics safely
	var cpuUsage, memUsage, diskIO, loadAvg1 float64
	var zombieCount int
	
	if cpu, ok := data["cpu"].(map[string]interface{}); ok {
		cpuUsage, _ = cpu["usage_percent"].(float64)
		if load, ok := cpu["load_average"].([3]float64); ok {
			loadAvg1 = load[0]
		}
	}
	
	if mem, ok := data["memory"].(map[string]interface{}); ok {
		memUsage, _ = mem["MemUsedPercent"].(float64)
	}
	
	// Network metrics not used in threshold checks for now
	// Could add network error rate checks here
	
	if disk, ok := data["disk"].(map[string]interface{}); ok {
		diskIO, _ = disk["io_utilization_percent"].(float64)
	}
	
	if proc, ok := data["processes"].(map[string]interface{}); ok {
		zombieCount, _ = proc["zombie_count"].(int)
	}

	// Determine system health
	var issues []string
	severity := "normal"
	needsAIAnalysis := false

	// Check CPU
	if cpuUsage > 90 {
		issues = append(issues, fmt.Sprintf("High CPU usage: %.1f%%", cpuUsage))
		severity = "critical"
		needsAIAnalysis = true
	} else if cpuUsage > 70 {
		issues = append(issues, fmt.Sprintf("Elevated CPU usage: %.1f%%", cpuUsage))
		severity = "warning"
	}

	// Check load average
	if loadAvg1 > 8.0 { // Assuming 4 cores * 2
		issues = append(issues, fmt.Sprintf("High load average: %.2f", loadAvg1))
		severity = "critical"
		needsAIAnalysis = true
	}

	// Check memory
	if memUsage > 90 {
		issues = append(issues, fmt.Sprintf("Critical memory usage: %.1f%%", memUsage))
		severity = "critical"
		needsAIAnalysis = true
	} else if memUsage > 70 {
		issues = append(issues, fmt.Sprintf("High memory usage: %.1f%%", memUsage))
		needsAIAnalysis = true
		severity = "warning"
	}

	// Check disk I/O
	if diskIO > 90 {
		issues = append(issues, fmt.Sprintf("High disk I/O: %.1f%%", diskIO))
		severity = "warning"
	}

	// Check zombie processes
	if zombieCount > 10 {
		issues = append(issues, fmt.Sprintf("High zombie process count: %d", zombieCount))
		severity = "warning"
	}

	// Log comprehensive metrics
	if len(issues) > 0 {
		log.Info().
			Float64("cpu_percent", cpuUsage).
			Float64("mem_percent", memUsage).
			Float64("load_1min", loadAvg1).
			Int("zombie_processes", zombieCount).
			Float64("disk_io_percent", diskIO).
			Str("severity", severity).
			Strs("issues", issues).
			Msg("System health issues detected")
	}

	// Send to AI for comprehensive analysis if needed
	// Only send if: (critical condition) OR (30 seconds have passed since last analysis)
	timeSinceLastAnalysis := time.Since(e.lastAIAnalysis)
	shouldAnalyze := needsAIAnalysis || cpuUsage > 70 || memUsage > 70 || timeSinceLastAnalysis >= 30*time.Second
	
	if shouldAnalyze {
		e.lastAIAnalysis = time.Now()
		req := &inference.Request{
			Context: "system_analysis",
			Query:   "Analyze complete system health and recommend optimizations",
			Data:    data,
		}

		select {
		case inferenceReq <- req:
			log.Info().Msg("Sent comprehensive system analysis to AI")
		default:
			log.Warn().Msg("Inference request channel full")
		}
	}
}
