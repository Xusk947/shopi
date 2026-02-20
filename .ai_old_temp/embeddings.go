package ai

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"encore.app/media"
	"encore.dev/beta/auth"
	"encore.dev/beta/errs"
	"github.com/google/uuid"
)

const embeddingDim = 768

// SaveTextEmbeddingParams is the input for saving a text embedding (e.g. from chat).
type SaveTextEmbeddingParams struct {
	ShopID string `json:"shop_id"`
	Text   string `json:"text"`
}

// SaveTextEmbeddingResponse returns the created embedding row id.
type SaveTextEmbeddingResponse struct {
	ID string `json:"id"`
}

// SaveTextEmbedding computes the embedding for the text and stores it with user_id and shop_id.
//
//encore:api auth method=POST path=/ai/embeddings/text
func (s *Service) SaveTextEmbedding(ctx context.Context, params *SaveTextEmbeddingParams) (*SaveTextEmbeddingResponse, error) {
	userID, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}
	if params.ShopID == "" || strings.TrimSpace(params.Text) == "" {
		return nil, &errs.Error{Code: errs.InvalidArgument, Message: "shop_id and text are required"}
	}

	embeddings, err := CallEmbedder(ctx, []string{params.Text}, nil)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "embedder call failed")
	}
	if len(embeddings) != 1 || len(embeddings[0]) != embeddingDim {
		return nil, &errs.Error{Code: errs.Internal, Message: "unexpected embedding shape"}
	}

	id, err := uuid.NewV7()
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "uuid")
	}
	vecStr := formatVectorForPG(embeddings[0])
	_, err = s.db.Exec(ctx, `
		INSERT INTO chat_embeddings (id, user_id, shop_id, type, text_content, embedding, created_at)
		VALUES ($1, $2, $3, 'text', $4, $5::vector(768), NOW())
	`, id.String(), userID, params.ShopID, params.Text, vecStr)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "insert embedding")
	}
	return &SaveTextEmbeddingResponse{ID: id.String()}, nil
}

// SaveChatImageParams is the input for saving an image from chat (base64); image is stored in media and vector in ai.
type SaveChatImageParams struct {
	ShopID string `json:"shop_id"`
	Image  string `json:"image"` // base64-encoded image (optional data:image/...;base64, prefix)
}

// SaveChatImageResponse returns the media id and the embedding row id.
type SaveChatImageResponse struct {
	MediaID string `json:"media_id"`
	ID      string `json:"id"` // chat_embeddings row id
}

// SaveChatImage uploads the image to media (user/shop context), computes its embedding, and stores the vector.
//
//encore:api auth method=POST path=/ai/embeddings/image
func (s *Service) SaveChatImage(ctx context.Context, params *SaveChatImageParams) (*SaveChatImageResponse, error) {
	userID, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}
	if params.ShopID == "" || params.Image == "" {
		return nil, &errs.Error{Code: errs.InvalidArgument, Message: "shop_id and image are required"}
	}

	raw := params.Image
	if i := strings.Index(raw, ","); i >= 0 {
		raw = raw[i+1:]
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(raw))
	if err != nil {
		return nil, &errs.Error{Code: errs.InvalidArgument, Message: "invalid base64 image"}
	}
	size := int64(len(decoded))
	mimeType := "image/png"
	fileID := uuid.New().String()
	filename := "chat-" + fileID + ".png"
	if len(decoded) >= 3 && decoded[0] == 0xff && decoded[1] == 0xd8 {
		mimeType = "image/jpeg"
		filename = "chat-" + fileID + ".jpg"
	}

	uploadResp, err := media.CreateUploadURL(ctx, &media.CreateUploadURLParams{
		ShopID:   params.ShopID,
		Filename: filename,
		MimeType: mimeType,
		FileSize: size,
	})
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "create upload url")
	}

	putReq, err := http.NewRequestWithContext(ctx, http.MethodPut, uploadResp.UploadURL, bytes.NewReader(decoded))
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "upload request")
	}
	putReq.ContentLength = size
	putReq.Header.Set("Content-Type", mimeType)
	client := &http.Client{Timeout: 60 * time.Second}
	putResp, err := client.Do(putReq)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "upload put")
	}
	defer putResp.Body.Close()
	if putResp.StatusCode < 200 || putResp.StatusCode >= 300 {
		body, _ := io.ReadAll(putResp.Body)
		return nil, &errs.Error{Code: errs.Internal, Message: fmt.Sprintf("upload failed: %d %s", putResp.StatusCode, string(body))}
	}

	origName := filename
	completeResp, err := media.CompleteUpload(ctx, &media.CompleteUploadParams{
		SessionID:        uploadResp.SessionID,
		OriginalFilename: &origName,
	})
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "complete upload")
	}
	mediaID := completeResp.Media.ID

	embeddings, err := CallEmbedder(ctx, nil, []string{params.Image})
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "embedder call failed")
	}
	if len(embeddings) != 1 || len(embeddings[0]) != embeddingDim {
		return nil, &errs.Error{Code: errs.Internal, Message: "unexpected embedding shape"}
	}

	id, err := uuid.NewV7()
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "uuid")
	}
	vecStr := formatVectorForPG(embeddings[0])
	_, err = s.db.Exec(ctx, `
		INSERT INTO chat_embeddings (id, user_id, shop_id, type, media_id, embedding, created_at)
		VALUES ($1, $2, $3, 'image', $4, $5::vector(768), NOW())
	`, id.String(), userID, params.ShopID, mediaID, vecStr)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "insert embedding")
	}
	return &SaveChatImageResponse{MediaID: mediaID, ID: id.String()}, nil
}

// chatDedupWindow is the interval during which duplicate messages (same user/shop/text) are not re-indexed.
const chatDedupWindow = "2 minutes"

// saveChatMessageForRAG embeds the text and inserts into chat_embeddings (for RAG).
// Skips insert if the same user_id/shop_id/text_content was already stored within chatDedupWindow (deduplication).
// Used from ChatWS when we have userID (e.g. from validated token). Does not check auth.
func (s *Service) saveChatMessageForRAG(ctx context.Context, userID, shopID, text string) error {
	if userID == "" || shopID == "" || strings.TrimSpace(text) == "" {
		return nil
	}
	var exists int
	err := s.db.QueryRow(ctx, `
		SELECT 1 FROM chat_embeddings
		WHERE user_id = $1 AND shop_id = $2 AND type = 'text' AND text_content = $3
		  AND created_at > NOW() - INTERVAL '`+chatDedupWindow+`'
		LIMIT 1
	`).Scan(&exists)
	if err == nil {
		return nil // duplicate within window, skip
	}
	if err != sql.ErrNoRows {
		return nil // DB error: do not fail chat
	}
	embeddings, err := CallEmbedder(ctx, []string{text}, nil)
	if err != nil || len(embeddings) != 1 || len(embeddings[0]) != embeddingDim {
		return nil // do not fail the chat flow on embedder errors
	}
	id, err := uuid.NewV7()
	if err != nil {
		return nil
	}
	vecStr := formatVectorForPG(embeddings[0])
	_, err = s.db.Exec(ctx, `
		INSERT INTO chat_embeddings (id, user_id, shop_id, type, text_content, embedding, created_at)
		VALUES ($1, $2, $3, 'text', $4, $5::vector(768), NOW())
	`, id.String(), userID, shopID, text, vecStr)
	return err // caller may log; do not fail WS
}

// formatVectorForPG returns a string in pgvector text format: "[x,y,z,...]"
func formatVectorForPG(v []float32) string {
	b := make([]byte, 0, 768*8+2)
	b = append(b, '[')
	for i, x := range v {
		if i > 0 {
			b = append(b, ',')
		}
		b = strconv.AppendFloat(b, float64(x), 'g', -1, 32)
	}
	b = append(b, ']')
	return string(b)
}
