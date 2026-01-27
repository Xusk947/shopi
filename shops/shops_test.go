package shops

import (
	"context"
	"testing"

	"encore.dev/beta/auth"
	"encore.dev/et"
	"github.com/stretchr/testify/require"
)

func TestCreateShop(t *testing.T) {
	userID := auth.UID("018d46e0-0000-7000-8000-000000000000") // Valid UUID v7 string
	ctx := context.Background()
	service := &Service{db: shopsDB}

	t.Run("Create success", func(t *testing.T) {
		et.OverrideAuthInfo(userID, nil)
		params := &CreateShopParams{
			Name: "My Awesome Shop",
		}
		resp, err := service.CreateShop(ctx, params)
		require.NoError(t, err)
		require.NotNil(t, resp)
		require.NotNil(t, resp.Shop)
		require.Equal(t, "My Awesome Shop", resp.Shop.Name)
		require.Equal(t, "my-awesome-shop", resp.Shop.Slug)
		require.Equal(t, string(userID), resp.Shop.UserID)
		require.NotEmpty(t, resp.Shop.ID)
	})

	t.Run("Duplicate slug handling", func(t *testing.T) {
		et.OverrideAuthInfo(userID, nil)
		params := &CreateShopParams{
			Name: "My Awesome Shop",
		}
		resp, err := service.CreateShop(ctx, params)
		require.NoError(t, err)
		require.NotNil(t, resp)
		require.NotNil(t, resp.Shop)
		require.Equal(t, "my-awesome-shop-1", resp.Shop.Slug)
	})

	t.Run("Custom slug", func(t *testing.T) {
		et.OverrideAuthInfo(userID, nil)
		customSlug := "unique-slug"
		params := &CreateShopParams{
			Name: "My Awesome Shop",
			Slug: &customSlug,
		}
		resp, err := service.CreateShop(ctx, params)
		require.NoError(t, err)
		require.NotNil(t, resp)
		require.NotNil(t, resp.Shop)
		require.Equal(t, "unique-slug", resp.Shop.Slug)
	})
}
