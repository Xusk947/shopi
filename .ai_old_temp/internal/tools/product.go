package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"encore.app/products"
)

// CreateProductTool creates a new product.
type CreateProductTool struct {
	Ctx             context.Context
	ShopID          string
	OnEntityUpdated OnEntityUpdated
}

func (t *CreateProductTool) Name() string {
	return "create_product"
}

func (t *CreateProductTool) Description() string {
	return "Creates a new product in the shop. Input JSON: 'title', 'description', 'price', and optionally 'tags', 'product_type', 'vendor', 'image_ids' (array of media IDs from uploaded chat images)."
}

func (t *CreateProductTool) Call(ctx context.Context, input string) (string, error) {
	var params struct {
		Title       string   `json:"title"`
		Description string   `json:"description"`
		Price       float64  `json:"price"`
		Tags        []string `json:"tags"`
		ProductType string   `json:"product_type"`
		Vendor      string   `json:"vendor"`
		ImageIDs    []string `json:"image_ids"`
	}
	if err := json.Unmarshal([]byte(input), &params); err != nil {
		return "", fmt.Errorf("invalid input: %v", err)
	}

	prodResp, err := products.CreateProduct(t.Ctx, &products.CreateProductParams{
		ShopID:      t.ShopID,
		Title:       params.Title,
		Description: &params.Description,
		ProductType: &params.ProductType,
		Vendor:      &params.Vendor,
		Tags:        params.Tags,
		ImageIDs:    params.ImageIDs,
	})
	if err != nil {
		return "", fmt.Errorf("failed to create product: %v", err)
	}

	price := params.Price
	_, err = products.CreateVariant(t.Ctx, prodResp.Product.ID, &products.CreateVariantParams{
		ProductID: prodResp.Product.ID,
		Title:     "Default",
		Price:     &price,
	})
	if err != nil {
		return "", fmt.Errorf("failed to create product variant: %v", err)
	}
	if t.OnEntityUpdated != nil {
		t.OnEntityUpdated("product", prodResp.Product.ID)
	}
	return fmt.Sprintf("Product '%s' created successfully with ID=%s", prodResp.Product.Title, prodResp.Product.ID), nil
}

// UpdateProductTool updates a product (title, description, tags, vendor, type, images, status).
type UpdateProductTool struct {
	Ctx             context.Context
	OnEntityUpdated OnEntityUpdated
}

func (t *UpdateProductTool) Name() string { return "update_product" }

func (t *UpdateProductTool) Description() string {
	return "Updates a product. Input JSON: {\"product_id\": \"...\" (required), \"title\": \"...\", \"description\": \"...\", \"tags\": [\"tag1\"], \"vendor\": \"...\", \"product_type\": \"...\", \"status\": \"draft\"|\"active\", \"image_ids\": [\"id1\", ...]}. All except product_id optional."
}

func (t *UpdateProductTool) Call(ctx context.Context, input string) (string, error) {
	var params struct {
		ProductID   string   `json:"product_id"`
		Title       *string  `json:"title"`
		Description *string  `json:"description"`
		Tags        []string `json:"tags"`
		Vendor      *string  `json:"vendor"`
		ProductType *string  `json:"product_type"`
		Status      *string  `json:"status"`
		ImageIDs    []string `json:"image_ids"`
	}
	if err := json.Unmarshal([]byte(input), &params); err != nil {
		return "", fmt.Errorf("invalid input: %v", err)
	}
	if params.ProductID == "" {
		return "", fmt.Errorf("product_id is required")
	}
	up := products.UpdateProductParams{
		Title:       params.Title,
		Description: params.Description,
		Tags:        params.Tags,
		Vendor:      params.Vendor,
		ProductType: params.ProductType,
		ImageIDs:    params.ImageIDs,
	}
	if len(params.ImageIDs) > 0 {
		up.ImageIDs = params.ImageIDs
	}
	if params.Status != nil {
		st := products.ProductStatus(*params.Status)
		up.Status = &st
	}
	_, err := products.UpdateProduct(t.Ctx, params.ProductID, &up)
	if err != nil {
		return "", fmt.Errorf("failed to update product: %v", err)
	}
	if t.OnEntityUpdated != nil {
		t.OnEntityUpdated("product", params.ProductID)
	}
	return "Product updated successfully.", nil
}

// CreateProductOptionTool adds an option (e.g. Size, Color) to a product.
type CreateProductOptionTool struct {
	Ctx context.Context
}

func (t *CreateProductOptionTool) Name() string { return "create_product_option" }

func (t *CreateProductOptionTool) Description() string {
	return "Adds an option to a product (e.g. Size, Color). Input JSON: {\"product_id\": \"...\", \"name\": \"Size\", \"position\": 0, \"values\": [{\"value\": \"S\"}, {\"value\": \"M\"}, {\"value\": \"L\"}]}. Optionally each value can have \"image_ids\": []."
}

func (t *CreateProductOptionTool) Call(ctx context.Context, input string) (string, error) {
	var params struct {
		ProductID string `json:"product_id"`
		Name      string `json:"name"`
		Position  int    `json:"position"`
		Values    []struct {
			Value    string   `json:"value"`
			ImageIDs []string `json:"image_ids"`
		} `json:"values"`
	}
	if err := json.Unmarshal([]byte(input), &params); err != nil {
		return "", fmt.Errorf("invalid input: %v", err)
	}
	if params.ProductID == "" || params.Name == "" {
		return "", fmt.Errorf("product_id and name are required")
	}
	values := make([]products.CreateOptionValueParams, len(params.Values))
	for i, v := range params.Values {
		values[i] = products.CreateOptionValueParams{Value: v.Value, ImageIDs: v.ImageIDs}
	}
	opts := &products.CreateOptionParams{
		ProductID: params.ProductID,
		Name:      params.Name,
		Position:  params.Position,
		Values:    values,
	}
	resp, err := products.CreateOption(t.Ctx, params.ProductID, opts)
	if err != nil {
		return "", fmt.Errorf("failed to create option: %v", err)
	}
	return fmt.Sprintf("Option '%s' created for product (id=%s).", resp.Option.Name, resp.Option.ID), nil
}

// CreateProductVariantTool adds a variant (e.g. default or size/color combo) to a product.
type CreateProductVariantTool struct {
	Ctx context.Context
}

func (t *CreateProductVariantTool) Name() string { return "create_product_variant" }

func (t *CreateProductVariantTool) Description() string {
	return "Adds a variant to a product (price, title). Input JSON: {\"product_id\": \"...\", \"title\": \"Default\", \"price\": 99.99, \"option_value_ids\": [], \"image_ids\": []}. title and price recommended."
}

func (t *CreateProductVariantTool) Call(ctx context.Context, input string) (string, error) {
	var params struct {
		ProductID      string   `json:"product_id"`
		Title          string   `json:"title"`
		Price          *float64 `json:"price"`
		OptionValueIDs []string `json:"option_value_ids"`
		ImageIDs       []string `json:"image_ids"`
	}
	if err := json.Unmarshal([]byte(input), &params); err != nil {
		return "", fmt.Errorf("invalid input: %v", err)
	}
	if params.ProductID == "" {
		return "", fmt.Errorf("product_id is required")
	}
	if params.Title == "" {
		params.Title = "Default"
	}
	opts := &products.CreateVariantParams{
		ProductID:      params.ProductID,
		Title:          params.Title,
		Price:          params.Price,
		OptionValueIDs: params.OptionValueIDs,
		ImageIDs:       params.ImageIDs,
	}
	resp, err := products.CreateVariant(t.Ctx, params.ProductID, opts)
	if err != nil {
		return "", fmt.Errorf("failed to create variant: %v", err)
	}
	return fmt.Sprintf("Variant '%s' created (id=%s). Price: %v", resp.Variant.Title, resp.Variant.ID, resp.Variant.Price), nil
}

// UpdateProductVariantTool updates a variant (e.g. price, title).
type UpdateProductVariantTool struct {
	Ctx context.Context
}

func (t *UpdateProductVariantTool) Name() string { return "update_product_variant" }

func (t *UpdateProductVariantTool) Description() string {
	return "Updates a product variant. Input JSON: {\"variant_id\": \"...\", \"title\": \"...\", \"price\": 99.99, \"inventory_quantity\": 10}. All except variant_id optional."
}

func (t *UpdateProductVariantTool) Call(ctx context.Context, input string) (string, error) {
	var params struct {
		VariantID         string   `json:"variant_id"`
		Title             *string  `json:"title"`
		Price             *float64 `json:"price"`
		InventoryQuantity *int     `json:"inventory_quantity"`
	}
	if err := json.Unmarshal([]byte(input), &params); err != nil {
		return "", fmt.Errorf("invalid input: %v", err)
	}
	if params.VariantID == "" {
		return "", fmt.Errorf("variant_id is required")
	}
	up := products.UpdateVariantParams{
		Title:             params.Title,
		Price:             params.Price,
		InventoryQuantity: params.InventoryQuantity,
	}
	_, err := products.UpdateVariant(t.Ctx, params.VariantID, &up)
	if err != nil {
		return "", fmt.Errorf("failed to update variant: %v", err)
	}
	return "Variant updated successfully.", nil
}
