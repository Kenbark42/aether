// Package daemon implements the core aetherd daemon
package daemon

import (
	"context"
	"fmt"
	"sync"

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
		Metrics:    d.getMetrics(),
	}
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

func (d *Daemon) getMetrics() map[string]interface{} {
	// TODO: Implement metric collection
	return map[string]interface{}{
		"events_processed": 0,
		"decisions_made":   0,
		"actions_taken":    0,
	}
}