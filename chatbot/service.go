package chatbot

import (
	"encore.dev/storage/cache"
	"encore.dev/storage/sqldb"
)

//encore:service
type Service struct {
	db *sqldb.Database
}

var db = sqldb.NewDatabase("chatbot", sqldb.DatabaseConfig{
	Migrations: "./migrations",
})

// ChatContextCluster is a cache cluster for storing active chat context (used in send_message).
var ChatContextCluster = cache.NewCluster("chatbot-context", cache.ClusterConfig{
	EvictionPolicy: cache.AllKeysLRU,
})

var svc *Service

func initService() (*Service, error) {
	s := &Service{db: db}
	svc = s
	return s, nil
}
