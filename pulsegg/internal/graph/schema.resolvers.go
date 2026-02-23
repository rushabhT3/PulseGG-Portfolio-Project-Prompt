package graph

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/yourusername/pulsegg/internal/embedding"
	"github.com/yourusername/pulsegg/internal/scout"
)

func (r *queryResolver) DraftScout(ctx context.Context, opponentUsername string) (*DraftRecommendation, error) {
	embedClient := embedding.New(os.Getenv("GEMINI_API_KEY"))
	scoutSvc := scout.New(embedClient)
	rec, err := scoutSvc.GenerateRecommendation(ctx, opponentUsername)
	if err != nil {
		return nil, fmt.Errorf("scout failed: %w", err)
	}
	return &DraftRecommendation{
		OpponentUsername:    rec.OpponentUsername,
		RecommendedStrategy: rec.RecommendedStrategy,
		KeyInsights:         rec.KeyInsights,
		PredictedWinRate:    rec.PredictedWinRate,
		BasedOnMatches:      rec.BasedOnMatches,
		ConfidenceScore:     rec.ConfidenceScore,
	}, nil
}

func (r *queryResolver) Player(ctx context.Context, username string) (*Player, error) {
	now := time.Now()
	return &Player{ID: username, Username: username, Rating: 1500, JoinedAt: now}, nil
}

func (r *queryResolver) SearchPlayers(ctx context.Context, query string, limit *int) ([]*Player, error) {
	now := time.Now()
	return []*Player{
		{ID: "hikaru", Username: "hikaru", Rating: 2816, JoinedAt: now},
		{ID: "magnuscarlsen", Username: "magnuscarlsen", Rating: 2882, JoinedAt: now},
	}, nil
}

func (r *queryResolver) RecentMatches(ctx context.Context, username string, limit *int) ([]*Match, error) {
	now := time.Now()
	return []*Match{
		{ID: "match-1", WhitePlayer: username, BlackPlayer: "opponent",
			Result: "win", Opening: "Sicilian Defense", Moves: 42, PlayedAt: now},
	}, nil
}

func (r *mutationResolver) AnalyzePlayer(ctx context.Context, username string) (*AnalysisJob, error) {
	return &AnalysisJob{
		ID:     fmt.Sprintf("job-%s-%d", username, time.Now().Unix()),
		Status: "queued",
	}, nil
}

func (r *subscriptionResolver) MatchAnalysisReady(ctx context.Context, username string) (<-chan *MatchInsight, error) {
	ch := make(chan *MatchInsight, 1)
	go func() {
		defer close(ch)
		time.Sleep(2 * time.Second)
		now := time.Now()
		ch <- &MatchInsight{
			ID: "insight-1", MatchID: "match-1",
			Strengths:       []string{"Strong opening preparation", "Excellent endgame technique"},
			Weaknesses:      []string{"Time pressure in complex positions"},
			OpeningMastery:  0.82, EndgameRating: 0.91,
			AggressionIndex: 0.67, ConfidenceScore: 0.74,
			GeneratedAt: now,
		}
	}()
	return ch, nil
}

func (r *subscriptionResolver) LeaderboardUpdated(ctx context.Context) (<-chan []*LeaderboardEntry, error) {
	ch := make(chan []*LeaderboardEntry, 1)
	go func() {
		defer close(ch)
		for {
			select {
			case <-ctx.Done():
				return
			case <-time.After(3 * time.Second):
				ch <- []*LeaderboardEntry{
					{Rank: 1, Username: "magnuscarlsen", Rating: 2882, Score: 98.4},
					{Rank: 2, Username: "hikaru", Rating: 2816, Score: 94.1},
					{Rank: 3, Username: "firouzja2003", Rating: 2804, Score: 91.7},
				}
			}
		}
	}()
	return ch, nil
}

func (r *Resolver) Query() QueryResolver               { return &queryResolver{r} }
func (r *Resolver) Mutation() MutationResolver         { return &mutationResolver{r} }
func (r *Resolver) Subscription() SubscriptionResolver { return &subscriptionResolver{r} }

type queryResolver        struct{ *Resolver }
type mutationResolver     struct{ *Resolver }
type subscriptionResolver struct{ *Resolver }
