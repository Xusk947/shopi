package ai

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRetrieveForChat_EmptyInputReturnsNil(t *testing.T) {
	ctx := context.Background()
	svc, err := initService()
	require.NoError(t, err)

	// Empty shopID: short-circuit before embedder, returns nil.
	result, err := svc.RetrieveForChat(ctx, "user1", "", "hello", DefaultRetrieveForChatLimits())
	require.NoError(t, err)
	require.Nil(t, result)

	// Empty message: same.
	result, err = svc.RetrieveForChat(ctx, "user1", "shop1", "", DefaultRetrieveForChatLimits())
	require.NoError(t, err)
	require.Nil(t, result)
}

func TestFormatRelevantContext_EmptyResult(t *testing.T) {
	out := FormatRelevantContext(nil, 500)
	require.Empty(t, out)

	out = FormatRelevantContext(&RetrieveForChatResult{}, 500)
	require.Empty(t, out)
}

func TestFormatRelevantContext_AllSections(t *testing.T) {
	r := &RetrieveForChatResult{
		ChatHits:    []ChatEmbeddingHit{{Type: "text", TextContent: "past message"}},
		ThemeHits:   []ThemeChunkHit{{Snippet: "page content", RouteOrKey: "/about"}},
		ProductHits: []ProductChunkHit{{Snippet: "Nike shoes", ProductID: "p1"}},
		RuleHits:    []RuleChunkHit{{Source: "mdx-and-pages", Title: "Routes", Snippet: "Use /products/[id]"}},
	}
	out := FormatRelevantContext(r, 200)
	require.Contains(t, out, "From your chat history:")
	require.Contains(t, out, "past message")
	require.Contains(t, out, "From theme/pages:")
	require.Contains(t, out, "/about")
	require.Contains(t, out, "From product catalog:")
	require.Contains(t, out, "Nike shoes")
	require.Contains(t, out, "From guidelines:")
	require.Contains(t, out, "mdx-and-pages")
}

func TestDefaultRetrieveForChatLimits(t *testing.T) {
	l := DefaultRetrieveForChatLimits()
	require.Equal(t, 3, l.Chat)
	require.Equal(t, 5, l.Theme)
	require.Equal(t, 5, l.Product)
	require.Equal(t, 5, l.Rule)
}
