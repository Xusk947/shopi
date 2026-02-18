package ai

import (
	"context"
	"log"
	"path"
	"strings"
)

const maxRuleSnippetLen = 2500

// ensureRuleChunksPopulated reads rules/*.md and skills/*.md from embedded FS, splits by ##,
// embeds each section and upserts into rule_chunks. Safe to call multiple times (idempotent).
func (s *Service) ensureRuleChunksPopulated(ctx context.Context) {
	dirs := []string{"rules", "skills"}
	var sections []struct {
		source string
		title  string
		snippet string
	}
	for _, dir := range dirs {
		entries, err := instructionsFS.ReadDir(dir)
		if err != nil {
			log.Printf("[ai] rule_chunks: read dir %s: %v", dir, err)
			continue
		}
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			name := e.Name()
			if !strings.HasSuffix(name, ".md") {
				continue
			}
			source := strings.TrimSuffix(name, ".md")
			fullPath := path.Join(dir, name)
			body, err := instructionsFS.ReadFile(fullPath)
			if err != nil {
				log.Printf("[ai] rule_chunks: read %s: %v", fullPath, err)
				continue
			}
			for _, sec := range splitMarkdownSections(string(body)) {
				if sec.title == "" && sec.body == "" {
					continue
				}
				snippet := sec.title + "\n" + sec.body
				if len(snippet) > maxRuleSnippetLen {
					snippet = snippet[:maxRuleSnippetLen] + "..."
				}
				sections = append(sections, struct {
					source  string
					title   string
					snippet string
				}{source: source, title: sec.title, snippet: snippet})
			}
		}
	}
	if len(sections) == 0 {
		return
	}
	texts := make([]string, len(sections))
	for i := range sections {
		texts[i] = sections[i].snippet
	}
	embeddings, err := CallEmbedder(ctx, texts, nil)
	if err != nil {
		log.Printf("[ai] rule_chunks: embedder failed: %v", err)
		return
	}
	if len(embeddings) != len(sections) {
		log.Printf("[ai] rule_chunks: embedder returned %d vectors, want %d", len(embeddings), len(sections))
		return
	}
	for i := range sections {
		vec := embeddings[i]
		if len(vec) != embeddingDim {
			continue
		}
		vecStr := formatVectorForPG(vec)
		_, err := s.db.Exec(ctx, `
			INSERT INTO rule_chunks (source, section_title, snippet, embedding)
			VALUES ($1, $2, $3, $4::vector(768))
			ON CONFLICT (source, section_title) DO UPDATE SET snippet = EXCLUDED.snippet, embedding = EXCLUDED.embedding
		`, sections[i].source, sections[i].title, sections[i].snippet, vecStr)
		if err != nil {
			log.Printf("[ai] rule_chunks: upsert %s/%s: %v", sections[i].source, sections[i].title, err)
		}
	}
	log.Printf("[ai] rule_chunks: indexed %d sections", len(sections))
}

type mdSection struct {
	title string
	body  string
}

func splitMarkdownSections(content string) []mdSection {
	parts := strings.Split(content, "\n## ")
	var out []mdSection
	for i, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		lines := strings.SplitN(p, "\n", 2)
		title := strings.TrimSpace(strings.TrimLeft(lines[0], "#"))
		var body string
		if len(lines) > 1 {
			body = strings.TrimSpace(lines[1])
		}
		if i == 0 && title == "" && body != "" {
			title = "intro"
		}
		out = append(out, mdSection{title: title, body: body})
	}
	return out
}
