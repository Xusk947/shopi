package core

import (
	"encore.dev/storage/sqldb"
)

// DB stores RAG chunks (theme/product/rule/knowledge) and optional ai_logs.
// Observability: Genkit provides traces and metrics via OpenTelemetry.
var DB = sqldb.NewDatabase("ai_logs", sqldb.DatabaseConfig{
	Migrations: "./migrations",
})
