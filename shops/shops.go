package shops

import (
	"context"
	"fmt"
	"time"

	"encore.dev/beta/auth"
	"encore.dev/beta/errs"
	"github.com/google/uuid"
	"github.com/gosimple/slug"
)

type Shop struct {
	ID          string    `json:"id"`
	UserID      string    `json:"user_id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description *string   `json:"description"`
	LogoURL     *string   `json:"logo_url"`
	ThemeID     *string   `json:"theme_id,omitempty"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateShopParams struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Slug        string  `json:"slug"`
	LogoURL     *string `json:"logo_url"`
}

type CreateShopResponse struct {
	Shop *Shop `json:"shop"`
}

// CreateShop creates a new shop.
//
//encore:api auth method=POST path=/shops
func (s *Service) CreateShop(ctx context.Context, params *CreateShopParams) (*CreateShopResponse, error) {
	uid, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	shopID, err := uuid.NewV7()
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to generate shop id")
	}

	var shopSlug string
	if params.Slug != "" {
		shopSlug = slug.Make(params.Slug)
	} else {
		shopSlug = slug.Make(params.Name)
	}

	finalSlug, err := s.ensureUniqueShopSlug(ctx, shopSlug)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to ensure unique slug")
	}

	now := time.Now()
	shop := &Shop{
		ID:          shopID.String(),
		UserID:      string(uid),
		Name:        params.Name,
		Slug:        finalSlug,
		Description: params.Description,
		LogoURL:     params.LogoURL,
		IsActive:    true,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	_, err = s.db.Exec(ctx, `
		INSERT INTO shops (id, user_id, name, slug, description, logo_url, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, shop.ID, shop.UserID, shop.Name, shop.Slug, shop.Description, shop.LogoURL, shop.IsActive, shop.CreatedAt, shop.UpdatedAt)

	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to insert shop")
	}

	return &CreateShopResponse{Shop: shop}, nil
}

// GetShop retrieves a shop by ID.
//
//encore:api public method=GET path=/shops/:shopID
func (s *Service) GetShop(ctx context.Context, shopID string) (*Shop, error) {
	var shop Shop
	err := s.db.QueryRow(ctx, `
		SELECT id, user_id, name, slug, description, logo_url, theme_id, is_active, created_at, updated_at
		FROM shops
		WHERE id = $1
	`, shopID).Scan(&shop.ID, &shop.UserID, &shop.Name, &shop.Slug, &shop.Description, &shop.LogoURL, &shop.ThemeID, &shop.IsActive, &shop.CreatedAt, &shop.UpdatedAt)

	if err != nil {
		return nil, errs.WrapCode(err, errs.NotFound, "shop not found")
	}

	return &shop, nil
}

func (s *Service) ensureUniqueShopSlug(ctx context.Context, baseSlug string) (string, error) {
	// First try the base slug
	var exists bool
	err := s.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM shops WHERE slug = $1)`, baseSlug).Scan(&exists)
	if err != nil {
		return "", err
	}

	if !exists {
		return baseSlug, nil
	}

	// If exists, append incremental number
	for i := 1; i < 100; i++ {
		newSlug := fmt.Sprintf("%s-%d", baseSlug, i)
		err := s.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM shops WHERE slug = $1)`, newSlug).Scan(&exists)
		if err != nil {
			return "", err
		}
		if !exists {
			return newSlug, nil
		}
	}

	// Fallback to random suffix
	return fmt.Sprintf("%s-%s", baseSlug, uuid.New().String()[:8]), nil
}

type ListUserShopsResponse struct {
	Shops []Shop `json:"shops"`
}

// ListUserShops lists all shops owned by the authenticated user.
//
//encore:api auth method=GET path=/user/shops
func (s *Service) ListUserShops(ctx context.Context) (*ListUserShopsResponse, error) {
	uid, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	rows, err := s.db.Query(ctx, `
		SELECT id, user_id, name, slug, description, logo_url, theme_id, is_active, created_at, updated_at
		FROM shops
		WHERE user_id = $1
		ORDER BY created_at DESC
	`, uid)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to list user shops")
	}
	defer rows.Close()

	var shops []Shop
	for rows.Next() {
		var shop Shop
		if err := rows.Scan(&shop.ID, &shop.UserID, &shop.Name, &shop.Slug, &shop.Description, &shop.LogoURL, &shop.ThemeID, &shop.IsActive, &shop.CreatedAt, &shop.UpdatedAt); err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to scan shop")
		}
		shops = append(shops, shop)
	}

	return &ListUserShopsResponse{Shops: shops}, nil
}
