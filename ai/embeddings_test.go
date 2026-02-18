package ai

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSaveChatMessageForRAG_EmptyInput_NoOp(t *testing.T) {
	ctx := context.Background()
	svc, err := initService()
	require.NoError(t, err)

	// Empty inputs: must return nil and not panic (no embedder/DB calls for insert).
	err = svc.saveChatMessageForRAG(ctx, "", "shop1", "hello")
	require.NoError(t, err)

	err = svc.saveChatMessageForRAG(ctx, "user1", "", "hello")
	require.NoError(t, err)

	err = svc.saveChatMessageForRAG(ctx, "user1", "shop1", "   \n  ")
	require.NoError(t, err)
}
