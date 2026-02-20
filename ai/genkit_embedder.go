package ai

import (
	"context"
	"strings"

	"encore.app/ai/core"
	gai "github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
)

const nomicEmbedderName = "nomic/rust-embed"

func registerNomicEmbedder(g *genkit.Genkit) {
	opts := &gai.EmbedderOptions{
		Dimensions: core.EmbedDim,
		Label:      "Nomic (rust-embed-service, text+image 768-d)",
		Supports: &gai.EmbedderSupports{
			Input: []string{"text", "image"},
		},
	}
	genkit.DefineEmbedder(g, nomicEmbedderName, opts, nomicEmbedFunc)
}

func nomicEmbedFunc(ctx context.Context, req *gai.EmbedRequest) (*gai.EmbedResponse, error) {
	if req == nil || len(req.Input) == 0 {
		return &gai.EmbedResponse{Embeddings: nil}, nil
	}
	var texts []string
	var images []string
	for _, doc := range req.Input {
		if doc == nil {
			continue
		}
		var docText string
		var docImage string
		for _, part := range doc.Content {
			if part == nil {
				continue
			}
			if part.IsText() || part.Kind == gai.PartData {
				docText += part.Text
			} else if part.IsMedia() && part.Text != "" && docImage == "" {
				docImage = part.Text
				break
			}
		}
		if docImage != "" {
			images = append(images, strings.TrimSpace(docImage))
		} else if t := strings.TrimSpace(docText); t != "" {
			texts = append(texts, t)
		}
	}
	if len(texts) == 0 && len(images) == 0 {
		return &gai.EmbedResponse{Embeddings: nil}, nil
	}
	emb, err := core.EmbedTextsAndImages(ctx, texts, images)
	if err != nil {
		return nil, err
	}
	out := make([]*gai.Embedding, len(emb))
	for i, v := range emb {
		out[i] = &gai.Embedding{Embedding: v}
	}
	return &gai.EmbedResponse{Embeddings: out}, nil
}
