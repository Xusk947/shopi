package shops

import (
	"context"
	"fmt"
	"time"

	"encore.app/themes"
	"encore.dev/beta/auth"
	"encore.dev/beta/errs"
	"encore.dev/storage/sqldb"
	"github.com/google/uuid"
	"github.com/gosimple/slug"
)

type CreateShopParams struct {
	Name        string  `json:"name"`
	Slug        *string `json:"slug"` // Optional, will be generated if not provided
	Description *string `json:"description"`
	LogoURL     *string `json:"logo_url"`
}

type CreateShopResponse struct {
	Shop *Shop `json:"shop"`
}

// CreateShop creates a new shop for the authenticated user.
//
//encore:api auth method=POST path=/shops
func (s *Service) CreateShop(ctx context.Context, params *CreateShopParams) (*CreateShopResponse, error) {
	userID, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{
			Code:    errs.Unauthenticated,
			Message: "user not authenticated",
		}
	}

	// Generate ID (UUID v7)
	shopID, err := uuid.NewV7()
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to generate shop id")
	}

	// Handle Slug
	var shopSlug string
	if params.Slug != nil && *params.Slug != "" {
		shopSlug = slug.Make(*params.Slug)
	} else {
		shopSlug = slug.Make(params.Name)
	}

	// Ensure unique slug
	finalSlug, err := s.ensureUniqueSlug(ctx, shopSlug)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to ensure unique slug")
	}

	shop := &Shop{
		ID:          shopID.String(),
		UserID:      string(userID),
		Name:        params.Name,
		Slug:        finalSlug,
		Description: params.Description,
		LogoURL:     params.LogoURL,
		IsActive:    true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	_, err = s.db.Exec(ctx, `
		INSERT INTO shops (id, user_id, name, slug, description, logo_url, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, shop.ID, shop.UserID, shop.Name, shop.Slug, shop.Description, shop.LogoURL, shop.IsActive, shop.CreatedAt, shop.UpdatedAt)

	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to insert shop")
	}

	// Create default theme and home page for the shop
	shopTheme, err := themes.GetOrCreateShopTheme(ctx, shop.ID)
	if err != nil {
		// Log error but don't fail shop creation
		// The theme and page can be created later
		return &CreateShopResponse{Shop: shop}, nil
	}

	// Create default home page "/"
	homeTitle := "Home"
	homeDesc := "Welcome to " + shop.Name
	_, err = themes.CreatePage(ctx, shopTheme.Theme.ID, &themes.CreatePageParams{
		Route:       "/",
		Title:       homeTitle,
		Description: &homeDesc,
		IsDynamic:   false,
		SortOrder:   0,
	})
	if err != nil {
		// Log error but don't fail shop creation
		// The page can be created later via AI or manually
	}

	return &CreateShopResponse{Shop: shop}, nil
}

// GetShop retrieves a shop by its slug.
//
//encore:api public method=GET path=/shops/:slug
func (s *Service) GetShop(ctx context.Context, slug string) (*Shop, error) {
	var shop Shop
	err := s.db.QueryRow(ctx, `
		SELECT id, user_id, name, slug, description, logo_url, is_active, created_at, updated_at
		FROM shops
		WHERE slug = $1
	`, slug).Scan(
		&shop.ID, &shop.UserID, &shop.Name, &shop.Slug, &shop.Description, &shop.LogoURL, &shop.IsActive, &shop.CreatedAt, &shop.UpdatedAt,
	)

	if err == sqldb.ErrNoRows {
		return nil, &errs.Error{
			Code:    errs.NotFound,
			Message: "shop not found",
		}
	} else if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to query shop")
	}

	return &shop, nil
}

type ListShopsResponse struct {
	Shops []Shop `json:"shops"`
}

// ListUserShops returns all shops owned by the authenticated user.
//
//encore:api auth method=GET path=/shops
func (s *Service) ListUserShops(ctx context.Context) (*ListShopsResponse, error) {
	userID, _ := auth.UserID()

	rows, err := s.db.Query(ctx, `
		SELECT id, user_id, name, slug, description, logo_url, is_active, created_at, updated_at
		FROM shops
		WHERE user_id = $1
		ORDER BY created_at DESC
	`, string(userID))
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to query shops")
	}
	defer rows.Close()

	var shops []Shop
	for rows.Next() {
		var shop Shop
		err := rows.Scan(
			&shop.ID, &shop.UserID, &shop.Name, &shop.Slug, &shop.Description, &shop.LogoURL, &shop.IsActive, &shop.CreatedAt, &shop.UpdatedAt,
		)
		if err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to scan shop")
		}
		shops = append(shops, shop)
	}

	return &ListShopsResponse{Shops: shops}, nil
}

type UpdateShopParams struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	LogoURL     *string `json:"logo_url"`
	IsActive    *bool   `json:"is_active"`
}

// UpdateShop updates an existing shop.
//
//encore:api auth method=PATCH path=/shops/:shopID
func (s *Service) UpdateShop(ctx context.Context, shopID string, params *UpdateShopParams) (*Shop, error) {
	userID, _ := auth.UserID()

	// Verify ownership
	var existingUserID string
	err := s.db.QueryRow(ctx, `SELECT user_id FROM shops WHERE id = $1`, shopID).Scan(&existingUserID)
	if err == sqldb.ErrNoRows {
		return nil, &errs.Error{Code: errs.NotFound, Message: "shop not found"}
	}
	if existingUserID != string(userID) {
		return nil, &errs.Error{Code: errs.PermissionDenied, Message: "not authorized"}
	}

	// Update fields
	query := `UPDATE shops SET updated_at = NOW()`
	args := []interface{}{shopID}
	argIdx := 2

	if params.Name != nil {
		query += fmt.Sprintf(", name = $%d", argIdx)
		args = append(args, *params.Name)
		argIdx++
	}
	if params.Description != nil {
		query += fmt.Sprintf(", description = $%d", argIdx)
		args = append(args, *params.Description)
		argIdx++
	}
	if params.LogoURL != nil {
		query += fmt.Sprintf(", logo_url = $%d", argIdx)
		args = append(args, *params.LogoURL)
		argIdx++
	}
	if params.IsActive != nil {
		query += fmt.Sprintf(", is_active = $%d", argIdx)
		args = append(args, *params.IsActive)
		argIdx++
	}

	query += ` WHERE id = $1 RETURNING id, user_id, name, slug, description, logo_url, is_active, created_at, updated_at`

	var shop Shop
	err = s.db.QueryRow(ctx, query, args...).Scan(
		&shop.ID, &shop.UserID, &shop.Name, &shop.Slug, &shop.Description, &shop.LogoURL, &shop.IsActive, &shop.CreatedAt, &shop.UpdatedAt,
	)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to update shop")
	}

	return &shop, nil
}

// DeleteShop deletes a shop.
//
//encore:api auth method=DELETE path=/shops/:shopID
func (s *Service) DeleteShop(ctx context.Context, shopID string) error {
	userID, _ := auth.UserID()

	result, err := s.db.Exec(ctx, `
		DELETE FROM shops 
		WHERE id = $1 AND user_id = $2
	`, shopID, string(userID))
	if err != nil {
		return errs.WrapCode(err, errs.Internal, "failed to delete shop")
	}

	if result.RowsAffected() == 0 {
		return &errs.Error{Code: errs.NotFound, Message: "shop not found or not authorized"}
	}

	return nil
}

func (s *Service) ensureUniqueSlug(ctx context.Context, baseSlug string) (string, error) {
	// First try the base slug
	var exists bool
	err := s.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM shops WHERE slug = $1)`, baseSlug).Scan(&exists)
	if err != nil {
		return "", err
	}

	if !exists {
		return baseSlug, nil
	}

	// If exists, append short UUID to guarantee uniqueness
	// Using first 8 chars of UUID for readability while maintaining uniqueness
	shortID := uuid.New().String()[:8]
	uniqueSlug := fmt.Sprintf("%s-%s", baseSlug, shortID)

	return uniqueSlug, nil
}
