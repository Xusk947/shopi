package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

// EmbedderRequest is the body for POST /embed on the Rust embedder service.
type EmbedderRequest struct {
	Texts  []string `json:"texts,omitempty"`
	Images []string `json:"images,omitempty"` // base64-encoded
}

// EmbedderResponse is the response from the embedder service.
type EmbedderResponse struct {
	Embeddings [][]float32 `json:"embeddings"`
	Dimension  uint32      `json:"dimension"`
	Device     string      `json:"device"`
	Model      string      `json:"model"`
}

func embedderBaseURL() string {
	h := os.Getenv("EmbedderHost")
	if h == "" {
		h = "localhost:8091"
	}
	h = strings.TrimSpace(h)
	if !strings.HasPrefix(h, "http://") && !strings.HasPrefix(h, "https://") {
		h = "http://" + h
	}
	return h
}

// CallEmbedder sends texts and/or images to the embedder service and returns 768-d vectors
// in the shared Nomic latent space. Uses env EmbedderHost (default localhost:8091).
func CallEmbedder(ctx context.Context, texts []string, images []string) ([][]float32, error) {
	base := embedderBaseURL()
	if len(texts) == 0 && len(images) == 0 {
		return nil, fmt.Errorf("provide at least one of texts or images")
	}

	body := EmbedderRequest{Texts: texts, Images: images}
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/embed", bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("embedder request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errBody struct {
			Error string `json:"error"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&errBody)
		if errBody.Error != "" {
			return nil, fmt.Errorf("embedder error (status %d): %s", resp.StatusCode, errBody.Error)
		}
		return nil, fmt.Errorf("embedder error: status %d", resp.StatusCode)
	}

	var out EmbedderResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("embedder response decode: %w", err)
	}
	return out.Embeddings, nil
}
