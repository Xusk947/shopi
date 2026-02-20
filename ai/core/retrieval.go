package core

import (
	"context"
	"database/sql"

	"encore.dev/storage/sqldb"
)

// ThemeChunkHit is one row from similarity search over theme_chunks.
type ThemeChunkHit struct {
	Snippet    string `json:"snippet"`
	RouteOrKey string `json:"route_or_key"`
	SourceType string `json:"source_type"`
}

// ProductChunkHit is one row from similarity search over product_chunks.
type ProductChunkHit struct {
	Snippet   string `json:"snippet"`
	ProductID string `json:"product_id"`
}

// RuleChunkHit is one row from similarity search over rule_chunks.
type RuleChunkHit struct {
	Source  string `json:"source"`
	Title   string `json:"section_title"`
	Snippet string `json:"snippet"`
}

// KnowledgeChunkHit is one row from similarity search over knowledge_chunks.
type KnowledgeChunkHit struct {
	ID         string  `json:"id"`
	Kind       string  `json:"kind"`
	SourceRef  *string `json:"source_ref,omitempty"`
	Snippet    *string `json:"snippet,omitempty"`
	Similarity float64 `json:"similarity"`
}

func searchThemeChunks(ctx context.Context, shopID string, vec []float32, limit int) ([]ThemeChunkHit, error) {
	if shopID == "" || limit <= 0 || len(vec) != EmbedDim {
		return nil, nil
	}
	if limit > 50 {
		limit = 50
	}
	vecStr := formatVectorForPG(vec)
	rows, err := DB.Query(ctx, `
		SELECT snippet, route_or_key, source_type
		FROM theme_chunks
		WHERE shop_id = $1
		ORDER BY embedding <=> $2::vector(768)
		LIMIT $3
	`, shopID, vecStr, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ThemeChunkHit
	for rows.Next() {
		var h ThemeChunkHit
		if err := rows.Scan(&h.Snippet, &h.RouteOrKey, &h.SourceType); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

func searchProductChunks(ctx context.Context, shopID string, vec []float32, limit int) ([]ProductChunkHit, error) {
	if shopID == "" || limit <= 0 || len(vec) != EmbedDim {
		return nil, nil
	}
	if limit > 50 {
		limit = 50
	}
	vecStr := formatVectorForPG(vec)
	rows, err := DB.Query(ctx, `
		SELECT snippet, product_id
		FROM product_chunks
		WHERE shop_id = $1
		ORDER BY embedding <=> $2::vector(768)
		LIMIT $3
	`, shopID, vecStr, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ProductChunkHit
	for rows.Next() {
		var h ProductChunkHit
		if err := rows.Scan(&h.Snippet, &h.ProductID); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

func searchRuleChunks(ctx context.Context, vec []float32, limit int) ([]RuleChunkHit, error) {
	if limit <= 0 || len(vec) != EmbedDim {
		return nil, nil
	}
	if limit > 50 {
		limit = 50
	}
	vecStr := formatVectorForPG(vec)
	rows, err := DB.Query(ctx, `
		SELECT source, section_title, snippet
		FROM rule_chunks
		ORDER BY embedding <=> $1::vector(768)
		LIMIT $2
	`, vecStr, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []RuleChunkHit
	for rows.Next() {
		var h RuleChunkHit
		if err := rows.Scan(&h.Source, &h.Title, &h.Snippet); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

func searchKnowledgeChunks(ctx context.Context, shopID *string, vec []float32, limit int) ([]KnowledgeChunkHit, error) {
	if limit <= 0 || len(vec) != EmbedDim {
		return nil, nil
	}
	if limit > 50 {
		limit = 50
	}
	vecStr := formatVectorForPG(vec)
	var rows *sqldb.Rows
	var err error
	if shopID != nil && *shopID != "" {
		rows, err = DB.Query(ctx, `
			SELECT id, kind, source_ref, snippet, 1 - (embedding <=> $2::vector(768)) AS sim
			FROM knowledge_chunks
			WHERE shop_id = $1
			ORDER BY embedding <=> $2::vector(768)
			LIMIT $3
		`, *shopID, vecStr, limit)
	} else {
		rows, err = DB.Query(ctx, `
			SELECT id, kind, source_ref, snippet, 1 - (embedding <=> $1::vector(768)) AS sim
			FROM knowledge_chunks
			WHERE shop_id IS NULL
			ORDER BY embedding <=> $1::vector(768)
			LIMIT $2
		`, vecStr, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []KnowledgeChunkHit
	for rows.Next() {
		var h KnowledgeChunkHit
		var sourceRef, snippet sql.NullString
		if err := rows.Scan(&h.ID, &h.Kind, &sourceRef, &snippet, &h.Similarity); err != nil {
			return nil, err
		}
		if sourceRef.Valid {
			h.SourceRef = &sourceRef.String
		}
		if snippet.Valid {
			h.Snippet = &snippet.String
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

// RAGHits holds retrieved chunks for building context.
type RAGHits struct {
	Theme     []ThemeChunkHit     `json:"theme,omitempty"`
	Product   []ProductChunkHit   `json:"product,omitempty"`
	Rule      []RuleChunkHit      `json:"rule,omitempty"`
	Knowledge []KnowledgeChunkHit `json:"knowledge,omitempty"`
}

// RetrieveForRAG embeds the query and runs similarity search across theme, product, rule, and knowledge chunks.
// shopID can be empty for rule-only search.
func RetrieveForRAG(ctx context.Context, shopID, query string, limits RAGLimits) (*RAGHits, error) {
	if query == "" {
		return nil, nil
	}
	embeddings, err := EmbedTexts(ctx, []string{query})
	if err != nil || len(embeddings) != 1 || len(embeddings[0]) != EmbedDim {
		return nil, err
	}
	vec := embeddings[0]
	if limits.Theme <= 0 {
		limits.Theme = 5
	}
	if limits.Product <= 0 {
		limits.Product = 5
	}
	if limits.Rule <= 0 {
		limits.Rule = 5
	}
	if limits.Knowledge <= 0 {
		limits.Knowledge = 10
	}
	var shopPtr *string
	if shopID != "" {
		shopPtr = &shopID
	}
	theme, _ := searchThemeChunks(ctx, shopID, vec, limits.Theme)
	product, _ := searchProductChunks(ctx, shopID, vec, limits.Product)
	rule, _ := searchRuleChunks(ctx, vec, limits.Rule)
	knowledge, _ := searchKnowledgeChunks(ctx, shopPtr, vec, limits.Knowledge)
	return &RAGHits{Theme: theme, Product: product, Rule: rule, Knowledge: knowledge}, nil
}

// RAGLimits defines how many hits to return per source.
type RAGLimits struct {
	Theme     int `json:"theme"`
	Product   int `json:"product"`
	Rule      int `json:"rule"`
	Knowledge int `json:"knowledge"`
}

// DefaultRAGLimits returns default limits.
func DefaultRAGLimits() RAGLimits {
	return RAGLimits{Theme: 5, Product: 5, Rule: 5, Knowledge: 10}
}

// FormatRAGContext builds a single string from RAGHits for inclusion in the system prompt (maxChars caps total length).
func FormatRAGContext(h *RAGHits, maxChars int) string {
	if h == nil || maxChars <= 0 {
		return ""
	}
	var b []byte
	appendSection := func(title string, lines []string) {
		if len(lines) == 0 {
			return
		}
		b = append(b, "\n"+title+"\n"...)
		for _, s := range lines {
			b = append(b, "- "...)
			b = append(b, truncate(s, maxChars/4)...)
			b = append(b, "\n"...)
		}
	}
	if len(h.Theme) > 0 {
		var lines []string
		for i := range h.Theme {
			lines = append(lines, "["+h.Theme[i].RouteOrKey+"] "+h.Theme[i].Snippet)
		}
		appendSection("From theme/pages:", lines)
	}
	if len(h.Product) > 0 {
		var lines []string
		for i := range h.Product {
			lines = append(lines, h.Product[i].Snippet)
		}
		appendSection("From products:", lines)
	}
	if len(h.Rule) > 0 {
		var lines []string
		for i := range h.Rule {
			lines = append(lines, "["+h.Rule[i].Source+"/"+h.Rule[i].Title+"] "+h.Rule[i].Snippet)
		}
		appendSection("From guidelines:", lines)
	}
	if len(h.Knowledge) > 0 {
		var lines []string
		for i := range h.Knowledge {
			if h.Knowledge[i].Snippet != nil {
				lines = append(lines, *h.Knowledge[i].Snippet)
			}
		}
		appendSection("From knowledge base:", lines)
	}
	if len(b) > maxChars {
		b = b[:maxChars]
		b = append(b, "..."...)
	}
	return string(b)
}

func truncate(s string, maxLen int) string {
	if maxLen <= 0 || len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
