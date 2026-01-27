package shops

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

var shopsDB = sqldb.NewDatabase("shops", sqldb.DatabaseConfig{
	Migrations: "./migrations",
})

func initService() (*Service, error) {
	return &Service{db: shopsDB}, nil
}

type Shop struct {
	ID          string    `json:"id"`
	UserID      string    `json:"user_id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description *string   `json:"description"`
	LogoURL     *string   `json:"logo_url"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
