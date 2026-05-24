package main

import (
	"net/http"

	"github.com/aditya-191005/goboxd/internal/api"
	"github.com/aditya-191005/goboxd/internal/config"
	"github.com/aditya-191005/goboxd/internal/util"
)

func main() {

	logger := util.NewLogger()

	cfg, err := config.LoadConfig("configs/languages.yaml")
	if err != nil {
		logger.Fatal().
			Err(err).
			Msg("failed to load config")
	}

	logger.Info().
		Int("languages", len(cfg.Languages)).
		Msg("config loaded")

	r := api.Routes()

	handler := api.LoggingMiddleware(logger)(
		api.RecoveryMiddleware(logger)(r),
	)

	logger.Info().
		Msg("server starting on :8080")

	if err := http.ListenAndServe(":8080", handler); err != nil {
		logger.Fatal().
			Err(err).
			Msg("server crashed")
	}
}