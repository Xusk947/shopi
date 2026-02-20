package ai

import (
	"context"

	"encore.app/ai/core"
)

// EmbedParams is the request for embedding text and/or images.
type EmbedParams struct {
	Texts  []string `json:"texts,omitempty"`  // Texts to embed (passage prefix applied by embedder).
	Images []string `json:"images,omitempty"` // Base64-encoded images (optional data:image/...;base64, prefix).
}

// EmbedResponse returns 768-d vectors (same space for text and images).
type EmbedResponse struct {
	Embeddings [][]float32 `json:"embeddings"`
	Dimension  int         `json:"dimension"`
}

// Embed returns embeddings for the given texts and/or images via rust-embed-service.
//
//encore:api public method=POST path=/ai/embed
func (s *Service) Embed(ctx context.Context, p *EmbedParams) (*EmbedResponse, error) {
	if p == nil || (len(p.Texts) == 0 && len(p.Images) == 0) {
		return &EmbedResponse{Embeddings: nil, Dimension: core.EmbedDim}, nil
	}
	emb, err := core.EmbedTextsAndImages(ctx, p.Texts, p.Images)
	if err != nil {
		return nil, err
	}
	return &EmbedResponse{Embeddings: emb, Dimension: core.EmbedDim}, nil
}

// RAGRetrieveParams is the request for RAG retrieval.
type RAGRetrieveParams struct {
	ShopID string     `json:"shop_id,omitempty"`
	Query string     `json:"query"`
	Limits *RAGLimits `json:"limits,omitempty"`
}

// RAGLimits is the number of hits per source (optional).
type RAGLimits struct {
	Theme     int `json:"theme,omitempty"`
	Product   int `json:"product,omitempty"`
	Rule      int `json:"rule,omitempty"`
	Knowledge int `json:"knowledge,omitempty"`
}

// RAGRetrieveResponse returns similar chunks from theme, product, rule, and knowledge tables.
type RAGRetrieveResponse struct {
	Theme     []core.ThemeChunkHit     `json:"theme,omitempty"`
	Product   []core.ProductChunkHit   `json:"product,omitempty"`
	Rule      []core.RuleChunkHit      `json:"rule,omitempty"`
	Knowledge []core.KnowledgeChunkHit `json:"knowledge,omitempty"`
}

// RAGRetrieve embeds the query and returns similar chunks from the RAG database.
//
//encore:api public method=POST path=/ai/rag/retrieve
func (s *Service) RAGRetrieve(ctx context.Context, p *RAGRetrieveParams) (*RAGRetrieveResponse, error) {
	if p.Query == "" {
		return &RAGRetrieveResponse{}, nil
	}
	limits := core.DefaultRAGLimits()
	if p.Limits != nil {
		if p.Limits.Theme > 0 {
			limits.Theme = p.Limits.Theme
		}
		if p.Limits.Product > 0 {
			limits.Product = p.Limits.Product
		}
		if p.Limits.Rule > 0 {
			limits.Rule = p.Limits.Rule
		}
		if p.Limits.Knowledge > 0 {
			limits.Knowledge = p.Limits.Knowledge
		}
	}
	hits, err := core.RetrieveForRAG(ctx, p.ShopID, p.Query, limits)
	if err != nil {
		return nil, err
	}
	if hits == nil {
		return &RAGRetrieveResponse{}, nil
	}
	return &RAGRetrieveResponse{
		Theme:     hits.Theme,
		Product:   hits.Product,
		Rule:      hits.Rule,
		Knowledge: hits.Knowledge,
	}, nil
}
