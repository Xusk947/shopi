package tools

import (
	"encoding/json"
	"fmt"

	"encore.app/products"
	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
)

// CreateProductInput — вход для create_product. shop_id из контекста. Обязателен только title; price убран из дефолта.
type CreateProductInput struct {
	Title       string    `json:"title" jsonschema_description:"Product title (required)"`
	Description *string   `json:"description,omitempty" jsonschema_description:"Product description"`
	Tags        *[]string `json:"tags,omitempty" jsonschema_description:"Tags for the product"`
	ProductType *string   `json:"product_type,omitempty" jsonschema_description:"Product type (e.g. physical)"`
	Vendor      *string   `json:"vendor,omitempty" jsonschema_description:"Vendor name (e.g. Nike)"`
	ImageIDs    *[]string `json:"image_ids,omitempty" jsonschema_description:"Media IDs for main product images"`
}

// UpdateProductInput — вход для update_product.
type UpdateProductInput struct {
	ProductID   string   `json:"product_id" jsonschema_description:"ID of the product to update (required)"`
	Title       *string  `json:"title,omitempty" jsonschema_description:"New title"`
	Description *string  `json:"description,omitempty" jsonschema_description:"New description"`
	Tags        []string `json:"tags,omitempty" jsonschema_description:"New tags"`
	Vendor      *string  `json:"vendor,omitempty" jsonschema_description:"Vendor"`
	ProductType *string  `json:"product_type,omitempty" jsonschema_description:"Product type"`
	Status      *string  `json:"status,omitempty" jsonschema_description:"draft or active"`
	ImageIDs    []string `json:"image_ids,omitempty" jsonschema_description:"New list of media IDs for product images"`
}

// CreateProductOptionValue — одно значение опции (например Color: Зелёный) с опциональными картинками на значение.
type CreateProductOptionValue struct {
	Value    string    `json:"value" jsonschema_description:"Display value (e.g. Зелёный, Красный, S, M)"`
	ImageIDs *[]string `json:"image_ids,omitempty" jsonschema_description:"Media IDs for this option value (e.g. one image per color)"`
}

// CreateProductOptionInput — вход для create_product_option (опция типа Цвет/Размер с значениями и картинками).
type CreateProductOptionInput struct {
	ProductID string                    `json:"product_id" jsonschema_description:"Product ID (required)"`
	Name      string                    `json:"name" jsonschema_description:"Option name (e.g. Color, Size)"`
	Position  int                       `json:"position" jsonschema_description:"Display order (0, 1, ...)"`
	Values    []CreateProductOptionValue `json:"values" jsonschema_description:"List of values; each can have image_ids (e.g. green/red with different images)"`
}

// CreateProductVariantInput — вход для create_product_variant (вариант с ценой и/или привязкой к опциям и своими картинками).
type CreateProductVariantInput struct {
	ProductID      string    `json:"product_id" jsonschema_description:"Product ID (required)"`
	Title          string    `json:"title" jsonschema_description:"Variant title (e.g. Default, or Green, or Size S)"`
	Price          *float64  `json:"price,omitempty" jsonschema_description:"Price for this variant"`
	OptionValueIDs *[]string `json:"option_value_ids,omitempty" jsonschema_description:"IDs of option values (from create_product_option) for this variant"`
	ImageIDs       *[]string `json:"image_ids,omitempty" jsonschema_description:"Media IDs for this variant (e.g. user-attached image per color)"`
}

// UpdateProductVariantInput — вход для update_product_variant.
type UpdateProductVariantInput struct {
	VariantID         string   `json:"variant_id" jsonschema_description:"Variant ID (required)"`
	Title             *string  `json:"title,omitempty" jsonschema_description:"New title"`
	Price             *float64 `json:"price,omitempty" jsonschema_description:"New price"`
	InventoryQuantity *int     `json:"inventory_quantity,omitempty" jsonschema_description:"Stock quantity"`
}

// unmarshalToolInput конвертирует input от Genkit (map[string]any или struct) в целевую структуру.
func unmarshalToolInput(in any, target any) error {
	b, err := json.Marshal(in)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, target)
}

// createProductInputSchema — только title обязателен; остальные поля опциональны (Genkit infer помечает их required).
var createProductInputSchema = map[string]any{
	"type": "object",
	"properties": map[string]any{
		"title":        map[string]any{"type": "string", "description": "Product title (required)"},
		"description":  map[string]any{"type": "string", "description": "Product description"},
		"tags":         map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Tags for the product"},
		"product_type": map[string]any{"type": "string", "description": "Product type (e.g. physical)"},
		"vendor":       map[string]any{"type": "string", "description": "Vendor name (e.g. Nike)"},
		"image_ids":    map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Media IDs for main product images"},
	},
	"required": []any{"title"},
}

func registerProductTools(g *genkit.Genkit) []ai.ToolRef {
	createProduct := genkit.DefineTool(g, "create_product",
		"Creates a new product in the shop. Requires shop context. Input: title (required); optional description, tags, product_type, vendor, image_ids. Does NOT set price — add variants with create_product_variant (and options with create_product_option for colors/sizes).",
		func(tc *ai.ToolContext, in any) (string, error) {
			var input CreateProductInput
			if err := unmarshalToolInput(in, &input); err != nil {
				return "", fmt.Errorf("create_product input: %w", err)
			}
			if input.Title == "" {
				return "", fmt.Errorf("title is required")
			}
			shopID := ShopIDFromContext(tc.Context)
			if shopID == "" {
				return "", fmt.Errorf("shop_id is required: set it in the chat context or request")
			}
			var tags, imageIDs []string
			if input.Tags != nil {
				tags = *input.Tags
			}
			if input.ImageIDs != nil {
				imageIDs = *input.ImageIDs
			}
			params := &products.CreateProductParams{
				ShopID:      shopID,
				Title:      input.Title,
				Description: input.Description,
				Vendor:     input.Vendor,
				ProductType: input.ProductType,
				Tags:       tags,
				ImageIDs:   imageIDs,
			}
			resp, err := products.CreateProduct(tc.Context, params)
			if err != nil {
				return "", fmt.Errorf("create product: %w", err)
			}
			_, err = products.CreateVariant(tc.Context, resp.Product.ID, &products.CreateVariantParams{
				ProductID: resp.Product.ID,
				Title:     "Default",
			})
			if err != nil {
				return "", fmt.Errorf("create default variant: %w", err)
			}
			return fmt.Sprintf("Product '%s' created with id=%s. Add options (e.g. Color) with create_product_option, then variants with create_product_variant.", resp.Product.Title, resp.Product.ID), nil
		},
		ai.WithInputSchema(createProductInputSchema),
	)

	updateProduct := genkit.DefineTool(g, "update_product",
		"Updates a product. Requires product_id. All other fields optional: title, description, tags, vendor, product_type, status (draft or active), image_ids.",
		func(tc *ai.ToolContext, in UpdateProductInput) (string, error) {
			if in.ProductID == "" {
				return "", fmt.Errorf("product_id is required")
			}
			var status *products.ProductStatus
			if in.Status != nil {
				s := products.ProductStatus(*in.Status)
				status = &s
			}
			params := &products.UpdateProductParams{
				Title:       in.Title,
				Description: in.Description,
				Tags:        in.Tags,
				Vendor:      in.Vendor,
				ProductType: in.ProductType,
				Status:      status,
				ImageIDs:    in.ImageIDs,
			}
			if len(in.ImageIDs) > 0 {
				params.ImageIDs = in.ImageIDs
			}
			_, err := products.UpdateProduct(tc.Context, in.ProductID, params)
			if err != nil {
				return "", fmt.Errorf("update product: %w", err)
			}
			return "Product updated successfully.", nil
		},
	)

	createOption := genkit.DefineTool(g, "create_product_option",
		"Adds an option to a product (e.g. Color, Size). Input: product_id, name, position, values (each: value, optional image_ids). Use for e.g. Color with values Green/Red and different image per value.",
		func(tc *ai.ToolContext, in CreateProductOptionInput) (string, error) {
			if in.ProductID == "" || in.Name == "" {
				return "", fmt.Errorf("product_id and name are required")
			}
			values := make([]products.CreateOptionValueParams, len(in.Values))
			for i, v := range in.Values {
				imageIDs := []string(nil)
				if v.ImageIDs != nil {
					imageIDs = *v.ImageIDs
				}
				values[i] = products.CreateOptionValueParams{Value: v.Value, ImageIDs: imageIDs}
			}
			params := &products.CreateOptionParams{
				ProductID: in.ProductID,
				Name:      in.Name,
				Position:  in.Position,
				Values:    values,
			}
			resp, err := products.CreateOption(tc.Context, in.ProductID, params)
			if err != nil {
				return "", fmt.Errorf("create option: %w", err)
			}
			// Return value IDs so AI can use them in create_product_variant(option_value_ids)
			var valueIDs []string
			for _, v := range resp.Option.Values {
				valueIDs = append(valueIDs, v.Value+"="+v.ID)
			}
			return fmt.Sprintf("Option '%s' added (option id=%s). Use these option_value_ids in create_product_variant: %v", resp.Option.Name, resp.Option.ID, valueIDs), nil
		},
	)

	createVariant := genkit.DefineTool(g, "create_product_variant",
		"Adds a variant to a product. Input: product_id, title (e.g. Green, Size S), optional price, option_value_ids (from create_product_option), image_ids (media for this variant). Use after create_product_option to add one variant per option value with its own price/image.",
		func(tc *ai.ToolContext, in CreateProductVariantInput) (string, error) {
			if in.ProductID == "" {
				return "", fmt.Errorf("product_id is required")
			}
			title := in.Title
			if title == "" {
				title = "Default"
			}
			var optionValueIDs []string
			if in.OptionValueIDs != nil {
				optionValueIDs = *in.OptionValueIDs
			}
			var imageIDs []string
			if in.ImageIDs != nil {
				imageIDs = *in.ImageIDs
			}
			params := &products.CreateVariantParams{
				ProductID:      in.ProductID,
				Title:          title,
				Price:          in.Price,
				OptionValueIDs: optionValueIDs,
				ImageIDs:       imageIDs,
			}
			resp, err := products.CreateVariant(tc.Context, in.ProductID, params)
			if err != nil {
				return "", fmt.Errorf("create variant: %w", err)
			}
			return fmt.Sprintf("Variant '%s' created (id=%s)", resp.Variant.Title, resp.Variant.ID), nil
		},
	)

	updateVariant := genkit.DefineTool(g, "update_product_variant",
		"Updates a product variant. Requires variant_id. Optional: title, price, inventory_quantity.",
		func(tc *ai.ToolContext, in UpdateProductVariantInput) (string, error) {
			if in.VariantID == "" {
				return "", fmt.Errorf("variant_id is required")
			}
			_, err := products.UpdateVariant(tc.Context, in.VariantID, &products.UpdateVariantParams{
				Title:             in.Title,
				Price:             in.Price,
				InventoryQuantity: in.InventoryQuantity,
			})
			if err != nil {
				return "", fmt.Errorf("update variant: %w", err)
			}
			return "Variant updated successfully.", nil
		},
	)

	deleteProduct := genkit.DefineTool(g, "delete_product",
		"Deletes a product and all its variants/options. Requires product_id. Use only when user explicitly asks to delete or remove a product.",
		func(tc *ai.ToolContext, in struct {
			ProductID string `json:"product_id" jsonschema_description:"ID of the product to delete (required)"`
		}) (string, error) {
			if in.ProductID == "" {
				return "", fmt.Errorf("product_id is required")
			}
			if err := products.DeleteProduct(tc.Context, in.ProductID); err != nil {
				return "", fmt.Errorf("delete product: %w", err)
			}
			return "Product deleted successfully.", nil
		},
	)

	return []ai.ToolRef{createProduct, updateProduct, createOption, createVariant, updateVariant, deleteProduct}
}
