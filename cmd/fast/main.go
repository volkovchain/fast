// Command fast is the entry point for the high-performance "fast" microservice
// skeleton. The chosen stack (fasthttp, sonic, zerolog) is documented in
// README.md and deliberately favors runtime performance over developer
// ergonomics.
package main

import (
	"context"
	"os/signal"
	"syscall"

	"github.com/gora-games/fast/internal/config"
	"github.com/gora-games/fast/internal/logger"
	"github.com/gora-games/fast/internal/server"
)

func main() {
	cfg := config.Load()
	log := logger.New(cfg.LogLevel)

	// Cancel the root context on SIGINT/SIGTERM to trigger graceful shutdown.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	srv := server.New(cfg, log)

	if err := srv.Run(ctx); err != nil {
		log.Fatal().Err(err).Msg("server terminated with error")
	}

	log.Info().Msg("server stopped cleanly")
}
