package core

import (
	"encore.dev/storage/sqldb"
)

// DB — база для RAG (theme/product/rule/knowledge chunks) и ai_logs (опционально).
// Наблюдаемость вызовов LLM: Genkit даёт трассы и метрики через OpenTelemetry;
// в dev — Genkit UI, в prod можно включить Firebase Genkit Monitoring.
var DB = sqldb.NewDatabase("ai_logs", sqldb.DatabaseConfig{
	Migrations: "./migrations",
})
