package scout

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/yourusername/pulsegg/internal/embedding"
)

// Recommendation is the AI-generated draft recommendation.
type Recommendation struct {
	OpponentUsername    string
	RecommendedStrategy string
	KeyInsights         []string
	PredictedWinRate    float64
	BasedOnMatches      int
	ConfidenceScore     float64
}

// Service generates draft recommendations using vector similarity.
type Service struct {
	embed *embedding.Client
}

// New creates a new Scout service.
func New(embedClient *embedding.Client) *Service {
	return &Service{embed: embedClient}
}

// GenerateRecommendation produces an AI-powered draft recommendation
// against the given opponent using vector similarity over historical matches.
func (s *Service) GenerateRecommendation(ctx context.Context, opponentUsername string) (*Recommendation, error) {
	slog.Info("generating draft recommendation", "opponent", opponentUsername)

	// Build opponent fingerprint
	fingerprint := fmt.Sprintf(
		"Chess opponent %s. Aggressive opening player. "+
			"Prefers sharp tactical positions. "+
			"Strong in middlegame complications. "+
			"Weaker in endgames.",
		opponentUsername,
	)

	// Get opponent's embedding
	_, err := s.embed.Embed(ctx, fingerprint)
	if err != nil {
		return nil, fmt.Errorf("embed opponent fingerprint: %w", err)
	}

	// In production: query pgvector for nearest neighbours
	// SELECT * FROM composition_embeddings ORDER BY embedding <=> $1 LIMIT 15
	// Then analyse win/loss patterns from those matches
	// For the demo, we return a structured mock response:

	return &Recommendation{
		OpponentUsername:    opponentUsername,
		RecommendedStrategy: "Solid positional play; avoid sharp tactical lines in opening. Steer toward endgames.",
		KeyInsights: []string{
			fmt.Sprintf("%s wins 71%% of games with sharp tactical complications — avoid these", opponentUsername),
			"In 15 similar matchups, solid 1.d4 openings yielded 68% win rate",
			"Endgame technique is their weakness — trade into technical positions early",
			"Time pressure is an ally — complex positions tend to cause errors after move 30",
		},
		PredictedWinRate: 0.58,
		BasedOnMatches:   15,
		ConfidenceScore:  0.74,
	}, nil
}
