// Package config handles aetherd configuration
package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Config represents the complete daemon configuration
type Config struct {
	Daemon    DaemonConfig    `yaml:"daemon"`
	AI        AIConfig        `yaml:"ai"`
	Policy    PolicyConfig    `yaml:"policy"`
	Telemetry TelemetryConfig `yaml:"telemetry"`
	API       APIConfig       `yaml:"api"`
}

// DaemonConfig contains core daemon settings
type DaemonConfig struct {
	LogLevel            string        `yaml:"log_level"`
	TelemetryBufferSize string        `yaml:"telemetry_buffer_size"`
	StateDir            string        `yaml:"state_dir"`
	PidFile             string        `yaml:"pid_file"`
	WorkerThreads       int           `yaml:"worker_threads"`
	SampleInterval      time.Duration `yaml:"sample_interval"`
}

// AIConfig contains AI/ML settings
type AIConfig struct {
	ModelPath       string  `yaml:"model_path"`
	InferenceThreads int     `yaml:"inference_threads"`
	ContextSize     int     `yaml:"context_size"`
	Temperature     float32 `yaml:"temperature"`
	MaxTokens       int     `yaml:"max_tokens"`
	BatchSize       int     `yaml:"batch_size"`
	OllamaEndpoint  string  `yaml:"ollama_endpoint"`
	Model           string  `yaml:"model"`
}

// PolicyConfig contains policy engine settings
type PolicyConfig struct {
	EnableSchedulerHints bool   `yaml:"enable_scheduler_hints"`
	EnableMemoryAdvice   bool   `yaml:"enable_memory_advice"`
	EnableIOOptimization bool   `yaml:"enable_io_optimization"`
	SafetyMode           string `yaml:"safety_mode"` // conservative, balanced, aggressive
	MaxChangesPerMinute  int    `yaml:"max_changes_per_minute"`
}

// TelemetryConfig contains telemetry collection settings
type TelemetryConfig struct {
	ProcessMonitoring bool     `yaml:"process_monitoring"`
	IOMonitoring      bool     `yaml:"io_monitoring"`
	NetworkMonitoring bool     `yaml:"network_monitoring"`
	MemoryMonitoring  bool     `yaml:"memory_monitoring"`
	EBPFPrograms      []string `yaml:"ebpf_programs"`
}

// APIConfig contains API server settings
type APIConfig struct {
	Enabled    bool   `yaml:"enabled"`
	ListenAddr string `yaml:"listen_addr"`
	TLSCert    string `yaml:"tls_cert"`
	TLSKey     string `yaml:"tls_key"`
}

// DefaultConfig returns a configuration with sensible defaults
func DefaultConfig() *Config {
	return &Config{
		Daemon: DaemonConfig{
			LogLevel:            "info",
			TelemetryBufferSize: "16MB",
			StateDir:            "/var/lib/aether",
			PidFile:             "/var/run/aetherd.pid",
			WorkerThreads:       4,
			SampleInterval:      time.Second,
		},
		AI: AIConfig{
			ModelPath:        "/opt/aether/models/llama-7b.gguf",
			InferenceThreads: 4,
			ContextSize:      4096,
			Temperature:      0.7,
			MaxTokens:        256,
			BatchSize:        1,
			OllamaEndpoint:   "https://api.darkfoo.com:8001",
			Model:            "gpt-oss-20b",
		},
		Policy: PolicyConfig{
			EnableSchedulerHints: true,
			EnableMemoryAdvice:   true,
			EnableIOOptimization: true,
			SafetyMode:           "conservative",
			MaxChangesPerMinute:  10,
		},
		Telemetry: TelemetryConfig{
			ProcessMonitoring: true,
			IOMonitoring:      false,
			NetworkMonitoring: false,
			MemoryMonitoring:  true,
			EBPFPrograms: []string{
				"process_monitor_simple",
			},
		},
		API: APIConfig{
			Enabled:    true,
			ListenAddr: "127.0.0.1:9090",
		},
	}
}

// Load reads configuration from a file
func Load(path string) (*Config, error) {
	cfg := DefaultConfig()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			// Use defaults if config doesn't exist
			return cfg, nil
		}
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return cfg, nil
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if c.Daemon.WorkerThreads < 1 {
		return fmt.Errorf("worker_threads must be at least 1")
	}

	if c.AI.InferenceThreads < 1 {
		return fmt.Errorf("inference_threads must be at least 1")
	}

	if c.Policy.MaxChangesPerMinute < 0 {
		return fmt.Errorf("max_changes_per_minute cannot be negative")
	}

	switch c.Policy.SafetyMode {
	case "conservative", "balanced", "aggressive":
		// Valid
	default:
		return fmt.Errorf("invalid safety_mode: %s", c.Policy.SafetyMode)
	}

	return nil
}