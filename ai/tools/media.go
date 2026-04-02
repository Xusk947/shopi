package tools

import (
	"encoding/json"
	"fmt"

	"encore.app/media"
	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
)

// GetUploadURLInput is the input for get_upload_url.
type GetUploadURLInput struct {
	ShopID   string `json:"shop_id" jsonschema_description:"Shop ID (required)"`
	Filename string `json:"filename" jsonschema_description:"Original filename (e.g. image.png)"`
	MimeType string `json:"mime_type" jsonschema_description:"MIME type (e.g. image/png)"`
	FileSize int64  `json:"file_size" jsonschema_description:"File size in bytes (required)"`
}

// CompleteUploadInput is the input for complete_upload.
type CompleteUploadInput struct {
	SessionID        string  `json:"session_id" jsonschema_description:"Session ID from get_upload_url response (required)"`
	AltText          *string `json:"alt_text,omitempty" jsonschema_description:"Alt text for the image"`
	OriginalFilename *string `json:"original_filename,omitempty" jsonschema_description:"Display filename"`
}

func registerMediaTools(g *genkit.Genkit) []ai.ToolRef {
	getUploadURL := genkit.DefineTool(g, "get_upload_url",
		"Gets a presigned upload URL for a file. Use when user wants to upload an image (logo, product image). Input: shop_id, filename, file_size (required). Optional mime_type (default image/png). Returns upload_url and session_id; after client uploads to the URL, call complete_upload with session_id to get media_id for update_shop logo_url or create_product/update_product image_ids.",
		func(tc *ai.ToolContext, in GetUploadURLInput) (string, error) {
			if in.ShopID == "" || in.Filename == "" || in.FileSize <= 0 {
				return "", fmt.Errorf("shop_id, filename, and file_size are required")
			}
			if in.MimeType == "" {
				in.MimeType = "image/png"
			}
			params := &media.CreateUploadURLParams{
				ShopID:   in.ShopID,
				Filename: in.Filename,
				MimeType: in.MimeType,
				FileSize: in.FileSize,
			}
			resp, err := media.CreateUploadURL(tc.Context, params)
			if err != nil {
				return "", fmt.Errorf("create upload URL: %w", err)
			}
			b, _ := json.Marshal(map[string]string{
				"upload_url": resp.UploadURL,
				"session_id": resp.SessionID,
			})
			return string(b), nil
		},
	)

	completeUpload := genkit.DefineTool(g, "complete_upload",
		"Marks an upload as complete after the file was uploaded to the presigned URL. Input: session_id from get_upload_url. Returns media_id to use in update_shop (logo_url), create_product (image_ids), or update_product (image_ids).",
		func(tc *ai.ToolContext, in CompleteUploadInput) (string, error) {
			if in.SessionID == "" {
				return "", fmt.Errorf("session_id is required")
			}
			params := &media.CompleteUploadParams{
				SessionID:        in.SessionID,
				AltText:          in.AltText,
				OriginalFilename: in.OriginalFilename,
			}
			resp, err := media.CompleteUpload(tc.Context, params)
			if err != nil {
				return "", fmt.Errorf("complete upload: %w", err)
			}
			return fmt.Sprintf("Upload complete. media_id=%s (use this in logo_url or image_ids)", resp.Media.ID), nil
		},
	)

	return []ai.ToolRef{getUploadURL, completeUpload}
}
