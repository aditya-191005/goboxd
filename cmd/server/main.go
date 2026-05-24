package main

import (
	"net/http"

	"github.com/aditya-191005/goboxd/internal/api"
	"github.com/aditya-191005/goboxd/internal/config"
	"github.com/aditya-191005/goboxd/internal/queue"
	"github.com/aditya-191005/goboxd/internal/util"
)

func main() {

	logger := util.NewLogger()

	// Load YAML configuration
	cfg, err := config.LoadConfig("configs/languages.yaml")
	if err != nil {
		logger.Fatal().
			Err(err).
			Msg("failed to load config")
	}

	// Build language registry
	registry := config.BuildRegistry(cfg)

	// Create bounded worker queue
	jobQueue := queue.New(100)

	// Start worker pool
	jobQueue.StartWorkers(4, logger)

	// Application dependencies
	appCtx := &api.AppContext{
		Registry: registry,
		Queue:    jobQueue,
	}

	logger.Info().
		Int("languages", len(cfg.Languages)).
		Msg("config loaded")

	// Build routes
	r := api.Routes(appCtx)

	// Apply middleware
	handler := api.LoggingMiddleware(logger)(
		api.RecoveryMiddleware(logger)(r),
	)

	logger.Info().
		Msg("server starting on :8080")

	// Start HTTP server
	if err := http.ListenAndServe(":8080", handler); err != nil {
		logger.Fatal().
			Err(err).
			Msg("server crashed")
	}
}