package flows

import (
	"context"
	"encoding/base64"

	"encore.app/media"
	"github.com/firebase/genkit/go/ai"
	"github.com/google/uuid"
)

const maxBase64Bytes = 6 * 1024 * 1024 // ~6MB base64

func resolveHistoryImages(ctx context.Context, imageIDs []string) []*ai.Part {
	if len(imageIDs) == 0 {
		return nil
	}
	var parts []*ai.Part
	for _, id := range imageIDs {
		if id == "" {
			continue
		}
		if _, err := uuid.Parse(id); err != nil {
			continue
		}
		resp, err := media.GetImageBytes(ctx, id)
		if err != nil || resp == nil || resp.Data == "" {
			continue
		}
		if len(resp.Data) > maxBase64Bytes {
			continue
		}
		if !isValidBase64(resp.Data) {
			continue
		}
		mime := resp.MimeType
		if mime == "" {
			mime = "image/jpeg"
		}
		dataURI := "data:" + mime + ";base64," + resp.Data
		parts = append(parts, ai.NewDataPart(dataURI))
	}
	return parts
}

func isValidBase64(s string) bool {
	_, err := base64.StdEncoding.DecodeString(s)
	return err == nil
}
