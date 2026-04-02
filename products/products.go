package products

import (
	"context"
	"fmt"
	"time"

	"encore.app/events"
	"encore.dev/beta/auth"
	"encore.dev/beta/errs"
	"encore.dev/storage/sqldb"
	"github.com/google/uuid"
	"github.com/gosimple/slug"
)

type CreateProductParams struct {
	ShopID      string         `json:"shop_id"`
	Title       string         `json:"title"`
	Description *string        `json:"description"`
	Slug        *string        `json:"slug"`
	Vendor      *string        `json:"vendor"`
	ProductType *string        `json:"product_type"`
	Tags        []string       `json:"tags"`
	ImageIDs    []string       `json:"image_ids"`
	Status      *ProductStatus `json:"status"` // draft (default) or active; active makes product visible in store
}

type CreateProductResponse struct {
	Product *Product `json:"product"`
}

// CreateProduct creates a new product in draft status.
//
//encore:api auth method=POST path=/products
func (s *Service) CreateProduct(ctx context.Context, params *CreateProductParams) (*CreateProductResponse, error) {
	if _, ok := auth.UserID(); !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	productID, err := uuid.NewV7()
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to generate product id")
	}

	var productSlug string
	if params.Slug != nil && *params.Slug != "" {
		productSlug = slug.Make(*params.Slug)
	} else {
		productSlug = slug.Make(params.Title)
	}

	finalSlug, err := s.ensureUniqueProductSlug(ctx, params.ShopID, productSlug)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to ensure unique slug")
	}

	now := time.Now()
	status := StatusDraft
	if params.Status != nil {
		status = *params.Status
	}
	product := &Product{
		ID:          productID.String(),
		ShopID:      params.ShopID,
		Title:       params.Title,
		Description: params.Description,
		Slug:        finalSlug,
		Status:      status,
		Vendor:      params.Vendor,
		ProductType: params.ProductType,
		Tags:        params.Tags,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if status == StatusActive {
		product.PublishedAt = &now
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to begin transaction")
	}
	defer tx.Rollback()

	_, err = tx.Exec(ctx, `
		INSERT INTO products (id, shop_id, title, description, slug, status, vendor, product_type, tags, created_at, updated_at, published_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`, product.ID, product.ShopID, product.Title, product.Description, product.Slug, product.Status, product.Vendor, product.ProductType, product.Tags, product.CreatedAt, product.UpdatedAt, product.PublishedAt)

	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to insert product")
	}

	for i, mediaID := range params.ImageIDs {
		imageID, _ := uuid.NewV7()
		_, err = tx.Exec(ctx, `
			INSERT INTO product_media (id, product_id, media_id, position)
			VALUES ($1, $2, $3, $4)
		`, imageID.String(), product.ID, mediaID, i)
		if err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to insert product media")
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to commit transaction")
	}

	product.ImageIDs = params.ImageIDs

	_, _ = events.ProductUpdatedTopic.Publish(ctx, productUpdatedEvent(product))
	return &CreateProductResponse{Product: product}, nil
}

// GetProduct retrieves a product by ID with its options, variants, and images.
//
//encore:api auth method=GET path=/products/:productID
func (s *Service) GetProduct(ctx context.Context, productID string) (*Product, error) {
	if _, ok := auth.UserID(); !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	product, err := s.getProductByID(ctx, productID)
	if err != nil {
		return nil, err
	}

	product.Options, err = s.getProductOptions(ctx, productID)
	if err != nil {
		return nil, err
	}

	product.Variants, err = s.getProductVariants(ctx, productID)
	if err != nil {
		return nil, err
	}

	product.ImageIDs, err = s.getProductImageIDs(ctx, productID)
	if err != nil {
		return nil, err
	}

	return product, nil
}

type UpdateProductParams struct {
	Title       *string        `json:"title"`
	Description *string        `json:"description"`
	Slug        *string        `json:"slug"`
	Status      *ProductStatus `json:"status"`
	Vendor      *string        `json:"vendor"`
	ProductType *string        `json:"product_type"`
	Tags        []string       `json:"tags"`
	ImageIDs    []string       `json:"image_ids"`
}

// UpdateProduct updates an existing product.
//
//encore:api auth method=PUT path=/products/:productID
func (s *Service) UpdateProduct(ctx context.Context, productID string, params *UpdateProductParams) (*Product, error) {
	if _, ok := auth.UserID(); !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	product, err := s.getProductByID(ctx, productID)
	if err != nil {
		return nil, err
	}

	if params.Title != nil {
		product.Title = *params.Title
	}
	if params.Description != nil {
		product.Description = params.Description
	}
	if params.Slug != nil {
		newSlug := slug.Make(*params.Slug)
		if newSlug != product.Slug {
			finalSlug, err := s.ensureUniqueProductSlug(ctx, product.ShopID, newSlug)
			if err != nil {
				return nil, errs.WrapCode(err, errs.Internal, "failed to ensure unique slug")
			}
			product.Slug = finalSlug
		}
	}
	if params.Status != nil {
		product.Status = *params.Status
		if *params.Status == StatusActive && product.PublishedAt == nil {
			now := time.Now()
			product.PublishedAt = &now
		}
	}
	if params.Vendor != nil {
		product.Vendor = params.Vendor
	}
	if params.ProductType != nil {
		product.ProductType = params.ProductType
	}
	if params.Tags != nil {
		product.Tags = params.Tags
	}

	product.UpdatedAt = time.Now()

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to begin transaction")
	}
	defer tx.Rollback()

	_, err = tx.Exec(ctx, `
		UPDATE products
		SET title = $2, description = $3, slug = $4, status = $5, vendor = $6, product_type = $7, tags = $8, updated_at = $9, published_at = $10
		WHERE id = $1
	`, product.ID, product.Title, product.Description, product.Slug, product.Status, product.Vendor, product.ProductType, product.Tags, product.UpdatedAt, product.PublishedAt)

	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to update product")
	}

	if params.ImageIDs != nil {
		_, err = tx.Exec(ctx, `DELETE FROM product_media WHERE product_id = $1`, product.ID)
		if err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to delete old product media")
		}

		for i, mediaID := range params.ImageIDs {
			imageID, _ := uuid.NewV7()
			_, err = tx.Exec(ctx, `
				INSERT INTO product_media (id, product_id, media_id, position)
				VALUES ($1, $2, $3, $4)
			`, imageID.String(), product.ID, mediaID, i)
			if err != nil {
				return nil, errs.WrapCode(err, errs.Internal, "failed to insert product media")
			}
		}
		product.ImageIDs = params.ImageIDs
	}

	if err := tx.Commit(); err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to commit transaction")
	}

	_, _ = events.ProductUpdatedTopic.Publish(ctx, productUpdatedEvent(product))
	return product, nil
}

// productUpdatedEvent builds the event payload for AI indexing (avoids auth in subscription).
func productUpdatedEvent(p *Product) *events.ProductUpdated {
	ev := &events.ProductUpdated{ProductID: p.ID, ShopID: p.ShopID, Title: p.Title, Tags: p.Tags, Vendor: p.Vendor, ProductType: p.ProductType}
	if p.Description != nil {
		ev.Description = *p.Description
	}
	return ev
}

// DeleteProduct deletes a product and all its related data.
//
//encore:api auth method=DELETE path=/products/:productID
func (s *Service) DeleteProduct(ctx context.Context, productID string) error {
	if _, ok := auth.UserID(); !ok {
		return &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	result, err := s.db.Exec(ctx, `DELETE FROM products WHERE id = $1`, productID)
	if err != nil {
		return errs.WrapCode(err, errs.Internal, "failed to delete product")
	}

	if result.RowsAffected() == 0 {
		return &errs.Error{Code: errs.NotFound, Message: "product not found"}
	}

	return nil
}

type ListProductsParams struct {
	ShopID string `query:"shop_id"`
	Status string `query:"status"` // draft, active, archived
	Limit  int    `query:"limit"`
	Offset int    `query:"offset"`
}

type ListProductsResponse struct {
	Products []Product `json:"products"`
	Total    int       `json:"total"`
}

// ListProducts lists products for a shop with optional filters.
//
//encore:api auth method=GET path=/products
func (s *Service) ListProducts(ctx context.Context, params *ListProductsParams) (*ListProductsResponse, error) {
	if _, ok := auth.UserID(); !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}
	return s.listProductsInternal(ctx, params)
}

// ListShopProducts lists active products for a shop (public storefront).
// Includes options (e.g. Color) and variants (for price) for e-commerce cards.
//
//encore:api public method=GET path=/shops/:shopID/products
func (s *Service) ListShopProducts(ctx context.Context, shopID string) (*ListProductsResponse, error) {
	resp, err := s.listProductsInternal(ctx, &ListProductsParams{
		ShopID: shopID,
		Status: string(StatusActive),
		Limit:  50,
		Offset: 0,
	})
	if err != nil || len(resp.Products) == 0 {
		return resp, err
	}
	// Enrich with options (colors etc.) and variants (price) for storefront cards
	for i := range resp.Products {
		opts, err := s.getProductOptions(ctx, resp.Products[i].ID)
		if err != nil {
			continue
		}
		resp.Products[i].Options = opts
		variants, err := s.getProductVariants(ctx, resp.Products[i].ID)
		if err != nil {
			continue
		}
		resp.Products[i].Variants = variants
	}
	return resp, nil
}

// listProductsInternal runs the product list query (used by ListProducts and ListShopProducts).
func (s *Service) listProductsInternal(ctx context.Context, params *ListProductsParams) (*ListProductsResponse, error) {
	if params.Limit <= 0 || params.Limit > 100 {
		params.Limit = 20
	}
	var total int
	countQuery := `SELECT COUNT(*) FROM products WHERE shop_id = $1`
	args := []interface{}{params.ShopID}
	if params.Status != "" {
		countQuery += ` AND status = $2`
		args = append(args, params.Status)
	}
	if err := s.db.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to count products")
	}
	query := `
		SELECT id, shop_id, title, description, slug, status, vendor, product_type, tags, created_at, updated_at, published_at
		FROM products WHERE shop_id = $1`
	if params.Status != "" {
		query += ` AND status = $2`
	}
	query += ` ORDER BY created_at DESC LIMIT $` + fmt.Sprintf("%d", len(args)+1) + ` OFFSET $` + fmt.Sprintf("%d", len(args)+2)
	args = append(args, params.Limit, params.Offset)
	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to list products")
	}
	defer rows.Close()
	var products []Product
	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.ID, &p.ShopID, &p.Title, &p.Description, &p.Slug, &p.Status, &p.Vendor, &p.ProductType, &p.Tags, &p.CreatedAt, &p.UpdatedAt, &p.PublishedAt); err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to scan product")
		}
		products = append(products, p)
	}
	if len(products) > 0 {
		productIDs := make([]string, len(products))
		for i, p := range products {
			productIDs[i] = p.ID
		}
		rows2, err := s.db.Query(ctx, `SELECT product_id, media_id FROM product_media WHERE product_id = ANY($1) ORDER BY position ASC`, productIDs)
		if err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to fetch product media")
		}
		mediaMap := make(map[string][]string)
		for rows2.Next() {
			var pid, mid string
			if err := rows2.Scan(&pid, &mid); err != nil {
				rows2.Close()
				return nil, errs.WrapCode(err, errs.Internal, "failed to scan product media")
			}
			mediaMap[pid] = append(mediaMap[pid], mid)
		}
		rows2.Close()
		for i := range products {
			if ids, ok := mediaMap[products[i].ID]; ok {
				products[i].ImageIDs = ids
			} else {
				products[i].ImageIDs = []string{}
			}
		}
	}
	return &ListProductsResponse{Products: products, Total: total}, nil
}

// MockProductID is used by the theme editor when the shop has no products; backend returns a mock product.
const MockProductID = "no-product"

// GetShopProduct returns a single product by shop and product ID (public storefront). Only active products.
// If productID is MockProductID ("no-product") and the shop has no products, returns a mock product for preview.
//
//encore:api public method=GET path=/shops/:shopID/products/:productID
func (s *Service) GetShopProduct(ctx context.Context, shopID string, productID string) (*Product, error) {
	if productID == MockProductID {
		resp, err := s.listProductsInternal(ctx, &ListProductsParams{ShopID: shopID, Status: string(StatusActive), Limit: 1, Offset: 0})
		if err != nil {
			return nil, err
		}
		if resp.Total == 0 {
			return mockProductForShop(shopID), nil
		}
		return nil, &errs.Error{Code: errs.NotFound, Message: "product not found"}
	}

	product, err := s.getProductByID(ctx, productID)
	if err != nil {
		return nil, err
	}
	if product.ShopID != shopID {
		return nil, &errs.Error{Code: errs.NotFound, Message: "product not found"}
	}
	if product.Status != StatusActive {
		return nil, &errs.Error{Code: errs.NotFound, Message: "product not found"}
	}
	product.Options, err = s.getProductOptions(ctx, productID)
	if err != nil {
		return nil, err
	}
	product.Variants, err = s.getProductVariants(ctx, productID)
	if err != nil {
		return nil, err
	}
	product.ImageIDs, err = s.getProductImageIDs(ctx, productID)
	if err != nil {
		return nil, err
	}
	return product, nil
}

// mockProductForShop returns a placeholder product for theme editor when the shop has no products.
// Includes options (e.g. Size) and multiple variants so the theme can preview selectors.
func mockProductForShop(shopID string) *Product {
	desc := "No products in the shop yet. Add products to see real data here."
	now := time.Now()

	// Option "Size" with values S, M, L
	optSizeID := "mock-opt-size"
	optValS := ProductOptionValue{ID: "mock-optval-s", OptionID: optSizeID, Value: "S", Position: 0, ImageIDs: nil}
	optValM := ProductOptionValue{ID: "mock-optval-m", OptionID: optSizeID, Value: "M", Position: 1, ImageIDs: nil}
	optValL := ProductOptionValue{ID: "mock-optval-l", OptionID: optSizeID, Value: "L", Position: 2, ImageIDs: nil}
	optSize := ProductOption{
		ID:        optSizeID,
		ProductID: MockProductID,
		Name:      "Size",
		Position:  0,
		Values:    []ProductOptionValue{optValS, optValM, optValL},
		CreatedAt: now,
	}

	priceS, priceM, priceL := 29.99, 32.99, 35.99
	variants := []ProductVariant{
		mockVariant(MockProductID, "mock-var-s", "S", priceS, 0, now, []ProductOptionValue{optValS}),
		mockVariant(MockProductID, "mock-var-m", "M", priceM, 1, now, []ProductOptionValue{optValM}),
		mockVariant(MockProductID, "mock-var-l", "L", priceL, 2, now, []ProductOptionValue{optValL}),
	}

	return &Product{
		ID:          MockProductID,
		ShopID:      shopID,
		Title:       "Sample product",
		Description: &desc,
		Slug:        "sample-product",
		Status:      StatusActive,
		Vendor:      nil,
		ProductType: nil,
		Tags:        nil,
		CreatedAt:   now,
		UpdatedAt:   now,
		PublishedAt: &now,
		Options:     []ProductOption{optSize},
		Variants:    variants,
		ImageIDs:    nil,
	}
}

func mockVariant(productID, id, title string, price float64, position int, now time.Time, optionValues []ProductOptionValue) ProductVariant {
	return ProductVariant{
		ID:                id,
		ProductID:         productID,
		Title:             title,
		SKU:               nil,
		Barcode:           nil,
		Price:             &price,
		CompareAtPrice:    nil,
		CostPerItem:       nil,
		InventoryQuantity: 0,
		Weight:            nil,
		WeightUnit:        "kg",
		RequiresShipping:  false,
		IsTaxable:         false,
		Position:          position,
		CreatedAt:         now,
		UpdatedAt:         now,
		OptionValues:      optionValues,
		ImageIDs:          nil,
	}
}

func (s *Service) getProductByID(ctx context.Context, productID string) (*Product, error) {
	var p Product
	err := s.db.QueryRow(ctx, `
		SELECT id, shop_id, title, description, slug, status, vendor, product_type, tags, created_at, updated_at, published_at
		FROM products
		WHERE id = $1
	`, productID).Scan(&p.ID, &p.ShopID, &p.Title, &p.Description, &p.Slug, &p.Status, &p.Vendor, &p.ProductType, &p.Tags, &p.CreatedAt, &p.UpdatedAt, &p.PublishedAt)

	if err == sqldb.ErrNoRows {
		return nil, &errs.Error{Code: errs.NotFound, Message: "product not found"}
	} else if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to query product")
	}

	return &p, nil
}

func (s *Service) ensureUniqueProductSlug(ctx context.Context, shopID, baseSlug string) (string, error) {
	// First try the base slug
	var exists bool
	err := s.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM products WHERE shop_id = $1 AND slug = $2)`, shopID, baseSlug).Scan(&exists)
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
