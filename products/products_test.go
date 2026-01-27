package products

import (
	"context"
	"testing"

	"encore.dev/beta/auth"
	"encore.dev/et"
	"github.com/stretchr/testify/require"
)

func TestProductsCRUD(t *testing.T) {
	userID := auth.UID("018d46e0-0000-7000-8000-000000000000")
	shopID := "018d46e0-0000-7000-8000-000000000001"
	ctx := context.Background()
	service := &Service{db: productsDB}

	var productID string
	var optionID string
	var optionValueIDs []string
	var variantID string

	t.Run("Create product draft", func(t *testing.T) {
		et.OverrideAuthInfo(userID, nil)
		desc := "Amazing Nike running shoes"
		resp, err := service.CreateProduct(ctx, &CreateProductParams{
			ShopID:      shopID,
			Title:       "Nike Air Max",
			Description: &desc,
			Tags:        []string{"shoes", "running", "nike"},
		})
		require.NoError(t, err)
		require.NotNil(t, resp.Product)
		require.Equal(t, "Nike Air Max", resp.Product.Title)
		require.Equal(t, "nike-air-max", resp.Product.Slug)
		require.Equal(t, StatusDraft, resp.Product.Status)
		productID = resp.Product.ID
	})

	t.Run("Create product option (Size)", func(t *testing.T) {
		et.OverrideAuthInfo(userID, nil)
		resp, err := service.CreateOption(ctx, productID, &CreateOptionParams{
			ProductID: productID,
			Name:      "Size",
			Position:  0,
			Values: []CreateOptionValueParams{
				{Value: "S"},
				{Value: "M"},
				{Value: "L"},
				{Value: "XL"},
			},
		})
		require.NoError(t, err)
		require.NotNil(t, resp.Option)
		require.Equal(t, "Size", resp.Option.Name)
		require.Len(t, resp.Option.Values, 4)
		optionID = resp.Option.ID
		for _, v := range resp.Option.Values {
			optionValueIDs = append(optionValueIDs, v.ID)
		}
	})

	t.Run("Create product variant", func(t *testing.T) {
		et.OverrideAuthInfo(userID, nil)
		price := 129.99
		sku := "NIKE-AM-S"
		resp, err := service.CreateVariant(ctx, productID, &CreateVariantParams{
			ProductID:         productID,
			Title:             "Nike Air Max - Size S",
			SKU:               &sku,
			Price:             &price,
			InventoryQuantity: 50,
			RequiresShipping:  true,
			IsTaxable:         true,
			Position:          0,
			OptionValueIDs:    []string{optionValueIDs[0]}, // Size S
		})
		require.NoError(t, err)
		require.NotNil(t, resp.Variant)
		require.Equal(t, "Nike Air Max - Size S", resp.Variant.Title)
		require.Equal(t, 129.99, *resp.Variant.Price)
		require.Len(t, resp.Variant.OptionValues, 1)
		variantID = resp.Variant.ID
	})

	t.Run("Get product with options and variants", func(t *testing.T) {
		et.OverrideAuthInfo(userID, nil)
		product, err := service.GetProduct(ctx, productID)
		require.NoError(t, err)
		require.NotNil(t, product)
		require.Len(t, product.Options, 1)
		require.Len(t, product.Variants, 1)
	})

	t.Run("Update product to active", func(t *testing.T) {
		et.OverrideAuthInfo(userID, nil)
		status := StatusActive
		product, err := service.UpdateProduct(ctx, productID, &UpdateProductParams{
			Status: &status,
		})
		require.NoError(t, err)
		require.Equal(t, StatusActive, product.Status)
		require.NotNil(t, product.PublishedAt)
	})

	t.Run("List products", func(t *testing.T) {
		et.OverrideAuthInfo(userID, nil)
		resp, err := service.ListProducts(ctx, &ListProductsParams{
			ShopID: shopID,
			Limit:  10,
		})
		require.NoError(t, err)
		require.GreaterOrEqual(t, len(resp.Products), 1)
	})

	t.Run("Update variant", func(t *testing.T) {
		et.OverrideAuthInfo(userID, nil)
		newPrice := 99.99
		variant, err := service.UpdateVariant(ctx, variantID, &UpdateVariantParams{
			Price: &newPrice,
		})
		require.NoError(t, err)
		require.Equal(t, 99.99, *variant.Price)
	})

	t.Run("Delete variant", func(t *testing.T) {
		et.OverrideAuthInfo(userID, nil)
		err := service.DeleteVariant(ctx, variantID)
		require.NoError(t, err)
	})

	t.Run("Delete option", func(t *testing.T) {
		et.OverrideAuthInfo(userID, nil)
		err := service.DeleteOption(ctx, optionID)
		require.NoError(t, err)
	})

	t.Run("Delete product", func(t *testing.T) {
		et.OverrideAuthInfo(userID, nil)
		err := service.DeleteProduct(ctx, productID)
		require.NoError(t, err)
	})
}
