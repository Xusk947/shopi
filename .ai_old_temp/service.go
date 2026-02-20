package ai

import (
	"context"
	"log"
	"time"

	"encore.dev/storage/sqldb"
)

// MaxContextChars is the max size of conversation context (system + history + current message) in runes.
const MaxContextChars = 50_000

// MaxRAGContextChars is the max size of the retrieved chat context block in runes (avoid lost-in-the-middle).
const MaxRAGContextChars = 1_500

var secrets struct {
	OpenAIAPIKey string
	GoogleAPIKey string // for Gemini
	KimiAPIKey   string // for Kimi (OpenAI-compatible)
	KimiBaseURL  string // e.g. https://api.moonshot.cn/v1
}

var aiDB = sqldb.NewDatabase("ai", sqldb.DatabaseConfig{
	Migrations: "./migrations",
})

//encore:service
type Service struct {
	db *sqldb.Database
}

// defaultService is set in initService so raw handlers (e.g. ChatWS) can use it for RAG and saving.
var defaultService *Service

func initService() (*Service, error) {
	s := &Service{db: aiDB}
	defaultService = s
	go runStartupChecks()
	return s, nil
}

// runStartupChecks runs once after a short delay to verify embedder, populate rule_chunks, and log readiness.
func runStartupChecks() {
	time.Sleep(3 * time.Second)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	if _, err := CallEmbedder(ctx, []string{"startup check"}, nil); err != nil {
		log.Printf("[ai] startup: embedder unreachable (will retry on first use): %v", err)
		return
	}
	log.Printf("[ai] startup: embedder OK, indexer subscriptions ready")
	if defaultService != nil {
		defaultService.ensureRuleChunksPopulated(ctx)
	}
}
