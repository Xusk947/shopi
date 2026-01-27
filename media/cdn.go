package media

import (
	"context"
	"net/http"
	"strconv"

	"encore.dev/beta/errs"
	"encore.dev/storage/sqldb"
)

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

// ServeImage serves an image directly with optional transformations (CDN-like endpoint).
//
//encore:api public raw method=GET path=/cdn/:mediaID
func (s *Service) ServeImage(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	mediaID := req.PathValue("mediaID")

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

	if width == 0 && height == 0 {
		var redirectURL string
		if media.WebpStorageKey != nil {
			redirectURL = MediaCache.PublicURL(*media.WebpStorageKey).String()
		} else {
			redirectURL = MediaCache.PublicURL(media.StorageKey).String()
		}
		http.Redirect(w, req, redirectURL, http.StatusFound)
		return
	}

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

func (s *Service) getMediaByID(ctx context.Context, mediaID string) (*MediaFile, error) {
	var m MediaFile
	err := s.db.QueryRow(ctx, `
		SELECT id, shop_id, original_filename, mime_type, file_size_bytes, width, height, storage_key, webp_storage_key, alt_text, created_at, updated_at
		FROM media_files WHERE id = $1
	`, mediaID).Scan(&m.ID, &m.ShopID, &m.OriginalFilename, &m.MimeType, &m.FileSizeBytes, &m.Width, &m.Height, &m.StorageKey, &m.WebpStorageKey, &m.AltText, &m.CreatedAt, &m.UpdatedAt)

	if err == sqldb.ErrNoRows {
		return nil, &errs.Error{Code: errs.NotFound, Message: "media not found"}
	} else if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to query media")
	}

	return &m, nil
}
