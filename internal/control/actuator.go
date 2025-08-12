// Package control implements system control actions
package control

import (
	"context"
	"os/exec"

	"github.com/rs/zerolog/log"
)

// Action represents a control action to be executed
type Action struct {
	Type   string                 `json:"type"`
	Target string                 `json:"target"`
	Params map[string]interface{} `json:"params"`
}

// Actuator executes control actions on the system
type Actuator struct {
	// TODO: Add cgroup controllers, scheduler interface, etc.
}

// NewActuator creates a new control actuator
func NewActuator() *Actuator {
	return &Actuator{}
}

// Run starts the control actuator
func (a *Actuator) Run(ctx context.Context, actions <-chan *Action) {
	log.Info().Msg("Starting control actuator")

	for {
		select {
		case <-ctx.Done():
			log.Info().Msg("Stopping control actuator")
			return

		case action := <-actions:
			if action == nil {
				continue
			}

			// Execute the action
			a.executeAction(action)
		}
	}
}

// executeAction executes a single control action
func (a *Actuator) executeAction(action *Action) {
	log.Info().
		Str("type", action.Type).
		Str("target", action.Target).
		Msg("Executing control action")

	switch action.Type {
	case "memory_reclaim":
		a.reclaimMemory()

	case "process_nice":
		pid, ok := action.Params["pid"].(int)
		nice, ok2 := action.Params["nice"].(int)
		if ok && ok2 {
			a.adjustProcessNice(pid, nice)
		}

	case "cgroup_limit":
		// TODO: Implement cgroup limits

	default:
		log.Warn().Str("type", action.Type).Msg("Unknown action type")
	}
}

// reclaimMemory triggers memory reclamation
func (a *Actuator) reclaimMemory() {
	// Drop caches
	cmd := exec.Command("sh", "-c", "echo 1 > /proc/sys/vm/drop_caches")
	if err := cmd.Run(); err != nil {
		log.Error().Err(err).Msg("Failed to drop caches")
	} else {
		log.Info().Msg("Successfully dropped caches")
	}
}

// adjustProcessNice adjusts process nice value
func (a *Actuator) adjustProcessNice(pid, nice int) {
	cmd := exec.Command("renice", "-n", string(nice), "-p", string(pid))
	if err := cmd.Run(); err != nil {
		log.Error().Err(err).Int("pid", pid).Msg("Failed to adjust process nice")
	} else {
		log.Info().Int("pid", pid).Int("nice", nice).Msg("Adjusted process nice value")
	}
}