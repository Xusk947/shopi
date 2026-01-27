package themes

import (
	"encore.dev/storage/sqldb"
)

//encore:service
type Service struct {
	db *sqldb.Database
}

var themesDB = sqldb.NewDatabase("themes", sqldb.DatabaseConfig{
	Migrations: "./migrations",
})

func initService() (*Service, error) {
	return &Service{
		db: themesDB,
	}, nil
}
