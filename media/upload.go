package media

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"encore.dev/beta/auth"
	"encore.dev/beta/errs"
	"encore.dev/storage/sqldb"
	"github.com/google/uuid"
)

// safeStorageFilename returns a URL-safe filename for object storage to avoid
// 404s from encoding issues with ( ) + space in PublicURL.
func safeStorageFilename(original string, sessionID string) string {
	ext := filepath.Ext(original)
	if ext == "" {
		ext = ".bin"
	}
	return sessionID + ext
}

type CreateUploadURLParams struct {
	ShopID   string `json:"shop_id"`
	Filename string `json:"filename"`
	MimeType string `json:"mime_type"`
	FileSize int64  `json:"file_size"`
}

type CreateUploadURLResponse struct {
	UploadURL string    `json:"upload_url"`
	SessionID string    `json:"session_id"`
	ExpiresAt time.Time `json:"expires_at"`
}

// CreateUploadURL generates a presigned URL for uploading a file.
// The URL is valid for 15 minutes.
//
//encore:api auth method=POST path=/media/upload-url
func (s *Service) CreateUploadURL(ctx context.Context, params *CreateUploadURLParams) (*CreateUploadURLResponse, error) {
	if _, ok := auth.UserID(); !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	settings, err := s.getOrCreateStorageSettings(ctx, params.ShopID)
	if err != nil {
		return nil, err
	}

	if params.FileSize > settings.MaxFileSizeBytes {
		return nil, &errs.Error{
			Code:    errs.InvalidArgument,
			Message: fmt.Sprintf("file size %d exceeds maximum allowed %d bytes", params.FileSize, settings.MaxFileSizeBytes),
		}
	}

	if settings.UsedStorageBytes+params.FileSize > settings.MaxStorageBytes {
		return nil, &errs.Error{
			Code:    errs.ResourceExhausted,
			Message: fmt.Sprintf("upload would exceed storage limit of %d bytes", settings.MaxStorageBytes),
		}
	}

	sessionID, err := uuid.NewV7()
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to generate session id")
	}

	storageKey := fmt.Sprintf("%s/%s/%s", params.ShopID, sessionID.String(), safeStorageFilename(params.Filename, sessionID.String()))

	expiresAt := time.Now().Add(PresignedURLDuration)
	uploadURL, err := MediaOriginals.SignedUploadURL(ctx, storageKey)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to generate presigned URL")
	}

	_, err = s.db.Exec(ctx, `
		INSERT INTO upload_sessions (id, shop_id, presigned_url, storage_key, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, sessionID.String(), params.ShopID, uploadURL.URL, storageKey, expiresAt, time.Now())

	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to save upload session")
	}

	return &CreateUploadURLResponse{
		UploadURL: uploadURL.URL,
		SessionID: sessionID.String(),
		ExpiresAt: expiresAt,
	}, nil
}

type CompleteUploadParams struct {
	SessionID        string  `json:"session_id"`
	AltText          *string `json:"alt_text"`
	OriginalFilename *string `json:"original_filename"` // optional; for display when storage key is sanitized
}

type CompleteUploadResponse struct {
	Media *MediaFile `json:"media"`
}

// CompleteUpload marks an upload as complete and processes the image.
// This should be called after the file has been uploaded using the presigned URL.
//
//encore:api auth method=POST path=/media/complete-upload
func (s *Service) CompleteUpload(ctx context.Context, params *CompleteUploadParams) (*CompleteUploadResponse, error) {
	if _, ok := auth.UserID(); !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	var session UploadSession
	err := s.db.QueryRow(ctx, `
		SELECT id, shop_id, presigned_url, storage_key, expires_at, completed, media_id, created_at
		FROM upload_sessions WHERE id = $1
	`, params.SessionID).Scan(&session.ID, &session.ShopID, &session.PresignedURL, &session.StorageKey, &session.ExpiresAt, &session.Completed, &session.MediaID, &session.CreatedAt)

	if err != nil {
		if errors.Is(err, sqldb.ErrNoRows) {
			return nil, &errs.Error{Code: errs.NotFound, Message: "upload session not found"}
		}
		return nil, errs.WrapCode(err, errs.Internal, "failed to query upload session")
	}

	if session.Completed {
		return nil, &errs.Error{Code: errs.FailedPrecondition, Message: "upload already completed"}
	}

	if time.Now().After(session.ExpiresAt) {
		return nil, &errs.Error{Code: errs.FailedPrecondition, Message: "upload session expired"}
	}

	attrs, err := MediaOriginals.Attrs(ctx, session.StorageKey)
	if err != nil {
		return nil, &errs.Error{Code: errs.FailedPrecondition, Message: "file not found - upload may not be complete"}
	}

	mediaID, err := uuid.NewV7()
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to generate media id")
	}

	media, err := s.processAndSaveMedia(ctx, mediaID.String(), session.ShopID, session.StorageKey, attrs, params.AltText, params.OriginalFilename)
	if err != nil {
		return nil, err
	}

	_, err = s.db.Exec(ctx, `
		UPDATE upload_sessions SET completed = true, media_id = $2 WHERE id = $1
	`, session.ID, media.ID)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to update upload session")
	}

	_, err = s.db.Exec(ctx, `
		UPDATE shop_storage_settings 
		SET used_storage_bytes = used_storage_bytes + $2, updated_at = NOW()
		WHERE shop_id = $1
	`, session.ShopID, attrs.Size)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to update storage usage")
	}

	return &CompleteUploadResponse{Media: media}, nil
}

func (s *Service) getOrCreateStorageSettings(ctx context.Context, shopID string) (*ShopStorageSettings, error) {
	var settings ShopStorageSettings
	err := s.db.QueryRow(ctx, `
		SELECT shop_id, max_file_size_bytes, max_storage_bytes, used_storage_bytes, created_at, updated_at
		FROM shop_storage_settings WHERE shop_id = $1
	`, shopID).Scan(&settings.ShopID, &settings.MaxFileSizeBytes, &settings.MaxStorageBytes, &settings.UsedStorageBytes, &settings.CreatedAt, &settings.UpdatedAt)

	if err != nil {
		// Check if it's specifically "no rows" error using errors.Is()
		if errors.Is(err, sqldb.ErrNoRows) {
			// Create new settings
			now := time.Now()
			settings = ShopStorageSettings{
				ShopID:           shopID,
				MaxFileSizeBytes: DefaultMaxFileSize,
				MaxStorageBytes:  DefaultMaxStorage,
				UsedStorageBytes: 0,
				CreatedAt:        now,
				UpdatedAt:        now,
			}

			_, insertErr := s.db.Exec(ctx, `
				INSERT INTO shop_storage_settings (shop_id, max_file_size_bytes, max_storage_bytes, used_storage_bytes, created_at, updated_at)
				VALUES ($1, $2, $3, $4, $5, $6)
			`, settings.ShopID, settings.MaxFileSizeBytes, settings.MaxStorageBytes, settings.UsedStorageBytes, settings.CreatedAt, settings.UpdatedAt)

			if insertErr != nil {
				return nil, errs.WrapCode(insertErr, errs.Internal, "failed to create storage settings")
			}

			return &settings, nil
		}
		// Some other error occurred during query
		return nil, errs.WrapCode(err, errs.Internal, "failed to query storage settings")
	}

	return &settings, nil
}

// GetStorageUsage returns storage usage for a shop.
//
//encore:api auth method=GET path=/media/storage/:shopID
func (s *Service) GetStorageUsage(ctx context.Context, shopID string) (*ShopStorageSettings, error) {
	if _, ok := auth.UserID(); !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	return s.getOrCreateStorageSettings(ctx, shopID)
}

type UpdateStorageLimitsParams struct {
	MaxFileSizeBytes *int64 `json:"max_file_size_bytes"`
	MaxStorageBytes  *int64 `json:"max_storage_bytes"`
}

// UpdateStorageLimits updates storage limits for a shop.
//
//encore:api auth method=PUT path=/media/storage/:shopID
func (s *Service) UpdateStorageLimits(ctx context.Context, shopID string, params *UpdateStorageLimitsParams) (*ShopStorageSettings, error) {
	if _, ok := auth.UserID(); !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	settings, err := s.getOrCreateStorageSettings(ctx, shopID)
	if err != nil {
		return nil, err
	}

	if params.MaxFileSizeBytes != nil {
		settings.MaxFileSizeBytes = *params.MaxFileSizeBytes
	}
	if params.MaxStorageBytes != nil {
		settings.MaxStorageBytes = *params.MaxStorageBytes
	}
	settings.UpdatedAt = time.Now()

	_, err = s.db.Exec(ctx, `
		UPDATE shop_storage_settings 
		SET max_file_size_bytes = $2, max_storage_bytes = $3, updated_at = $4
		WHERE shop_id = $1
	`, settings.ShopID, settings.MaxFileSizeBytes, settings.MaxStorageBytes, settings.UpdatedAt)

	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to update storage limits")
	}

	return settings, nil
}
