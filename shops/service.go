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

var svc *Service

func initService() (*Service, error) {
	s := &Service{
		db: shopsDB,
	}
	svc = s
	return s, nil
}
