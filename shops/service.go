package shops

import (
	"encore.dev/storage/sqldb"
)

//encore:service
type Service struct {
	db *sqldb.Database
}

var shopsDB = sqldb.NewDatabase("shops", sqldb.DatabaseConfig{
	Migrations: "./migrations",
})

func initService() (*Service, error) {
	return &Service{
		db: shopsDB,
	}, nil
}
