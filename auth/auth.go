package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"time"

	"encore.app/auth/internal"
	"encore.dev/beta/auth"
	"encore.dev/beta/errs"
	"golang.org/x/crypto/bcrypt"
)

var secrets struct {
	GoogleClientID     string
	GoogleClientSecret string
}

type RegisterParams struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthResponse struct {
	Token        string `json:"token"`
	RefreshToken string `json:"refresh_token"`
	User         *User  `json:"user"`
}

// Register registers a new user with email and password.
//
//encore:api public method=POST path=/auth/register
func (s *Service) Register(ctx context.Context, p *RegisterParams) (*AuthResponse, error) {
	if p.Email == "" || p.Password == "" {
		return nil, &errs.Error{
			Code:    errs.InvalidArgument,
			Message: "email and password are required",
		}
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(p.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to hash password")
	}

	var userID string
	// Create user and auth method in a transaction
	tx, err := authDB.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	err = tx.QueryRow(ctx, `
		INSERT INTO users (email)
		VALUES ($1)
		RETURNING id
	`, p.Email).Scan(&userID)
	if err != nil {
		return nil, errs.WrapCode(err, errs.AlreadyExists, "user already exists")
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO auth_methods (user_id, method_type, method_data)
		VALUES ($1, $2, $3)
	`, userID, MethodPassword, hashedPassword)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return s.createSession(ctx, userID)
}

type LoginParams struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Login authenticates a user with email and password.
//
//encore:api public method=POST path=/auth/login
func (s *Service) Login(ctx context.Context, p *LoginParams) (*AuthResponse, error) {
	var userID string
	var hashedPassword []byte

	err := authDB.QueryRow(ctx, `
		SELECT u.id, am.method_data
		FROM users u
		JOIN auth_methods am ON u.id = am.user_id
		WHERE u.email = $1 AND am.method_type = $2 AND am.is_active = true
	`, p.Email, MethodPassword).Scan(&userID, &hashedPassword)
	if err != nil {
		return nil, &errs.Error{
			Code:    errs.Unauthenticated,
			Message: "invalid email or password",
		}
	}

	if err := bcrypt.CompareHashAndPassword(hashedPassword, []byte(p.Password)); err != nil {
		return nil, &errs.Error{
			Code:    errs.Unauthenticated,
			Message: "invalid email or password",
		}
	}

	return s.createSession(ctx, userID)
}

func (s *Service) createSession(ctx context.Context, userID string) (*AuthResponse, error) {
	token, err := generateRandomToken(32)
	if err != nil {
		return nil, err
	}
	refreshToken, err := generateRandomToken(32)
	if err != nil {
		return nil, err
	}

	expiresAt := time.Now().Add(24 * time.Hour)

	_, err = authDB.Exec(ctx, `
		INSERT INTO sessions (user_id, token, refresh_token, expires_at)
		VALUES ($1, $2, $3, $4)
	`, userID, token, refreshToken, expiresAt)
	if err != nil {
		return nil, err
	}

	user, err := s.GetUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{
		Token:        token,
		RefreshToken: refreshToken,
		User:         user,
	}, nil
}

func (s *Service) GetUser(ctx context.Context, userID string) (*User, error) {
	var u User
	err := authDB.QueryRow(ctx, `
		SELECT id, email, phone_number, telegram_username, telegram_id, avatar_url, created_at, updated_at
		FROM users
		WHERE id = $1
	`, userID).Scan(&u.ID, &u.Email, &u.PhoneNumber, &u.TelegramUsername, &u.TelegramID, &u.AvatarURL, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func generateRandomToken(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

type AuthData struct {
	User  *User
	Token string
}

type GoogleLoginResponse struct {
	AuthURL string `json:"auth_url"`
}

// GoogleLogin returns the URL for Google OAuth login.
//
//encore:api public method=GET path=/auth/google/login
func (s *Service) GoogleLogin(ctx context.Context) (*GoogleLoginResponse, error) {
	config := internal.GetGoogleConfig(secrets.GoogleClientID, secrets.GoogleClientSecret)
	state, err := generateRandomToken(16)
	if err != nil {
		return nil, err
	}
	// In a real app, you'd save the state in a cookie or cache to verify it in the callback.
	url := config.AuthCodeURL(state)
	return &GoogleLoginResponse{AuthURL: url}, nil
}

type GoogleCallbackParams struct {
	Code  string `json:"code"`
	State string `json:"state"`
}

// GoogleCallback handles the Google OAuth callback.
//
//encore:api public method=GET path=/auth/google/callback
func (s *Service) GoogleCallback(ctx context.Context, p *GoogleCallbackParams) (*AuthResponse, error) {
	config := internal.GetGoogleConfig(secrets.GoogleClientID, secrets.GoogleClientSecret)
	token, err := config.Exchange(ctx, p.Code)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Unauthenticated, "failed to exchange token")
	}

	googleUser, err := internal.GetGoogleUser(ctx, token)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to get google user info")
	}

	var userID string
	// Check if user exists by email
	err = authDB.QueryRow(ctx, `SELECT id FROM users WHERE email = $1`, googleUser.Email).Scan(&userID)

	if err != nil {
		// User doesn't exist, create one
		tx, err := authDB.Begin(ctx)
		if err != nil {
			return nil, err
		}
		defer tx.Rollback()

		err = tx.QueryRow(ctx, `
			INSERT INTO users (email, avatar_url)
			VALUES ($1, $2)
			RETURNING id
		`, googleUser.Email, googleUser.Picture).Scan(&userID)
		if err != nil {
			return nil, err
		}

		_, err = tx.Exec(ctx, `
			INSERT INTO auth_methods (user_id, method_type, method_data)
			VALUES ($1, $2, $3)
		`, userID, MethodGoogle, []byte(googleUser.ID))
		if err != nil {
			return nil, err
		}

		if err := tx.Commit(); err != nil {
			return nil, err
		}
	} else {
		// User exists, ensure google auth method is linked
		_, err = authDB.Exec(ctx, `
			INSERT INTO auth_methods (user_id, method_type, method_data)
			VALUES ($1, $2, $3)
			ON CONFLICT DO NOTHING
		`, userID, MethodGoogle, []byte(googleUser.ID))
		if err != nil {
			return nil, err
		}
	}

	return s.createSession(ctx, userID)
}

// AuthHandler validates the session token.
//
//encore:authhandler
func (s *Service) AuthHandler(ctx context.Context, token string) (auth.UID, *AuthData, error) {
	var userID string
	var expiresAt time.Time

	err := authDB.QueryRow(ctx, `
		SELECT user_id, expires_at
		FROM sessions
		WHERE token = $1
	`, token).Scan(&userID, &expiresAt)
	if err != nil {
		return "", nil, &errs.Error{
			Code:    errs.Unauthenticated,
			Message: "invalid or expired session",
		}
	}

	if time.Now().After(expiresAt) {
		return "", nil, &errs.Error{
			Code:    errs.Unauthenticated,
			Message: "session expired",
		}
	}

	user, err := s.GetUser(ctx, userID)
	if err != nil {
		return "", nil, err
	}

	return auth.UID(userID), &AuthData{User: user, Token: token}, nil
}

// Me returns the current authenticated user.
//
//encore:api auth method=GET path=/auth/me
func (s *Service) Me(ctx context.Context) (*User, error) {
	data, ok := auth.Data().(*AuthData)
	if !ok {
		return nil, &errs.Error{
			Code:    errs.Internal,
			Message: "failed to get auth data",
		}
	}
	return data.User, nil
}

// Logout invalidates the current session.
//
//encore:api auth method=POST path=/auth/logout
func (s *Service) Logout(ctx context.Context) error {
	data, ok := auth.Data().(*AuthData)
	if !ok {
		return &errs.Error{
			Code:    errs.Unauthenticated,
			Message: "no session token found",
		}
	}

	_, err := authDB.Exec(ctx, `
		DELETE FROM sessions
		WHERE token = $1
	`, data.Token)
	return err
}
