package media

import (
	"context"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"encore.dev/beta/errs"
	"encore.dev/storage/sqldb"
)

const imgCacheControl = "public, max-age=31536000, immutable"

// GetMedia retrieves media file metadata by ID.
//
//encore:api public method=GET path=/media/files/:mediaID
func (s *Service) GetMedia(ctx context.Context, mediaID string) (*MediaFile, error) {
	media, err := s.getMediaByID(ctx, mediaID)
	if err != nil {
		return nil, err
	}

	if media.WebpStorageKey != nil {
		media.URL = MediaCache.PublicURL(*media.WebpStorageKey).String()
	} else {
		media.URL = MediaCache.PublicURL(media.StorageKey).String()
	}

	return media, nil
}

type GetImageURLParams struct {
	Width  int    `query:"w"`
	Height int    `query:"h"`
	Fit    string `query:"fit"` // cover, contain, fill
}

type GetImageURLResponse struct {
	URL string `json:"url"`
}

// GetImageURL returns a CDN URL for an image with optional transformations.
// If width/height are specified, returns a transformed version cached in S3.
//
//encore:api public method=GET path=/media/files/:mediaID/url
func (s *Service) GetImageURL(ctx context.Context, mediaID string, params *GetImageURLParams) (*GetImageURLResponse, error) {
	media, err := s.getMediaByID(ctx, mediaID)
	if err != nil {
		return nil, err
	}

	if params.Width == 0 && params.Height == 0 {
		var url string
		if media.WebpStorageKey != nil {
			url = MediaCache.PublicURL(*media.WebpStorageKey).String()
		} else {
			url = MediaCache.PublicURL(media.StorageKey).String()
		}
		return &GetImageURLResponse{URL: url}, nil
	}

	if params.Fit == "" {
		params.Fit = "cover"
	}

	transformedURL, err := s.getOrCreateTransformedImage(ctx, media, TransformParams{
		Width:  params.Width,
		Height: params.Height,
		Fit:    params.Fit,
	})
	if err != nil {
		return nil, err
	}

	return &GetImageURLResponse{URL: transformedURL}, nil
}

// ServeImage streams an image from storage directly to the client.
// For transforms (?w=&h=&fit=) a redirect to the cached version is used.
//
//encore:api public raw method=GET path=/cdn/:mediaID
func (s *Service) ServeImage(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	mediaID := req.PathValue("mediaID")
	if mediaID == "" {
		// Raw endpoint: PathValue may be empty, so extract the ID from the path manually.
		path := strings.TrimPrefix(req.URL.Path, "/cdn/")
		if i := strings.Index(path, "?"); i >= 0 {
			path = path[:i]
		}
		mediaID = strings.Trim(path, "/")
	}
	if mediaID == "" {
		errs.HTTPError(w, &errs.Error{Code: errs.InvalidArgument, Message: "media ID required"})
		return
	}

	media, err := s.getMediaByID(ctx, mediaID)
	if err != nil {
		errs.HTTPError(w, err)
		return
	}

	widthStr := req.URL.Query().Get("w")
	heightStr := req.URL.Query().Get("h")
	fit := req.URL.Query().Get("fit")
	width, _ := strconv.Atoi(widthStr)
	height, _ := strconv.Atoi(heightStr)

	// Redirect to cached transform URL when dimensions are requested.
	if width > 0 || height > 0 {
		if fit == "" {
			fit = "cover"
		}
		transformedURL, err := s.getOrCreateTransformedImage(ctx, media, TransformParams{
			Width:  width,
			Height: height,
			Fit:    fit,
		})
		if err != nil {
			errs.HTTPError(w, err)
			return
		}
		http.Redirect(w, req, transformedURL, http.StatusFound)
		return
	}

	// Stream the original file directly from MediaOriginals.
	// We always have the original -  it was uploaded there during CompleteUpload.
	r := MediaOriginals.Download(ctx, media.StorageKey)
	defer r.Close()

	data, err := io.ReadAll(r)
	if err != nil {
		errs.HTTPError(w, &errs.Error{Code: errs.Internal, Message: "failed to read image"})
		return
	}

	mimeType := media.MimeType
	if mimeType == "" || !strings.HasPrefix(mimeType, "image/") {
		mimeType = "image/jpeg"
	}

	w.Header().Set("Content-Type", mimeType)
	w.Header().Set("Cache-Control", imgCacheControl)
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

// DeleteMedia deletes a media file and all its cached variants.
//
//encore:api auth method=DELETE path=/media/files/:mediaID
func (s *Service) DeleteMedia(ctx context.Context, mediaID string) error {
	media, err := s.getMediaByID(ctx, mediaID)
	if err != nil {
		return err
	}

	rows, err := s.db.Query(ctx, `
		SELECT storage_key FROM media_cache WHERE media_id = $1
	`, mediaID)
	if err != nil {
		return errs.WrapCode(err, errs.Internal, "failed to query cache entries")
	}
	defer rows.Close()

	var cacheKeys []string
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			return errs.WrapCode(err, errs.Internal, "failed to scan cache key")
		}
		cacheKeys = append(cacheKeys, key)
	}

	for _, key := range cacheKeys {
		if err := MediaCache.Remove(ctx, key); err != nil {
		}
	}

	_, err = s.db.Exec(ctx, `DELETE FROM media_cache WHERE media_id = $1`, mediaID)
	if err != nil {
		return errs.WrapCode(err, errs.Internal, "failed to delete cache entries")
	}

	if media.WebpStorageKey != nil {
		if err := MediaCache.Remove(ctx, *media.WebpStorageKey); err != nil {
		}
	}

	if err := MediaOriginals.Remove(ctx, media.StorageKey); err != nil {
	}

	_, err = s.db.Exec(ctx, `
		UPDATE shop_storage_settings 
		SET used_storage_bytes = used_storage_bytes - $2, updated_at = NOW()
		WHERE shop_id = $1
	`, media.ShopID, media.FileSizeBytes)
	if err != nil {
		return errs.WrapCode(err, errs.Internal, "failed to update storage usage")
	}

	_, err = s.db.Exec(ctx, `DELETE FROM media_files WHERE id = $1`, mediaID)
	if err != nil {
		return errs.WrapCode(err, errs.Internal, "failed to delete media file")
	}

	return nil
}

type ListMediaParams struct {
	ShopID string `query:"shop_id"`
	Limit  int    `query:"limit"`
	Offset int    `query:"offset"`
}

type ListMediaResponse struct {
	Media []MediaFile `json:"media"`
	Total int         `json:"total"`
}

// ListMedia lists media files for a shop.
//
//encore:api auth method=GET path=/media
func (s *Service) ListMedia(ctx context.Context, params *ListMediaParams) (*ListMediaResponse, error) {
	if params.Limit <= 0 || params.Limit > 100 {
		params.Limit = 20
	}

	var total int
	err := s.db.QueryRow(ctx, `SELECT COUNT(*) FROM media_files WHERE shop_id = $1`, params.ShopID).Scan(&total)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to count media")
	}

	rows, err := s.db.Query(ctx, `
		SELECT id, shop_id, original_filename, mime_type, file_size_bytes, width, height, storage_key, webp_storage_key, alt_text, created_at, updated_at
		FROM media_files
		WHERE shop_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, params.ShopID, params.Limit, params.Offset)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to list media")
	}
	defer rows.Close()

	var media []MediaFile
	for rows.Next() {
		var m MediaFile
		err := rows.Scan(&m.ID, &m.ShopID, &m.OriginalFilename, &m.MimeType, &m.FileSizeBytes, &m.Width, &m.Height, &m.StorageKey, &m.WebpStorageKey, &m.AltText, &m.CreatedAt, &m.UpdatedAt)
		if err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to scan media")
		}

		if m.WebpStorageKey != nil {
			m.URL = MediaCache.PublicURL(*m.WebpStorageKey).String()
		} else {
			m.URL = MediaCache.PublicURL(m.StorageKey).String()
		}

		media = append(media, m)
	}

	return &ListMediaResponse{Media: media, Total: total}, nil
}

const maxImageBytesForAI = 4 * 1024 * 1024 // 4MB per image for LLM context

// GetImageBytesResponse returns raw image bytes (base64-encoded in JSON) for use by the AI service.
type GetImageBytesResponse struct {
	Data     string `json:"data"`      // base64-encoded image bytes
	MimeType string `json:"mime_type"` // e.g. image/png, image/jpeg
}

// GetImageBytes returns image bytes for the given media ID. Used by the AI service to pass images to the LLM.
// Fails if the file is larger than maxImageBytesForAI. Prefers WebP for smaller size when available.
//
//encore:api private method=GET path=/internal/media/:mediaID/bytes
func (s *Service) GetImageBytes(ctx context.Context, mediaID string) (*GetImageBytesResponse, error) {
	media, err := s.getMediaByID(ctx, mediaID)
	if err != nil {
		return nil, err
	}
	var reader io.ReadCloser
	var mime string
	if media.WebpStorageKey != nil {
		reader = MediaCache.Download(ctx, *media.WebpStorageKey)
		mime = "image/webp"
	} else {
		reader = MediaOriginals.Download(ctx, media.StorageKey)
		mime = media.MimeType
		if mime == "" {
			mime = "image/png"
		}
		if !strings.HasPrefix(mime, "image/") {
			mime = "image/jpeg"
		}
	}
	defer reader.Close()
	data, err := io.ReadAll(io.LimitReader(reader, maxImageBytesForAI+1))
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to read media")
	}
	if int64(len(data)) > maxImageBytesForAI {
		return nil, &errs.Error{Code: errs.InvalidArgument, Message: "image too large for chat (max 4MB)"}
	}
	return &GetImageBytesResponse{
		Data:     base64.StdEncoding.EncodeToString(data),
		MimeType: mime,
	}, nil
}

func (s *Service) getMediaByID(ctx context.Context, mediaID string) (*MediaFile, error) {
	var m MediaFile
	err := s.db.QueryRow(ctx, `
		SELECT id, shop_id, original_filename, mime_type, file_size_bytes, width, height, storage_key, webp_storage_key, alt_text, created_at, updated_at
		FROM media_files WHERE id = $1
	`, mediaID).Scan(&m.ID, &m.ShopID, &m.OriginalFilename, &m.MimeType, &m.FileSizeBytes, &m.Width, &m.Height, &m.StorageKey, &m.WebpStorageKey, &m.AltText, &m.CreatedAt, &m.UpdatedAt)

	if errors.Is(err, sqldb.ErrNoRows) {
		return nil, &errs.Error{Code: errs.NotFound, Message: "media not found"}
	} else if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to query media")
	}

	return &m, nil
}
