package ingestor

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
)

// Config holds ingestor configuration.
type Config struct {
	RedisURL      string
	ChessUsername string
	PollInterval  time.Duration
}

// Ingestor polls chess.com and publishes events to Redis Streams.
type Ingestor struct {
	cfg    Config
	rdb    *redis.Client
	client *http.Client
}

// MatchArchive is the chess.com API response shape.
type MatchArchive struct {
	Games []ChessGame `json:"games"`
}

// ChessGame represents a single game from chess.com.
type ChessGame struct {
	URL       string      `json:"url"`
	White     PlayerInfo  `json:"white"`
	Black     PlayerInfo  `json:"black"`
	Result    string      `json:"result,omitempty"`
	StartTime int64       `json:"start_time"`
	EndTime   int64       `json:"end_time"`
	Pgn       string      `json:"pgn"`
	Rated     bool        `json:"rated"`
	TimeClass string      `json:"time_class"`
}

// PlayerInfo is a player entry in a game.
type PlayerInfo struct {
	Username string `json:"username"`
	Rating   int    `json:"rating"`
	Result   string `json:"result"`
}

// New creates a new Ingestor.
func New(cfg Config) (*Ingestor, error) {
	opts, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		return nil, fmt.Errorf("parse redis URL: %w", err)
	}
	rdb := redis.NewClient(opts)
	return &Ingestor{
		cfg:    cfg,
		rdb:    rdb,
		client: &http.Client{Timeout: 10 * time.Second},
	}, nil
}

// Run starts the polling loop. Blocks until ctx is cancelled.
func (ing *Ingestor) Run(ctx context.Context) error {
	ticker := time.NewTicker(ing.cfg.PollInterval)
	defer ticker.Stop()

	// Run immediately on start
	ing.poll(ctx)

	for {
		select {
		case <-ctx.Done():
			slog.Info("ingestor shutting down gracefully")
			return nil
		case <-ticker.C:
			ing.poll(ctx)
		}
	}
}

func (ing *Ingestor) poll(ctx context.Context) {
	slog.Info("polling chess.com", "username", ing.cfg.ChessUsername)

	// Get current month's archive
	now := time.Now()
	url := fmt.Sprintf(
		"https://api.chess.com/pub/player/%s/games/%d/%02d",
		ing.cfg.ChessUsername, now.Year(), now.Month(),
	)

	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	req.Header.Set("User-Agent", "PulseGG/1.0 (portfolio project)")

	resp, err := ing.client.Do(req)
	if err != nil {
		slog.Error("chess.com request failed", "err", err)
		return
	}
	defer resp.Body.Close()

	var archive MatchArchive
	if err := json.NewDecoder(resp.Body).Decode(&archive); err != nil {
		slog.Error("decode response failed", "err", err)
		return
	}

	for _, game := range archive.Games {
		ing.publishGame(ctx, game)
	}
	slog.Info("poll complete", "games_found", len(archive.Games))
}

func (ing *Ingestor) publishGame(ctx context.Context, game ChessGame) {
	payload, err := json.Marshal(game)
	if err != nil {
		slog.Error("marshal game failed", "err", err)
		return
	}

	streamKey := fmt.Sprintf("match:chess:%s:events", ing.cfg.ChessUsername)
	err = ing.rdb.XAdd(ctx, &redis.XAddArgs{
		Stream: streamKey,
		MaxLen: 10000,
		Approx: true, // ~ trimming for performance
		Values: map[string]interface{}{
			"game_url":   game.URL,
			"white":      game.White.Username,
			"black":      game.Black.Username,
			"time_class": game.TimeClass,
			"rated":      game.Rated,
			"payload":    string(payload),
			"ingested_at": time.Now().UTC().Format(time.RFC3339),
		},
	}).Err()
	if err != nil {
		slog.Error("redis XADD failed", "err", err, "game_url", game.URL)
		return
	}
	slog.Info("published game event", "game_url", game.URL, "stream", streamKey)
}
