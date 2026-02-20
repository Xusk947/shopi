package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"encore.app/media"
)

// GetUploadURLTool returns a presigned URL for uploading an image (for shop logo or product images).
type GetUploadURLTool struct {
	Ctx context.Context
}

func (t *GetUploadURLTool) Name() string { return "get_upload_url" }

func (t *GetUploadURLTool) Description() string {
	return "Gets a presigned upload URL for a file. Input JSON: {\"shop_id\": \"...\", \"filename\": \"image.png\", \"mime_type\": \"image/png\", \"file_size\": 12345}. Returns upload_url and session_id (use session_id with complete_upload to get media_id for update_shop logo_url or update_product image_ids)."
}

func (t *GetUploadURLTool) Call(ctx context.Context, input string) (string, error) {
	var params media.CreateUploadURLParams
	if err := json.Unmarshal([]byte(input), &params); err != nil {
		return "", fmt.Errorf("invalid input: %v", err)
	}
	if params.ShopID == "" || params.Filename == "" || params.FileSize <= 0 {
		return "", fmt.Errorf("shop_id, filename, and file_size are required")
	}
	if params.MimeType == "" {
		params.MimeType = "image/png"
	}
	resp, err := media.CreateUploadURL(t.Ctx, &params)
	if err != nil {
		return "", fmt.Errorf("failed to create upload URL: %v", err)
	}
	b, _ := json.Marshal(map[string]string{
		"upload_url": resp.UploadURL,
		"session_id": resp.SessionID,
	})
	return string(b), nil
}
