package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/rs/zerolog"
	"halumart/backend/internal/config"
	"halumart/backend/internal/repository"
	"halumart/backend/internal/scheduler"
)

func main() {
	logger := zerolog.New(os.Stdout).With().Timestamp().Str("service", "halumart-worker").Logger()
	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := repository.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Fatal().Err(err).Msg("worker failed to connect to postgres")
	}
	defer pool.Close()

	worker := scheduler.NewWorker(pool, logger)
	worker.Run(ctx)
}

