package auth

import (
	"context"
	"testing"

	"encore.dev/beta/auth"
	"encore.dev/beta/errs"
	"encore.dev/et"
	"github.com/stretchr/testify/assert"
)

func TestAuth(t *testing.T) {
	ctx := context.Background()
	service, err := initService()
	assert.NoError(t, err)

	t.Run("Register and Login", func(t *testing.T) {
		email := "test@example.com"
		password := "password123"

		// 1. Register
		resp, err := service.Register(ctx, &RegisterParams{
			Email:    email,
			Password: password,
		})
		assert.NoError(t, err)
		assert.NotNil(t, resp)
		assert.Equal(t, email, *resp.User.Email)
		assert.NotEmpty(t, resp.Token)

		// 2. Login
		loginResp, err := service.Login(ctx, &LoginParams{
			Email:    email,
			Password: password,
		})
		assert.NoError(t, err)
		assert.NotNil(t, loginResp)
		assert.Equal(t, email, *loginResp.User.Email)
		assert.NotEmpty(t, loginResp.Token)

		// 3. Test Me endpoint (requires auth)
		// We need to mock the auth data for the Me endpoint call
		authData := &AuthData{
			User:  loginResp.User,
			Token: loginResp.Token,
		}

		// Use et.OverrideAuthInfo to simulate an authenticated request
		et.OverrideAuthInfo(auth.UID(loginResp.User.ID), authData)
		meResp, err := service.Me(ctx)
		assert.NoError(t, err)
		assert.Equal(t, email, *meResp.Email)

		// 4. Test AuthHandler
		uid, validatedAuthData, err := service.AuthHandler(ctx, loginResp.Token)
		assert.NoError(t, err)
		assert.Equal(t, auth.UID(loginResp.User.ID), uid)
		assert.Equal(t, email, *validatedAuthData.User.Email)

		// 5. Logout
		err = service.Logout(ctx)
		assert.NoError(t, err)

		// 6. Verify token is gone
		_, _, err = service.AuthHandler(ctx, loginResp.Token)
		assert.Error(t, err)
		assert.Equal(t, errs.Unauthenticated, err.(*errs.Error).Code)
	})

	t.Run("Invalid Login", func(t *testing.T) {
		_, err := service.Login(ctx, &LoginParams{
			Email:    "nonexistent@example.com",
			Password: "wrongpassword",
		})
		assert.Error(t, err)
		assert.Equal(t, errs.Unauthenticated, err.(*errs.Error).Code)
	})

	t.Run("Registration Duplicate", func(t *testing.T) {
		email := "duplicate@example.com"
		_, err := service.Register(ctx, &RegisterParams{
			Email:    email,
			Password: "password",
		})
		assert.NoError(t, err)

		_, err = service.Register(ctx, &RegisterParams{
			Email:    email,
			Password: "password",
		})
		assert.Error(t, err)
		assert.Equal(t, errs.AlreadyExists, err.(*errs.Error).Code)
	})
}
