package media

import (
	"bytes"
	"context"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"path/filepath"
	"strings"
	"time"

	"encore.dev/beta/errs"
	"encore.dev/storage/objects"
	"github.com/deepteams/webp"
	"github.com/google/uuid"
	"github.com/nfnt/resize"
)

func (s *Service) processAndSaveMedia(ctx context.Context, mediaID, shopID, storageKey string, attrs *objects.ObjectAttrs, altText *string, originalFilename *string) (*MediaFile, error) {
	reader := MediaOriginals.Download(ctx, storageKey)
	defer reader.Close()

	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to read uploaded file")
	}

	img, format, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, errs.WrapCode(err, errs.InvalidArgument, "invalid image format")
	}

	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	var webpKey *string
	if format != "webp" {
		convertedKey := strings.TrimSuffix(storageKey, filepath.Ext(storageKey)) + ".webp"

		var webpBuf bytes.Buffer
		err = webp.Encode(&webpBuf, img, &webp.EncoderOptions{Quality: 85})
		if err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to convert to webp")
		}

		writer := MediaCache.Upload(ctx, convertedKey)
		_, err = writer.Write(webpBuf.Bytes())
		if err != nil {
			writer.Abort(err)
			return nil, errs.WrapCode(err, errs.Internal, "failed to upload webp")
		}
		if err := writer.Close(); err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to finalize webp upload")
		}

		webpKey = &convertedKey
	}

	mimeType := "image/" + format
	if attrs.ContentType != "" {
		mimeType = attrs.ContentType
	}

	filename := filepath.Base(storageKey)
	if originalFilename != nil && *originalFilename != "" {
		filename = *originalFilename
	}
	now := time.Now()

	media := &MediaFile{
		ID:               mediaID,
		ShopID:           shopID,
		OriginalFilename: filename,
		MimeType:         mimeType,
		FileSizeBytes:    attrs.Size,
		Width:            &width,
		Height:           &height,
		StorageKey:       storageKey,
		WebpStorageKey:   webpKey,
		AltText:          altText,
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	_, err = s.db.Exec(ctx, `
		INSERT INTO media_files (id, shop_id, original_filename, mime_type, file_size_bytes, width, height, storage_key, webp_storage_key, alt_text, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`, media.ID, media.ShopID, media.OriginalFilename, media.MimeType, media.FileSizeBytes, media.Width, media.Height, media.StorageKey, media.WebpStorageKey, media.AltText, media.CreatedAt, media.UpdatedAt)

	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to save media metadata")
	}

	if webpKey != nil {
		media.URL = MediaCache.PublicURL(*webpKey).String()
	} else {
		media.URL = MediaCache.PublicURL(storageKey).String()
	}

	return media, nil
}

type TransformParams struct {
	Width  int
	Height int
	Fit    string // cover, contain, fill
}

// getOrCreateTransformedCacheKey returns the MediaCache storage key for a transformed image,
// creating and caching it if it doesn't exist yet.
func (s *Service) getOrCreateTransformedCacheKey(ctx context.Context, media *MediaFile, params TransformParams) (string, error) {
	paramsStr := fmt.Sprintf("w=%d&h=%d&fit=%s", params.Width, params.Height, params.Fit)

	var cached MediaCacheEntry
	err := s.db.QueryRow(ctx, `
		SELECT id, media_id, transform_params, storage_key, file_size_bytes, width, height, created_at
		FROM media_cache
		WHERE media_id = $1 AND transform_params = $2
	`, media.ID, paramsStr).Scan(&cached.ID, &cached.MediaID, &cached.TransformParams, &cached.StorageKey, &cached.FileSizeBytes, &cached.Width, &cached.Height, &cached.CreatedAt)

	if err == nil {
		return cached.StorageKey, nil
	}

	sourceKey := media.StorageKey
	if media.WebpStorageKey != nil {
		sourceKey = *media.WebpStorageKey
	}

	reader := MediaCache.Download(ctx, sourceKey)
	defer reader.Close()

	data, err := io.ReadAll(reader)
	if err != nil {
		return "", errs.WrapCode(err, errs.Internal, "failed to read source image")
	}

	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return "", errs.WrapCode(err, errs.Internal, "failed to decode source image")
	}

	var resized image.Image
	switch params.Fit {
	case "contain":
		resized = resize.Thumbnail(uint(params.Width), uint(params.Height), img, resize.Lanczos3)
	case "cover":
		resized = resizeCover(img, params.Width, params.Height)
	default: // fill
		resized = resize.Resize(uint(params.Width), uint(params.Height), img, resize.Lanczos3)
	}

	var webpBuf bytes.Buffer
	if err = webp.Encode(&webpBuf, resized, &webp.EncoderOptions{Quality: 85}); err != nil {
		return "", errs.WrapCode(err, errs.Internal, "failed to encode transformed image")
	}

	cacheKey := fmt.Sprintf("cache/%s/%s.webp", media.ID, paramsStr)

	writer := MediaCache.Upload(ctx, cacheKey)
	if _, err = writer.Write(webpBuf.Bytes()); err != nil {
		writer.Abort(err)
		return "", errs.WrapCode(err, errs.Internal, "failed to upload transformed image")
	}
	if err = writer.Close(); err != nil {
		return "", errs.WrapCode(err, errs.Internal, "failed to finalize transformed upload")
	}

	cacheID, _ := uuid.NewV7()
	bounds := resized.Bounds()
	w := bounds.Dx()
	h := bounds.Dy()

	if _, err = s.db.Exec(ctx, `
		INSERT INTO media_cache (id, media_id, transform_params, storage_key, file_size_bytes, width, height, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, cacheID.String(), media.ID, paramsStr, cacheKey, int64(webpBuf.Len()), w, h, time.Now()); err != nil {
		return "", errs.WrapCode(err, errs.Internal, "failed to save cache entry")
	}

	return cacheKey, nil
}

// getOrCreateTransformedImage is kept for callers that need a public URL (e.g. GetImageURL).
func (s *Service) getOrCreateTransformedImage(ctx context.Context, media *MediaFile, params TransformParams) (string, error) {
	key, err := s.getOrCreateTransformedCacheKey(ctx, media, params)
	if err != nil {
		return "", err
	}
	return MediaCache.PublicURL(key).String(), nil
}

func resizeCover(img image.Image, targetW, targetH int) image.Image {
	srcBounds := img.Bounds()
	srcW := srcBounds.Dx()
	srcH := srcBounds.Dy()

	srcRatio := float64(srcW) / float64(srcH)
	targetRatio := float64(targetW) / float64(targetH)

	var newW, newH uint
	if srcRatio > targetRatio {
		newH = uint(targetH)
		newW = uint(float64(targetH) * srcRatio)
	} else {
		newW = uint(targetW)
		newH = uint(float64(targetW) / srcRatio)
	}

	resized := resize.Resize(newW, newH, img, resize.Lanczos3)

	bounds := resized.Bounds()
	offsetX := (bounds.Dx() - targetW) / 2
	offsetY := (bounds.Dy() - targetH) / 2

	cropped := image.NewRGBA(image.Rect(0, 0, targetW, targetH))
	for y := 0; y < targetH; y++ {
		for x := 0; x < targetW; x++ {
			cropped.Set(x, y, resized.At(x+offsetX, y+offsetY))
		}
	}

	return cropped
}
