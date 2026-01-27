package auth

import (
	"time"

	"encore.dev/storage/sqldb"
)

// Service definition
//
//encore:service
type Service struct {
	db *sqldb.Database
}

var authDB = sqldb.NewDatabase("auth", sqldb.DatabaseConfig{
	Migrations: "./migrations",
})

func initService() (*Service, error) {
	return &Service{db: authDB}, nil
}

type User struct {
	ID               string    `json:"id"`
	Email            *string   `json:"email"`
	PhoneNumber      *string   `json:"phone_number"`
	TelegramUsername *string   `json:"telegram_username"`
	TelegramID       *int64    `json:"telegram_id"`
	AvatarURL        *string   `json:"avatar_url"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type AuthMethodType string

const (
	MethodPassword AuthMethodType = "password"
	MethodGoogle   AuthMethodType = "google"
	MethodOTP      AuthMethodType = "otp"
	MethodTelegram AuthMethodType = "telegram"
)

type Session struct {
	ID           string    `json:"id"`
	UserID       string    `json:"user_id"`
	Token        string    `json:"token"`
	RefreshToken *string   `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
	CreatedAt    time.Time `json:"created_at"`
}
