// Package daemon implements the core aetherd daemon
package daemon

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/Kenbark42/aether/internal/analysis"
	"github.com/Kenbark42/aether/internal/api"
	"github.com/Kenbark42/aether/internal/config"
	"github.com/Kenbark42/aether/internal/control"
	"github.com/Kenbark42/aether/internal/inference"
	"github.com/Kenbark42/aether/internal/policy"
	"github.com/Kenbark42/aether/internal/telemetry"
	"github.com/rs/zerolog/log"
)

// Daemon represents the main aetherd daemon
type Daemon struct {
	config *config.Config

	// Core components
	collector *telemetry.Collector
	analyzer  *analysis.Engine
	inferrer  *inference.Service
	policies  *policy.Engine
	actuator  *control.Actuator
	apiServer *api.Server

	// Synchronization
	wg sync.WaitGroup
}

// New creates a new daemon instance
func New(cfg *config.Config) (*Daemon, error) {
	d := &Daemon{
		config: cfg,
	}

	// Initialize components
	var err error

	// Telemetry collector
	d.collector, err = telemetry.NewCollector(cfg.Telemetry)
	if err != nil {
		return nil, fmt.Errorf("failed to create telemetry collector: %w", err)
	}

	// Analysis engine
	d.analyzer = analysis.NewEngine(cfg.Daemon)

	// AI inference service
	d.inferrer, err = inference.NewService(cfg.AI)
	if err != nil {
		return nil, fmt.Errorf("failed to create inference service: %w", err)
	}

	// Policy engine
	d.policies = policy.NewEngine(cfg.Policy)

	// Control actuator
	d.actuator = control.NewActuator()

	// API server
	if cfg.API.Enabled {
		d.apiServer = api.NewServer(cfg.API, d)
	}

	return d, nil
}

// Run starts the daemon and blocks until context is cancelled
func (d *Daemon) Run(ctx context.Context) error {
	log.Info().Msg("Starting Aether daemon components")

	// Create channels for component communication
	telemetryEvents := make(chan *telemetry.Event, 1000)
	analysisResults := make(chan *analysis.Result, 100)
	inferenceRequests := make(chan *inference.Request, 10)
	policyDecisions := make(chan interface{}, 100)
	controlActions := make(chan *control.Action, 100)

	// Start telemetry collector
	d.wg.Add(1)
	go func() {
		defer d.wg.Done()
		if err := d.collector.Run(ctx, telemetryEvents); err != nil {
			log.Error().Err(err).Msg("Telemetry collector failed")
		}
	}()

	// Start analysis engine
	d.wg.Add(1)
	go func() {
		defer d.wg.Done()
		d.analyzer.Run(ctx, telemetryEvents, analysisResults, inferenceRequests)
	}()
	
	// Forward metrics to API server if available
	if d.apiServer != nil {
		d.wg.Add(1)
		go func() {
			defer d.wg.Done()
			d.forwardMetrics(ctx)
		}()
	}

	// Start inference service
	d.wg.Add(1)
	go func() {
		defer d.wg.Done()
		if err := d.inferrer.Run(ctx, inferenceRequests, policyDecisions); err != nil {
			log.Error().Err(err).Msg("Inference service failed")
		}
	}()

	// Start policy engine
	d.wg.Add(1)
	go func() {
		defer d.wg.Done()
		d.policies.Run(ctx, analysisResults, policyDecisions, controlActions)
	}()

	// Start control actuator
	d.wg.Add(1)
	go func() {
		defer d.wg.Done()
		d.actuator.Run(ctx, controlActions)
	}()

	// Start API server if enabled
	if d.apiServer != nil {
		d.wg.Add(1)
		go func() {
			defer d.wg.Done()
			if err := d.apiServer.Run(ctx); err != nil {
				log.Error().Err(err).Msg("API server failed")
			}
		}()
	}

	log.Info().Msg("All daemon components started")

	// Wait for context cancellation
	<-ctx.Done()
	log.Info().Msg("Shutting down daemon components")

	// Wait for all components to finish
	d.wg.Wait()

	return nil
}

// GetStatus returns the current daemon status
func (d *Daemon) GetStatus() interface{} {
	return &Status{
		Version:    "0.1.0",
		Running:    true,
		Components: d.getComponentStatus(),
		Metrics:    d.GetMetrics(),
	}
}

// GetInferenceService returns the inference service (for API access)
func (d *Daemon) GetInferenceService() interface{} {
	return d.inferrer
}

// Status represents the daemon status
type Status struct {
	Version    string                    `json:"version"`
	Running    bool                      `json:"running"`
	Uptime     int64                     `json:"uptime"`
	Components map[string]ComponentStatus `json:"components"`
	Metrics    map[string]interface{}    `json:"metrics"`
}

// ComponentStatus represents the status of a daemon component
type ComponentStatus struct {
	Name    string `json:"name"`
	Running bool   `json:"running"`
	Error   string `json:"error,omitempty"`
}

func (d *Daemon) getComponentStatus() map[string]ComponentStatus {
	return map[string]ComponentStatus{
		"telemetry": {
			Name:    "Telemetry Collector",
			Running: d.collector != nil,
		},
		"analysis": {
			Name:    "Analysis Engine",
			Running: d.analyzer != nil,
		},
		"inference": {
			Name:    "AI Inference",
			Running: d.inferrer != nil,
		},
		"policy": {
			Name:    "Policy Engine",
			Running: d.policies != nil,
		},
		"control": {
			Name:    "Control Actuator",
			Running: d.actuator != nil,
		},
	}
}

// GetMetrics returns daemon metrics
func (d *Daemon) GetMetrics() map[string]interface{} {
	metrics := map[string]interface{}{
		"events_processed": 0,
		"decisions_made":   0,
		"actions_taken":    0,
	}
	
	// Get collector stats
	if d.collector != nil {
		stats := d.collector.GetStats()
		if eventCount, ok := stats["events_processed"]; ok {
			metrics["events_processed"] = eventCount
		}
		
		// Get comprehensive system metrics
		systemMetrics := d.collector.GetSystemMetrics()
		if systemMetrics != nil {
			metrics["system_metrics"] = systemMetrics
		}
	}
	
	return metrics
}

// UpdateSettings updates daemon configuration
func (d *Daemon) UpdateSettings(settings map[string]interface{}) error {
	// For now, just log the request
	log.Info().Interface("settings", settings).Msg("Settings update requested")
	// TODO: Implement actual setting updates
	return nil
}

// forwardMetrics forwards metrics to the API server
func (d *Daemon) forwardMetrics(ctx context.Context) {
	apiServer := d.apiServer
	
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	
	lastEventCount := int64(0)
	
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			// Get current stats from collector
			if d.collector != nil {
				stats := d.collector.GetStats()
				
				// Update event count
				if eventCount, ok := stats["events_processed"].(int64); ok {
					if eventCount != lastEventCount {
						apiServer.UpdateMetrics("event", map[string]interface{}{
							"count": eventCount,
						})
						lastEventCount = eventCount
					}
				}
				
				// Update memory metrics
				if memStats, ok := stats["memory"].(map[string]interface{}); ok {
					apiServer.UpdateMetrics("memory", memStats)
				}
			}
			
			// Get AI stats from inference service  
			if d.inferrer != nil {
				aiStats := d.inferrer.GetStats()
				if reqCount, ok := aiStats["total_requests"].(int64); ok {
					if reqCount > 0 {
						apiServer.UpdateMetrics("ai_request", map[string]interface{}{
							"count": reqCount,
						})
					}
				}
				if respCount, ok := aiStats["total_responses"].(int64); ok {
					if respCount > 0 {
						apiServer.UpdateMetrics("ai_response", map[string]interface{}{
							"count": respCount,
							"decision": "maintain",
							"response_time": aiStats["average_response_time"],
						})
					}
				}
				
				// Send latest interactions
				if d.inferrer != nil {
					interactions := d.inferrer.GetInteractions()
					if len(interactions) > 0 {
						// Send the latest interaction
						latest := interactions[len(interactions)-1]
						apiServer.UpdateMetrics("ai_interaction", map[string]interface{}{
							"timestamp":    latest.Timestamp,
							"request_id":   latest.RequestID,
							"context":      latest.Context,
							"query":        latest.Query,
							"input_data":   latest.InputData,
							"response":     latest.Response,
							"decision":     latest.Decision,
							"response_time_seconds": latest.ResponseTime,
							"tokens_used":  latest.TokensUsed,
							"success":      latest.Success,
							"error":        latest.Error,
						})
					}
				}
			}
		}
	}
}