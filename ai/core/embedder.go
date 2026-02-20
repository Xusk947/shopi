package core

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

const EmbedDim = 768

type embedderRequest struct {
	Texts  []string `json:"texts,omitempty"`
	Images []string `json:"images,omitempty"`
}

type embedderResponse struct {
	Embeddings [][]float32 `json:"embeddings"`
	Dimension  uint32      `json:"dimension"`
}

func embedderBaseURL() string {
	h := os.Getenv("EMBEDDER_URL")
	if h == "" {
		h = "http://localhost:8080"
	}
	h = strings.TrimSpace(h)
	if !strings.HasPrefix(h, "http://") && !strings.HasPrefix(h, "https://") {
		h = "http://" + h
	}
	return h
}

// EmbedTexts returns 768-d vectors for the given texts (passage prefix applied by embedder).
func EmbedTexts(ctx context.Context, texts []string) ([][]float32, error) {
	return callEmbedder(ctx, texts, nil)
}

// EmbedImages returns 768-d vectors for base64-encoded images (same space as text).
func EmbedImages(ctx context.Context, imagesBase64 []string) ([][]float32, error) {
	return callEmbedder(ctx, nil, imagesBase64)
}

// EmbedTextsAndImages returns embeddings: first all text vectors, then all image vectors.
func EmbedTextsAndImages(ctx context.Context, texts []string, imagesBase64 []string) ([][]float32, error) {
	return callEmbedder(ctx, texts, imagesBase64)
}

func callEmbedder(ctx context.Context, texts []string, images []string) ([][]float32, error) {
	if len(texts) == 0 && len(images) == 0 {
		return nil, fmt.Errorf("provide at least one of texts or images")
	}
	body := embedderRequest{Texts: texts, Images: images}
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, embedderBaseURL()+"/embed", bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("embedder request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		var errBody struct{ Error string `json:"error"` }
		_ = json.NewDecoder(resp.Body).Decode(&errBody)
		if errBody.Error != "" {
			return nil, fmt.Errorf("embedder (status %d): %s", resp.StatusCode, errBody.Error)
		}
		return nil, fmt.Errorf("embedder status %d", resp.StatusCode)
	}
	var out embedderResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("embedder decode: %w", err)
	}
	return out.Embeddings, nil
}
