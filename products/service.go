package products

import (
	"encore.dev/storage/sqldb"
)

//encore:service
type Service struct {
	db *sqldb.Database
}

var productsDB = sqldb.NewDatabase("products", sqldb.DatabaseConfig{
	Migrations: "./migrations",
})

func initService() (*Service, error) {
	return &Service{
		db: productsDB,
	}, nil
}
