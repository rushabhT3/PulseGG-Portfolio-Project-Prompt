package embedding

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

const geminiEmbedURL = "https://generativelanguage.googleapis.com/v1beta/models/gemini-embedding-001:embedContent"

// Client calls the Gemini embedding API.
type Client struct {
	apiKey string
	http   *http.Client
}

// New creates a new Gemini embedding client.
func New(apiKey string) *Client {
	return &Client{
		apiKey: apiKey,
		http:   &http.Client{Timeout: 15 * time.Second},
	}
}

type embedRequest struct {
	Model   string       `json:"model"`
	Content embedContent `json:"content"`
}

type embedContent struct {
	Parts []embedPart `json:"parts"`
}

type embedPart struct {
	Text string `json:"text"`
}

type embedResponse struct {
	Embedding struct {
		Values []float32 `json:"values"`
	} `json:"embedding"`
}

// Embed returns a 768-dimensional embedding vector for the given text.
func (c *Client) Embed(ctx context.Context, text string) ([]float32, error) {
	body := embedRequest{
		Model: "models/gemini-embedding-001",
		Content: embedContent{
			Parts: []embedPart{{Text: text}},
		},
	}

	data, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	url := fmt.Sprintf("%s?key=%s", geminiEmbedURL, c.apiKey)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("gemini API error: status %d", resp.StatusCode)
	}

	var result embedResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	slog.Info("embedding generated", "dimensions", len(result.Embedding.Values))
	return result.Embedding.Values, nil
}

// BuildPlayerFingerprint constructs a text fingerprint from player game stats
// for embedding. The richer the text, the better the similarity search.
func BuildPlayerFingerprint(username string, stats map[string]interface{}) string {
	return fmt.Sprintf(
		"Chess player %s. "+
			"Opening preferences: %v. "+
			"Time control: %v. "+
			"Win rate: %v. "+
			"Average game length: %v moves. "+
			"Style: %v.",
		username,
		stats["top_openings"],
		stats["time_class"],
		stats["win_rate"],
		stats["avg_moves"],
		stats["style"],
	)
}
