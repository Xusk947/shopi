package shops

import (
	"context"
	"fmt"
	"math/rand"
	"time"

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

func (s *Service) ensureUniqueSlug(ctx context.Context, baseSlug string) (string, error) {
	currentSlug := baseSlug
	suffix := 1

	for {
		var exists bool
		err := s.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM shops WHERE slug = $1)`, currentSlug).Scan(&exists)
		if err != nil {
			return "", err
		}

		if !exists {
			return currentSlug, nil
		}

		// If exists, append a random suffix or a counter
		// Using a small random suffix + counter to avoid collisions in high concurrency if needed
		// but simple counter is usually fine for slugs.
		currentSlug = fmt.Sprintf("%s-%d", baseSlug, suffix)
		if suffix > 10 {
			// Add some randomness if we have many collisions
			currentSlug = fmt.Sprintf("%s-%d-%x", baseSlug, suffix, rand.Intn(1000))
		}
		suffix++
	}
}
