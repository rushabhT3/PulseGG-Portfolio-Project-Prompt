package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/yourusername/pulsegg/internal/ingestor"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	chessUser := os.Getenv("CHESS_USERNAME")
	if chessUser == "" {
		chessUser = "magnuscarlsen"
	}

	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "redis://localhost:6379"
	}

	ing, err := ingestor.New(ingestor.Config{
		RedisURL:      redisURL,
		ChessUsername: chessUser,
		PollInterval:  30 * time.Second,
	})
	if err != nil {
		slog.Error("failed to create ingestor", "err", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	slog.Info("match-ingestor started", "username", chessUser, "poll_interval", "30s")
	if err := ing.Run(ctx); err != nil {
		slog.Error("ingestor error", "err", err)
		os.Exit(1)
	}
}
