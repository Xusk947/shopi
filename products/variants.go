package products

import (
	"context"
	"time"

	"encore.dev/beta/auth"
	"encore.dev/beta/errs"
	"encore.dev/storage/sqldb"
	"github.com/google/uuid"
)

type CreateVariantParams struct {
	ProductID         string   `json:"product_id"`
	Title             string   `json:"title"`
	SKU               *string  `json:"sku"`
	Barcode           *string  `json:"barcode"`
	Price             *float64 `json:"price"`
	CompareAtPrice    *float64 `json:"compare_at_price"`
	CostPerItem       *float64 `json:"cost_per_item"`
	InventoryQuantity int      `json:"inventory_quantity"`
	Weight            *float64 `json:"weight"`
	WeightUnit        string   `json:"weight_unit"`
	RequiresShipping  bool     `json:"requires_shipping"`
	IsTaxable         bool     `json:"is_taxable"`
	Position          int      `json:"position"`
	OptionValueIDs    []string `json:"option_value_ids"`
	ImageIDs          []string `json:"image_ids"`
}

type CreateVariantResponse struct {
	Variant *ProductVariant `json:"variant"`
}

// CreateVariant creates a new variant for a product.
//
//encore:api auth method=POST path=/products/:productID/variants
func (s *Service) CreateVariant(ctx context.Context, productID string, params *CreateVariantParams) (*CreateVariantResponse, error) {
	if _, ok := auth.UserID(); !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	_, err := s.getProductByID(ctx, productID)
	if err != nil {
		return nil, err
	}

	variantID, err := uuid.NewV7()
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to generate variant id")
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to begin transaction")
	}
	defer tx.Rollback()

	now := time.Now()
	weightUnit := params.WeightUnit
	if weightUnit == "" {
		weightUnit = "kg"
	}

	variant := &ProductVariant{
		ID:                variantID.String(),
		ProductID:         productID,
		Title:             params.Title,
		SKU:               params.SKU,
		Barcode:           params.Barcode,
		Price:             params.Price,
		CompareAtPrice:    params.CompareAtPrice,
		CostPerItem:       params.CostPerItem,
		InventoryQuantity: params.InventoryQuantity,
		Weight:            params.Weight,
		WeightUnit:        weightUnit,
		RequiresShipping:  params.RequiresShipping,
		IsTaxable:         params.IsTaxable,
		Position:          params.Position,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO product_variants (id, product_id, title, sku, barcode, price, compare_at_price, cost_per_item, inventory_quantity, weight, weight_unit, requires_shipping, is_taxable, position, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
	`, variant.ID, variant.ProductID, variant.Title, variant.SKU, variant.Barcode, variant.Price, variant.CompareAtPrice, variant.CostPerItem, variant.InventoryQuantity, variant.Weight, variant.WeightUnit, variant.RequiresShipping, variant.IsTaxable, variant.Position, variant.CreatedAt, variant.UpdatedAt)

	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to insert variant")
	}

	for _, optionValueID := range params.OptionValueIDs {
		_, err = tx.Exec(ctx, `
			INSERT INTO variant_option_values (variant_id, option_value_id)
			VALUES ($1, $2)
		`, variant.ID, optionValueID)

		if err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to link variant to option value")
		}
	}

	for i, mediaID := range params.ImageIDs {
		_, err = tx.Exec(ctx, `
			INSERT INTO variant_media (variant_id, media_id, position)
			VALUES ($1, $2, $3)
		`, variant.ID, mediaID, i)

		if err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to link variant to media")
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to commit transaction")
	}

	variant.OptionValues, err = s.getVariantOptionValues(ctx, variant.ID)
	if err != nil {
		return nil, err
	}

	variant.ImageIDs = params.ImageIDs

	return &CreateVariantResponse{Variant: variant}, nil
}

type UpdateVariantParams struct {
	Title             *string  `json:"title"`
	SKU               *string  `json:"sku"`
	Barcode           *string  `json:"barcode"`
	Price             *float64 `json:"price"`
	CompareAtPrice    *float64 `json:"compare_at_price"`
	CostPerItem       *float64 `json:"cost_per_item"`
	InventoryQuantity *int     `json:"inventory_quantity"`
	Weight            *float64 `json:"weight"`
	WeightUnit        *string  `json:"weight_unit"`
	RequiresShipping  *bool    `json:"requires_shipping"`
	IsTaxable         *bool    `json:"is_taxable"`
	Position          *int     `json:"position"`
	OptionValueIDs    []string `json:"option_value_ids"`
	ImageIDs          []string `json:"image_ids"`
}

// UpdateVariant updates an existing variant.
//
//encore:api auth method=PUT path=/variants/:variantID
func (s *Service) UpdateVariant(ctx context.Context, variantID string, params *UpdateVariantParams) (*ProductVariant, error) {
	if _, ok := auth.UserID(); !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	variant, err := s.getVariantByID(ctx, variantID)
	if err != nil {
		return nil, err
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to begin transaction")
	}
	defer tx.Rollback()

	if params.Title != nil {
		variant.Title = *params.Title
	}
	if params.SKU != nil {
		variant.SKU = params.SKU
	}
	if params.Barcode != nil {
		variant.Barcode = params.Barcode
	}
	if params.Price != nil {
		variant.Price = params.Price
	}
	if params.CompareAtPrice != nil {
		variant.CompareAtPrice = params.CompareAtPrice
	}
	if params.CostPerItem != nil {
		variant.CostPerItem = params.CostPerItem
	}
	if params.InventoryQuantity != nil {
		variant.InventoryQuantity = *params.InventoryQuantity
	}
	if params.Weight != nil {
		variant.Weight = params.Weight
	}
	if params.WeightUnit != nil {
		variant.WeightUnit = *params.WeightUnit
	}
	if params.RequiresShipping != nil {
		variant.RequiresShipping = *params.RequiresShipping
	}
	if params.IsTaxable != nil {
		variant.IsTaxable = *params.IsTaxable
	}
	if params.Position != nil {
		variant.Position = *params.Position
	}

	variant.UpdatedAt = time.Now()

	_, err = tx.Exec(ctx, `
		UPDATE product_variants
		SET title = $2, sku = $3, barcode = $4, price = $5, compare_at_price = $6, cost_per_item = $7, inventory_quantity = $8, weight = $9, weight_unit = $10, requires_shipping = $11, is_taxable = $12, position = $13, updated_at = $14
		WHERE id = $1
	`, variant.ID, variant.Title, variant.SKU, variant.Barcode, variant.Price, variant.CompareAtPrice, variant.CostPerItem, variant.InventoryQuantity, variant.Weight, variant.WeightUnit, variant.RequiresShipping, variant.IsTaxable, variant.Position, variant.UpdatedAt)

	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to update variant")
	}

	if params.OptionValueIDs != nil {
		_, err = tx.Exec(ctx, `DELETE FROM variant_option_values WHERE variant_id = $1`, variant.ID)
		if err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to delete old option values")
		}

		for _, optionValueID := range params.OptionValueIDs {
			_, err = tx.Exec(ctx, `
				INSERT INTO variant_option_values (variant_id, option_value_id)
				VALUES ($1, $2)
			`, variant.ID, optionValueID)

			if err != nil {
				return nil, errs.WrapCode(err, errs.Internal, "failed to link variant to option value")
			}
		}
	}

	if params.ImageIDs != nil {
		_, err = tx.Exec(ctx, `DELETE FROM variant_media WHERE variant_id = $1`, variant.ID)
		if err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to delete old variant media")
		}

		for i, mediaID := range params.ImageIDs {
			_, err = tx.Exec(ctx, `
				INSERT INTO variant_media (variant_id, media_id, position)
				VALUES ($1, $2, $3)
			`, variant.ID, mediaID, i)

			if err != nil {
				return nil, errs.WrapCode(err, errs.Internal, "failed to link variant to media")
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to commit transaction")
	}

	variant.OptionValues, err = s.getVariantOptionValues(ctx, variant.ID)
	if err != nil {
		return nil, err
	}

	variant.ImageIDs, err = s.getVariantImageIDs(ctx, variant.ID)
	if err != nil {
		return nil, err
	}

	return variant, nil
}

// DeleteVariant deletes a variant.
//
//encore:api auth method=DELETE path=/variants/:variantID
func (s *Service) DeleteVariant(ctx context.Context, variantID string) error {
	if _, ok := auth.UserID(); !ok {
		return &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	result, err := s.db.Exec(ctx, `DELETE FROM product_variants WHERE id = $1`, variantID)
	if err != nil {
		return errs.WrapCode(err, errs.Internal, "failed to delete variant")
	}

	if result.RowsAffected() == 0 {
		return &errs.Error{Code: errs.NotFound, Message: "variant not found"}
	}

	return nil
}

func (s *Service) getVariantByID(ctx context.Context, variantID string) (*ProductVariant, error) {
	var v ProductVariant
	err := s.db.QueryRow(ctx, `
		SELECT id, product_id, title, sku, barcode, price, compare_at_price, cost_per_item, inventory_quantity, weight, weight_unit, requires_shipping, is_taxable, position, created_at, updated_at
		FROM product_variants
		WHERE id = $1
	`, variantID).Scan(&v.ID, &v.ProductID, &v.Title, &v.SKU, &v.Barcode, &v.Price, &v.CompareAtPrice, &v.CostPerItem, &v.InventoryQuantity, &v.Weight, &v.WeightUnit, &v.RequiresShipping, &v.IsTaxable, &v.Position, &v.CreatedAt, &v.UpdatedAt)

	if err == sqldb.ErrNoRows {
		return nil, &errs.Error{Code: errs.NotFound, Message: "variant not found"}
	} else if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to query variant")
	}

	return &v, nil
}

func (s *Service) getProductVariants(ctx context.Context, productID string) ([]ProductVariant, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, product_id, title, sku, barcode, price, compare_at_price, cost_per_item, inventory_quantity, weight, weight_unit, requires_shipping, is_taxable, position, created_at, updated_at
		FROM product_variants
		WHERE product_id = $1
		ORDER BY position
	`, productID)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to query variants")
	}
	defer rows.Close()

	var variants []ProductVariant
	for rows.Next() {
		var v ProductVariant
		err := rows.Scan(&v.ID, &v.ProductID, &v.Title, &v.SKU, &v.Barcode, &v.Price, &v.CompareAtPrice, &v.CostPerItem, &v.InventoryQuantity, &v.Weight, &v.WeightUnit, &v.RequiresShipping, &v.IsTaxable, &v.Position, &v.CreatedAt, &v.UpdatedAt)
		if err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to scan variant")
		}

		v.OptionValues, err = s.getVariantOptionValues(ctx, v.ID)
		if err != nil {
			return nil, err
		}

		v.ImageIDs, err = s.getVariantImageIDs(ctx, v.ID)
		if err != nil {
			return nil, err
		}

		variants = append(variants, v)
	}

	return variants, nil
}

func (s *Service) getVariantOptionValues(ctx context.Context, variantID string) ([]ProductOptionValue, error) {
	rows, err := s.db.Query(ctx, `
		SELECT pov.id, pov.option_id, pov.value, pov.position
		FROM product_option_values pov
		JOIN variant_option_values vov ON pov.id = vov.option_value_id
		WHERE vov.variant_id = $1
		ORDER BY pov.position
	`, variantID)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to query variant option values")
	}
	defer rows.Close()

	var values []ProductOptionValue
	for rows.Next() {
		var v ProductOptionValue
		err := rows.Scan(&v.ID, &v.OptionID, &v.Value, &v.Position)
		if err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to scan option value")
		}

		v.ImageIDs, err = s.getOptionValueImageIDs(ctx, v.ID)
		if err != nil {
			return nil, err
		}

		values = append(values, v)
	}

	return values, nil
}
