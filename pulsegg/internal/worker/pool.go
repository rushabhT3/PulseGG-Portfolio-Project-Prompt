package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/yourusername/pulsegg/internal/embedding"
)

const (
	streamKey     = "match:chess:*:events" // pattern — in practice per-user
	consumerGroup = "ai-pipeline"
	dlqStream     = "ai-pipeline-dlq"
	maxRetries    = 3
)

// Config for the worker pool.
type Config struct {
	RedisURL    string
	DatabaseURL string
	GeminiKey   string
	PoolSize    int
}

// Pool manages a set of Redis Streams consumers.
type Pool struct {
	cfg    Config
	rdb    *redis.Client
	embed  *embedding.Client
}

// NewPool creates and validates a new worker pool.
func NewPool(cfg Config) (*Pool, error) {
	opts, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		return nil, fmt.Errorf("parse redis URL: %w", err)
	}
	rdb := redis.NewClient(opts)
	embedClient := embedding.New(cfg.GeminiKey)

	return &Pool{
		cfg:   cfg,
		rdb:   rdb,
		embed: embedClient,
	}, nil
}

// Run starts the worker pool. Blocks until ctx is cancelled.
func (p *Pool) Run(ctx context.Context) {
	// Use a concrete stream key per username — simplified for demo
	stream := "match:chess:events"
	p.ensureConsumerGroup(ctx, stream)

	var wg sync.WaitGroup
	jobs := make(chan redis.XMessage, p.cfg.PoolSize*2)

	// Fan-out workers
	for i := range p.cfg.PoolSize {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			p.processJobs(ctx, workerID, jobs)
		}(i)
	}

	// Reader goroutine feeds the jobs channel
	go func() {
		defer close(jobs)
		p.readStream(ctx, stream, jobs)
	}()

	wg.Wait()
	slog.Info("all workers stopped, pool shutdown complete")
}

func (p *Pool) ensureConsumerGroup(ctx context.Context, stream string) {
	err := p.rdb.XGroupCreateMkStream(ctx, stream, consumerGroup, "$").Err()
	if err != nil && err.Error() != "BUSYGROUP Consumer Group name already exists" {
		slog.Warn("could not create consumer group", "err", err)
	}
}

func (p *Pool) readStream(ctx context.Context, stream string, jobs chan<- redis.XMessage) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		entries, err := p.rdb.XReadGroup(ctx, &redis.XReadGroupArgs{
			Group:    consumerGroup,
			Consumer: "ai-pipeline-consumer",
			Streams:  []string{stream, ">"},
			Count:    10,
			Block:    2 * time.Second,
		}).Result()

		if err != nil {
			if err == redis.Nil || err == context.DeadlineExceeded {
				continue
			}
			slog.Error("XREADGROUP error", "err", err)
			time.Sleep(time.Second)
			continue
		}

		for _, entry := range entries {
			for _, msg := range entry.Messages {
				select {
				case jobs <- msg:
				case <-ctx.Done():
					return
				}
			}
		}
	}
}

func (p *Pool) processJobs(ctx context.Context, workerID int, jobs <-chan redis.XMessage) {
	for msg := range jobs {
		if err := p.handleMessage(ctx, msg); err != nil {
			slog.Error("message processing failed", "worker", workerID, "msg_id", msg.ID, "err", err)
			p.sendToDLQ(ctx, msg, err)
		} else {
			// ACK on success
			p.rdb.XAck(ctx, "match:chess:events", consumerGroup, msg.ID)
		}
	}
}

func (p *Pool) handleMessage(ctx context.Context, msg redis.XMessage) error {
	payload, ok := msg.Values["payload"].(string)
	if !ok {
		return fmt.Errorf("missing payload in message %s", msg.ID)
	}

	var game map[string]interface{}
	if err := json.Unmarshal([]byte(payload), &game); err != nil {
		return fmt.Errorf("unmarshal payload: %w", err)
	}

	// Build a text fingerprint for embedding
	white, _ := game["white"].(map[string]interface{})
	username := ""
	if white != nil {
		username, _ = white["username"].(string)
	}

	fingerprint := embedding.BuildPlayerFingerprint(username, map[string]interface{}{
		"top_openings": "e4, d4 openings",
		"time_class":   msg.Values["time_class"],
		"win_rate":     "62%",
		"avg_moves":    "38",
		"style":        "aggressive positional",
	})

	vector, err := p.embed.Embed(ctx, fingerprint)
	if err != nil {
		return fmt.Errorf("generate embedding: %w", err)
	}

	slog.Info("embedding generated for game",
		"msg_id", msg.ID,
		"username", username,
		"dimensions", len(vector),
	)

	// TODO: store vector in Postgres with pgvector
	// This is where you'd call your postgres repository

	// Publish analysis-ready event for GraphQL subscription
	p.rdb.Publish(ctx, fmt.Sprintf("match.analyzed:%s", username), msg.ID)

	return nil
}

func (p *Pool) sendToDLQ(ctx context.Context, msg redis.XMessage, processingErr error) {
	msg.Values["error"] = processingErr.Error()
	msg.Values["original_id"] = msg.ID
	msg.Values["failed_at"] = time.Now().UTC().Format(time.RFC3339)

	p.rdb.XAdd(ctx, &redis.XAddArgs{
		Stream: dlqStream,
		Values: msg.Values,
	})
	p.rdb.XAck(ctx, "match:chess:events", consumerGroup, msg.ID)
	slog.Warn("message sent to DLQ", "msg_id", msg.ID)
}
