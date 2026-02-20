package ai

import (
	"context"
	"database/sql"
	"strings"

	"encore.dev/storage/sqldb"
)

// ChatEmbeddingHit is one row from similarity search over chat_embeddings.
type ChatEmbeddingHit struct {
	ID          string
	Type        string // "text" | "image"
	TextContent string
	MediaID     *string
}

// SearchChatEmbeddings runs similarity search over chat_embeddings by query embedding.
// When userID is set, filters by user_id and shop_id; when userID is empty, filters only by shop_id (e.g. for WS without auth).
// Uses cosine distance (<=>). Returns up to limit hits.
func (s *Service) SearchChatEmbeddings(ctx context.Context, userID, shopID string, queryEmbedding []float32, limit int) ([]ChatEmbeddingHit, error) {
	if limit <= 0 {
		limit = 5
	}
	if limit > 20 {
		limit = 20
	}
	if len(queryEmbedding) != embeddingDim {
		return nil, nil
	}
	if shopID == "" {
		return nil, nil
	}
	vecStr := formatVectorForPG(queryEmbedding)
	var rows *sqldb.Rows
	var err error
	if userID != "" {
		rows, err = s.db.Query(ctx, `
			SELECT id, type, text_content, media_id
			FROM chat_embeddings
			WHERE user_id = $1 AND shop_id = $2
			ORDER BY embedding <=> $3::vector(768)
			LIMIT $4
		`, userID, shopID, vecStr, limit)
	} else {
		rows, err = s.db.Query(ctx, `
			SELECT id, type, text_content, media_id
			FROM chat_embeddings
			WHERE shop_id = $1
			ORDER BY embedding <=> $2::vector(768)
			LIMIT $3
		`, shopID, vecStr, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ChatEmbeddingHit
	for rows.Next() {
		var h ChatEmbeddingHit
		var textContent, mediaID sql.NullString
		if err := rows.Scan(&h.ID, &h.Type, &textContent, &mediaID); err != nil {
			return nil, err
		}
		if textContent.Valid {
			h.TextContent = textContent.String
		}
		if mediaID.Valid {
			h.MediaID = &mediaID.String
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

// ThemeChunkHit is one row from similarity search over theme_chunks.
type ThemeChunkHit struct {
	Snippet     string
	RouteOrKey  string
	SourceType  string
}

// ProductChunkHit is one row from similarity search over product_chunks.
type ProductChunkHit struct {
	Snippet   string
	ProductID string
}

// RuleChunkHit is one row from similarity search over rule_chunks (global, no shop_id).
type RuleChunkHit struct {
	Source  string
	Title   string
	Snippet string
}

// SearchThemeChunks runs similarity search over theme_chunks for a shop. Uses cosine distance (<=>).
func (s *Service) SearchThemeChunks(ctx context.Context, shopID string, queryEmbedding []float32, limit int) ([]ThemeChunkHit, error) {
	if shopID == "" || limit <= 0 || len(queryEmbedding) != embeddingDim {
		return nil, nil
	}
	if limit > 20 {
		limit = 20
	}
	vecStr := formatVectorForPG(queryEmbedding)
	rows, err := s.db.Query(ctx, `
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

// SearchProductChunks runs similarity search over product_chunks for a shop. Uses cosine distance (<=>).
func (s *Service) SearchProductChunks(ctx context.Context, shopID string, queryEmbedding []float32, limit int) ([]ProductChunkHit, error) {
	if shopID == "" || limit <= 0 || len(queryEmbedding) != embeddingDim {
		return nil, nil
	}
	if limit > 20 {
		limit = 20
	}
	vecStr := formatVectorForPG(queryEmbedding)
	rows, err := s.db.Query(ctx, `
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

// SearchRuleChunks runs similarity search over rule_chunks (no shop filter; rules are global).
func (s *Service) SearchRuleChunks(ctx context.Context, queryEmbedding []float32, limit int) ([]RuleChunkHit, error) {
	if limit <= 0 || len(queryEmbedding) != embeddingDim {
		return nil, nil
	}
	if limit > 20 {
		limit = 20
	}
	vecStr := formatVectorForPG(queryEmbedding)
	rows, err := s.db.Query(ctx, `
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

// RetrieveForChatLimits defines how many hits to return per source (chat, theme, product, rule).
type RetrieveForChatLimits struct {
	Chat    int
	Theme   int
	Product int
	Rule    int
}

// DefaultRetrieveForChatLimits returns default limits (3, 5, 5, 5).
func DefaultRetrieveForChatLimits() RetrieveForChatLimits {
	return RetrieveForChatLimits{Chat: 3, Theme: 5, Product: 5, Rule: 5}
}

// RetrieveForChatResult holds all retrieved hits for building the RAG context block.
type RetrieveForChatResult struct {
	ChatHits    []ChatEmbeddingHit
	ThemeHits   []ThemeChunkHit
	ProductHits []ProductChunkHit
	RuleHits    []RuleChunkHit
}

// RetrieveForChat runs one embedder call for userMessage, then similarity search over chat_embeddings, theme_chunks, product_chunks.
// All queries are filtered by shop_id (and chat by user_id when set). Returns nil result and nil error on embedder/empty message.
func (s *Service) RetrieveForChat(ctx context.Context, userID, shopID, userMessage string, limits RetrieveForChatLimits) (*RetrieveForChatResult, error) {
	if shopID == "" || strings.TrimSpace(userMessage) == "" {
		return nil, nil
	}
	embeddings, err := CallEmbedder(ctx, []string{userMessage}, nil)
	if err != nil || len(embeddings) != 1 || len(embeddings[0]) != embeddingDim {
		return nil, err
	}
	vec := embeddings[0]
	if limits.Chat <= 0 {
		limits.Chat = 3
	}
	if limits.Theme <= 0 {
		limits.Theme = 5
	}
	if limits.Product <= 0 {
		limits.Product = 5
	}
	if limits.Rule <= 0 {
		limits.Rule = 5
	}
	chatHits, _ := s.SearchChatEmbeddings(ctx, userID, shopID, vec, limits.Chat)
	themeHits, _ := s.SearchThemeChunks(ctx, shopID, vec, limits.Theme)
	productHits, _ := s.SearchProductChunks(ctx, shopID, vec, limits.Product)
	ruleHits, _ := s.SearchRuleChunks(ctx, vec, limits.Rule)
	return &RetrieveForChatResult{
		ChatHits:    chatHits,
		ThemeHits:   themeHits,
		ProductHits: productHits,
		RuleHits:    ruleHits,
	}, nil
}

// FormatRelevantContext builds one "Relevant context" block from RetrieveForChatResult.
// MaxCharsPerSection caps each section (chat, theme, product) to avoid blowing context.
func FormatRelevantContext(r *RetrieveForChatResult, maxCharsPerSection int) string {
	if r == nil || maxCharsPerSection <= 0 {
		return ""
	}
	var b strings.Builder
	if len(r.ChatHits) > 0 {
		b.WriteString(FormatChatHitsForContext(r.ChatHits, maxCharsPerSection))
	}
	if len(r.ThemeHits) > 0 {
		b.WriteString(formatThemeHitsForContext(r.ThemeHits, maxCharsPerSection))
	}
	if len(r.ProductHits) > 0 {
		b.WriteString(formatProductHitsForContext(r.ProductHits, maxCharsPerSection))
	}
	if len(r.RuleHits) > 0 {
		b.WriteString(formatRuleHitsForContext(r.RuleHits, maxCharsPerSection))
	}
	return b.String()
}

func formatRuleHitsForContext(hits []RuleChunkHit, maxChars int) string {
	if len(hits) == 0 || maxChars <= 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\nFrom guidelines:\n")
	remaining := maxChars - b.Len()
	for i := range hits {
		if remaining <= 0 {
			break
		}
		h := &hits[i]
		line := "- [" + h.Source + "/" + h.Title + "] " + truncateForContext(h.Snippet, remaining-30) + "\n"
		if len(line) > remaining {
			line = line[:remaining] + "\n"
		}
		b.WriteString(line)
		remaining -= len(line)
	}
	return b.String()
}

func formatThemeHitsForContext(hits []ThemeChunkHit, maxChars int) string {
	if len(hits) == 0 || maxChars <= 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\nFrom theme/pages:\n")
	remaining := maxChars - b.Len()
	for i := range hits {
		if remaining <= 0 {
			break
		}
		h := &hits[i]
		line := "- [" + h.RouteOrKey + "] " + truncateForContext(h.Snippet, remaining-20) + "\n"
		if len(line) > remaining {
			line = line[:remaining] + "\n"
		}
		b.WriteString(line)
		remaining -= len(line)
	}
	return b.String()
}

func formatProductHitsForContext(hits []ProductChunkHit, maxChars int) string {
	if len(hits) == 0 || maxChars <= 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\nFrom product catalog:\n")
	remaining := maxChars - b.Len()
	for i := range hits {
		if remaining <= 0 {
			break
		}
		h := &hits[i]
		line := "- " + truncateForContext(h.Snippet, remaining-5) + "\n"
		if len(line) > remaining {
			line = line[:remaining] + "\n"
		}
		b.WriteString(line)
		remaining -= len(line)
	}
	return b.String()
}

func truncateForContext(s string, maxLen int) string {
	if maxLen <= 0 || len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

// FormatChatHitsForContext turns chat embedding hits into a short block for the system prompt.
// MaxChars caps total length to avoid blowing context.
func FormatChatHitsForContext(hits []ChatEmbeddingHit, maxChars int) string {
	if len(hits) == 0 || maxChars <= 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\nFrom your chat history:\n")
	remaining := maxChars - b.Len()
	for i := range hits {
		if remaining <= 0 {
			break
		}
		h := &hits[i]
		var line string
		if h.Type == "text" && h.TextContent != "" {
			line = "- " + h.TextContent + "\n"
		} else if h.Type == "image" {
			line = "- [image]\n"
		} else {
			continue
		}
		if len(line) > remaining {
			line = line[:remaining] + "\n"
		}
		b.WriteString(line)
		remaining -= len(line)
	}
	return b.String()
}
