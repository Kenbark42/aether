// Package policy implements the policy engine for safety and validation
package policy

import (
	"context"

	"github.com/Kenbark42/aether/internal/analysis"
	"github.com/Kenbark42/aether/internal/config"
	"github.com/Kenbark42/aether/internal/control"
	"github.com/rs/zerolog/log"
)

// Decision represents a policy decision
type Decision struct {
	Action   string                 `json:"action"`
	Target   string                 `json:"target"`
	Params   map[string]interface{} `json:"params"`
	Approved bool                   `json:"approved"`
	Reason   string                 `json:"reason"`
}

// Engine enforces policies on system changes
type Engine struct {
	config config.PolicyConfig
}

// NewEngine creates a new policy engine
func NewEngine(cfg config.PolicyConfig) *Engine {
	return &Engine{
		config: cfg,
	}
}

// Run starts the policy engine
func (e *Engine) Run(ctx context.Context, results <-chan *analysis.Result, decisions <-chan interface{}, actions chan<- *control.Action) {
	log.Info().Msg("Starting policy engine")

	for {
		select {
		case <-ctx.Done():
			log.Info().Msg("Stopping policy engine")
			return

		case result := <-results:
			if result == nil {
				continue
			}

			// Process analysis results
			e.processAnalysisResult(result, actions)

		case dec := <-decisions:
			if dec == nil {
				continue
			}

			// Process AI decisions
			if decision, ok := dec.(*Decision); ok {
				e.processDecision(decision, actions)
			}
		}
	}
}

// processAnalysisResult handles analysis results
func (e *Engine) processAnalysisResult(result *analysis.Result, actions chan<- *control.Action) {
	// Apply policies based on result type
	switch result.Type {
	case "memory_pressure":
		if e.config.EnableMemoryAdvice {
			// Create action to free memory
			action := &control.Action{
				Type:   "memory_reclaim",
				Target: "system",
				Params: map[string]interface{}{
					"severity": result.Severity,
				},
			}

			select {
			case actions <- action:
			default:
				log.Warn().Msg("Action channel full")
			}
		}

	case "suspicious_process":
		// Log for now, could terminate in aggressive mode
		log.Warn().
			Str("type", result.Type).
			Interface("data", result.Data).
			Msg("Suspicious activity detected")
	}
}

// processDecision validates and processes AI decisions
func (e *Engine) processDecision(decision *Decision, actions chan<- *control.Action) {
	// Validate decision against safety policies
	if !e.validateDecision(decision) {
		log.Warn().
			Str("action", decision.Action).
			Str("reason", decision.Reason).
			Msg("Decision rejected by policy")
		return
	}

	// Convert to control action
	action := &control.Action{
		Type:   decision.Action,
		Target: decision.Target,
		Params: decision.Params,
	}

	select {
	case actions <- action:
	default:
		log.Warn().Msg("Action channel full")
	}
}

// validateDecision validates a decision against policies
func (e *Engine) validateDecision(decision *Decision) bool {
	// Safety checks based on mode
	switch e.config.SafetyMode {
	case "conservative":
		// Only allow read-only actions
		return false
	case "balanced":
		// Allow some actions
		return decision.Action != "process_kill"
	case "aggressive":
		// Allow most actions
		return true
	}
	return false
}