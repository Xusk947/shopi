package ai

import (
	"context"

	"encore.dev/beta/auth"
	"encore.dev/beta/errs"
	"encore.dev/storage/sqldb"
)

// Embed returns embeddings for the given texts and/or images via the Rust embedder service.
// Vectors are in the same 768-d space and can be stored for RAG or similarity search.
//
//encore:api auth method=POST path=/ai/embed
func (s *Service) Embed(ctx context.Context, params *EmbedParams) (*EmbedResponse, error) {
	if err := requireAuth(); err != nil {
		return nil, err
	}
	embeddings, err := CallEmbedder(ctx, params.Texts, params.Images)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "embedder call failed")
	}
	return &EmbedResponse{
		Embeddings: embeddings,
		Dimension:  768,
	}, nil
}

// GetRecentChatMessages returns the most recent user messages saved for RAG (chat_embeddings, type=text).
// Use for debugging or inspecting "last dialogue" — only user messages are stored; assistant responses and full transcript live on the client (e.g. localStorage).
//
//encore:api auth method=GET path=/ai/chat/recent
func (s *Service) GetRecentChatMessages(ctx context.Context, params *GetRecentChatMessagesParams) (*GetRecentChatMessagesResponse, error) {
	userID, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}
	limit := params.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}
	var rows *sqldb.Rows
	var err error
	if params.ShopID != "" {
		rows, err = s.db.Query(ctx, `
			SELECT text_content, created_at FROM chat_embeddings
			WHERE user_id = $1 AND shop_id = $2 AND type = 'text'
			ORDER BY created_at DESC LIMIT $3
		`, userID, params.ShopID, limit)
	} else {
		rows, err = s.db.Query(ctx, `
			SELECT text_content, created_at FROM chat_embeddings
			WHERE user_id = $1 AND type = 'text'
			ORDER BY created_at DESC LIMIT $2
		`, userID, limit)
	}
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to query chat messages")
	}
	defer rows.Close()
	var out []ChatMessageEntry
	for rows.Next() {
		var e ChatMessageEntry
		if err := rows.Scan(&e.Text, &e.CreatedAt); err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to scan row")
		}
		out = append(out, e)
	}
	return &GetRecentChatMessagesResponse{Messages: out}, nil
}

// Agent handles AI-driven shop management and creation.
//
//encore:api auth method=POST path=/ai/agent
func (s *Service) Agent(ctx context.Context, params *AgentParams) (*AgentResponse, error) {
	if err := requireAuth(); err != nil {
		return nil, err
	}

	// Backend selects the best available LLM provider automatically
	llm, err := selectAndCreateLLM(ctx)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to initialize LLM")
	}

	answer, err := runAgentOnce(ctx, llm, params.Prompt, params.ShopID, GetAgentTools(ctx, params.ShopID, nil), params.ImageIDs, "", nil, nil)
	if err != nil {
		return nil, err
	}
	return &AgentResponse{Message: answer, Success: true}, nil
}
