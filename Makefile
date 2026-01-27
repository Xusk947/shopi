.PHONY: help db-reset db-reset-all db-reset-auth db-reset-shops db-reset-media db-reset-products db-shell run dev frontend-dev frontend-build gen-client

# Default target
help:
	@echo "Available commands:"
	@echo "  make run              - Start Encore backend"
	@echo "  make dev              - Start both backend and frontend"
	@echo "  make frontend-dev     - Start Next.js frontend"
	@echo "  make frontend-build   - Build Next.js frontend"
	@echo ""
	@echo "Database commands:"
	@echo "  make db-reset-all     - Reset all databases"
	@echo "  make db-reset-auth    - Reset auth database"
	@echo "  make db-reset-shops   - Reset shops database"
	@echo "  make db-reset-media   - Reset media database"
	@echo "  make db-reset-products - Reset products database"
	@echo "  make db-shell DB=<name> - Open psql shell for database"
	@echo ""
	@echo "Client generation:"
	@echo "  make gen-client       - Generate TypeScript client for frontend"

# Database reset commands
db-reset-all: db-reset-auth db-reset-shops db-reset-media db-reset-products
	@echo "✓ All databases reset successfully"

db-reset-auth:
	@echo "Resetting auth database..."
	@encore db reset auth
	@echo "✓ Auth database reset"

db-reset-shops:
	@echo "Resetting shops database..."
	@encore db reset shops
	@echo "✓ Shops database reset"

db-reset-media:
	@echo "Resetting media database..."
	@encore db reset media
	@echo "✓ Media database reset"

db-reset-products:
	@echo "Resetting products database..."
	@encore db reset products
	@echo "✓ Products database reset"

# Database shell
db-shell:
ifndef DB
	@echo "Error: DB parameter required. Usage: make db-shell DB=auth"
	@exit 1
endif
	@encore db shell $(DB) --env local

# Development commands
run:
	@encore run

dev:
	@echo "Starting Encore backend and Next.js frontend..."
	@echo "Backend: http://localhost:4000"
	@echo "Frontend: http://localhost:3000"
	@echo "Encore Dashboard: http://localhost:9400"
	@make -j2 run frontend-dev

f-dev:
	@cd frontend && pnpm dev

frontend-build:
	@cd frontend && pnpm build

# Client generation
gen-client:
	@echo "Generating TypeScript client..."
	@cd frontend && pnpm run gen
	@echo "✓ Client generated at frontend/lib/client.ts"
