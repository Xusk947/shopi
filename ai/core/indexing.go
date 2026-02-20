package core

import (
	"context"
)

// IndexThemeChunk upserts a theme chunk (page/component) with its embedding.
func IndexThemeChunk(ctx context.Context, shopID, themeID, sourceType, sourceID, routeOrKey, snippet string, embedding []float32) error {
	if len(embedding) != EmbedDim || shopID == "" || sourceType == "" || sourceID == "" {
		return nil
	}
	vecStr := formatVectorForPG(embedding)
	_, err := DB.Exec(ctx, `
		INSERT INTO theme_chunks (shop_id, theme_id, source_type, source_id, route_or_key, snippet, embedding)
		VALUES ($1, $2, $3, $4, $5, $6, $7::vector(768))
		ON CONFLICT (shop_id, source_type, source_id) DO UPDATE SET
			theme_id = EXCLUDED.theme_id,
			route_or_key = EXCLUDED.route_or_key,
			snippet = EXCLUDED.snippet,
			embedding = EXCLUDED.embedding,
			created_at = NOW()
	`, shopID, themeID, sourceType, sourceID, routeOrKey, snippet, vecStr)
	return err
}

// IndexProductChunk upserts a product chunk with its embedding.
func IndexProductChunk(ctx context.Context, shopID, productID, snippet string, embedding []float32) error {
	if len(embedding) != EmbedDim || shopID == "" || productID == "" {
		return nil
	}
	vecStr := formatVectorForPG(embedding)
	_, err := DB.Exec(ctx, `
		INSERT INTO product_chunks (shop_id, product_id, snippet, embedding)
		VALUES ($1, $2, $3, $4::vector(768))
		ON CONFLICT (shop_id, product_id) DO UPDATE SET snippet = EXCLUDED.snippet, embedding = EXCLUDED.embedding, created_at = NOW()
	`, shopID, productID, snippet, vecStr)
	return err
}

// IndexRuleChunk upserts a rule/skill chunk (global, no shop_id).
func IndexRuleChunk(ctx context.Context, source, sectionTitle, snippet string, embedding []float32) error {
	if len(embedding) != EmbedDim || source == "" || sectionTitle == "" {
		return nil
	}
	vecStr := formatVectorForPG(embedding)
	_, err := DB.Exec(ctx, `
		INSERT INTO rule_chunks (source, section_title, snippet, embedding)
		VALUES ($1, $2, $3, $4::vector(768))
		ON CONFLICT (source, section_title) DO UPDATE SET snippet = EXCLUDED.snippet, embedding = EXCLUDED.embedding, created_at = NOW()
	`, source, sectionTitle, snippet, vecStr)
	return err
}

// IndexKnowledgeChunk inserts a generic text or image chunk. shopID can be empty for global chunks.
func IndexKnowledgeChunk(ctx context.Context, shopID, kind, sourceRef, snippet string, embedding []float32) (string, error) {
	if len(embedding) != EmbedDim || (kind != "text" && kind != "image") {
		return "", nil
	}
	vecStr := formatVectorForPG(embedding)
	var id string
	err := DB.QueryRow(ctx, `
		INSERT INTO knowledge_chunks (shop_id, kind, source_ref, snippet, embedding)
		VALUES ($1, $2, $3, $4, $5::vector(768))
		RETURNING id::text
	`, nullIfEmpty(shopID), kind, nullIfEmpty(sourceRef), nullIfEmpty(snippet), vecStr).Scan(&id)
	return id, err
}

func nullIfEmpty(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}
