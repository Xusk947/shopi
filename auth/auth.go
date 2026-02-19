package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"time"

	"encore.app/auth/internal"
	"encore.dev/beta/auth"
	"encore.dev/beta/errs"
	"github.com/google/uuid"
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

	userID := uuid.New().String()
	accountID := uuid.New().String()

	// Create user and account in a transaction
	tx, err := authDB.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	_, err = tx.Exec(ctx, `
		INSERT INTO "user" (id, name, email)
		VALUES ($1, $2, $3)
	`, userID, p.Email, p.Email) // Using email as name for now
	if err != nil {
		return nil, errs.WrapCode(err, errs.AlreadyExists, "user already exists")
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO account (id, "userId", "accountId", "providerId", password)
		VALUES ($1, $2, $3, $4, $5)
	`, accountID, userID, userID, "credential", string(hashedPassword))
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
	var hashedPassword string

	err := authDB.QueryRow(ctx, `
		SELECT u.id, a.password
		FROM "user" u
		JOIN account a ON u.id = a."userId"
		WHERE u.email = $1 AND a."providerId" = $2
	`, p.Email, "credential").Scan(&userID, &hashedPassword)
	if err != nil {
		return nil, &errs.Error{
			Code:    errs.Unauthenticated,
			Message: "invalid email or password",
		}
	}

	if err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(p.Password)); err != nil {
		return nil, &errs.Error{
			Code:    errs.Unauthenticated,
			Message: "invalid email or password",
		}
	}

	return s.createSession(ctx, userID)
}

func (s *Service) createSession(ctx context.Context, userID string) (*AuthResponse, error) {
	sessionID := uuid.New().String()
	token, err := generateRandomToken(32)
	if err != nil {
		return nil, err
	}

	expiresAt := time.Now().Add(24 * time.Hour)

	_, err = authDB.Exec(ctx, `
		INSERT INTO session (id, "userId", token, "expiresAt")
		VALUES ($1, $2, $3, $4)
	`, sessionID, userID, token, expiresAt)
	if err != nil {
		return nil, err
	}

	user, err := s.GetUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{
		Token:        token,
		RefreshToken: "", // Better Auth handles refresh tokens differently or via session rotation
		User:         user,
	}, nil
}

func (s *Service) GetUser(ctx context.Context, userID string) (*User, error) {
	var u User
	err := authDB.QueryRow(ctx, `
		SELECT id, name, email, "emailVerified", image, "createdAt", "updatedAt"
		FROM "user"
		WHERE id = $1
	`, userID).Scan(&u.ID, &u.Name, &u.Email, &u.EmailVerified, &u.Image, &u.CreatedAt, &u.UpdatedAt)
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
	err = authDB.QueryRow(ctx, `SELECT id FROM "user" WHERE email = $1`, googleUser.Email).Scan(&userID)

	if err != nil {
		// User doesn't exist, create one
		userID = uuid.New().String()
		accountID := uuid.New().String()

		tx, err := authDB.Begin(ctx)
		if err != nil {
			return nil, err
		}
		defer tx.Rollback()

		_, err = tx.Exec(ctx, `
			INSERT INTO "user" (id, name, email, image, "emailVerified")
			VALUES ($1, $2, $3, $4, true)
		`, userID, googleUser.Name, googleUser.Email, googleUser.Picture)
		if err != nil {
			return nil, err
		}

		_, err = tx.Exec(ctx, `
			INSERT INTO account (id, "userId", "accountId", "providerId")
			VALUES ($1, $2, $3, $4)
		`, accountID, userID, googleUser.ID, "google")
		if err != nil {
			return nil, err
		}

		if err := tx.Commit(); err != nil {
			return nil, err
		}
	} else {
		// User exists, ensure google account is linked
		accountID := uuid.New().String()
		_, err = authDB.Exec(ctx, `
			INSERT INTO account (id, "userId", "accountId", "providerId")
			VALUES ($1, $2, $3, $4)
			ON CONFLICT DO NOTHING
		`, accountID, userID, googleUser.ID, "google")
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
		SELECT "userId", "expiresAt"
		FROM session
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

// ValidateTokenParams is the input for ValidateToken.
type ValidateTokenParams struct {
	Token string `json:"token"`
}

// ValidateTokenResponse is the response from ValidateToken.
type ValidateTokenResponse struct {
	UserID string `json:"user_id"`
}

// GetUserByIDParams is the input for GetUserByID.
type GetUserByIDParams struct {
	UserID string `json:"user_id"`
}

// GetUserByID returns the user by ID. Used by other services (e.g. ai) to build auth context for raw endpoints (e.g. WebSocket) after validating the token.
//
//encore:api private
func (s *Service) GetUserByID(ctx context.Context, params *GetUserByIDParams) (*User, error) {
	if params == nil || params.UserID == "" {
		return nil, &errs.Error{Code: errs.InvalidArgument, Message: "user_id required"}
	}
	return s.GetUser(ctx, params.UserID)
}

// ValidateToken returns the user ID for a valid session token, or an error if invalid/expired.
// Used by other services (e.g. ai) to resolve auth from raw requests (e.g. WebSocket) that send the token in cookie/header.
//
//encore:api private
func (s *Service) ValidateToken(ctx context.Context, params *ValidateTokenParams) (*ValidateTokenResponse, error) {
	if params == nil || params.Token == "" {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "token required"}
	}
	var userID string
	var expiresAt time.Time
	err := authDB.QueryRow(ctx, `
		SELECT "userId", "expiresAt"
		FROM session
		WHERE token = $1
	`, params.Token).Scan(&userID, &expiresAt)
	if err != nil {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "invalid or expired session"}
	}
	if time.Now().After(expiresAt) {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "session expired"}
	}
	return &ValidateTokenResponse{UserID: userID}, nil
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
		DELETE FROM session
		WHERE token = $1
	`, data.Token)
	return err
}
