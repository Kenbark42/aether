// Aetherd - AI-powered system orchestration daemon
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/Kenbark42/aether/internal/config"
	"github.com/Kenbark42/aether/internal/daemon"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	var (
		configPath = flag.String("config", "/etc/aether/aetherd.yaml", "Path to configuration file")
		logLevel   = flag.String("log-level", "info", "Log level (debug, info, warn, error)")
		showVer    = flag.Bool("version", false, "Show version and exit")
	)
	flag.Parse()

	if *showVer {
		fmt.Printf("aetherd %s (commit: %s, built: %s)\n", version, commit, date)
		os.Exit(0)
	}

	// Setup logging
	setupLogging(*logLevel)

	log.Info().
		Str("version", version).
		Str("commit", commit).
		Str("built", date).
		Msg("Starting Aether daemon")

	// Load configuration
	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load configuration")
	}

	// Create daemon instance
	d, err := daemon.New(cfg)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to create daemon")
	}

	// Setup signal handling
	ctx, cancel := context.WithCancel(context.Background())
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		sig := <-sigChan
		log.Info().Str("signal", sig.String()).Msg("Received signal, shutting down")
		cancel()
	}()

	// Run daemon
	if err := d.Run(ctx); err != nil {
		log.Fatal().Err(err).Msg("Daemon failed")
	}

	log.Info().Msg("Aether daemon stopped")
}

func setupLogging(level string) {
	// Pretty console logging for development
	if os.Getenv("AETHER_DEV") != "" {
		log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})
	}

	// Parse and set log level
	lvl, err := zerolog.ParseLevel(level)
	if err != nil {
		lvl = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(lvl)

	// Add caller information in debug mode
	if lvl == zerolog.DebugLevel {
		log.Logger = log.With().Caller().Logger()
	}
}