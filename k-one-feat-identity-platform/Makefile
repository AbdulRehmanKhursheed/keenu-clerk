.PHONY: help db-up db-down migrate migrate-down api api-build api-gen seed merchant-ui consumer-ui keys lint test

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

# ─── Database ────────────────────────────────────────────────────────

db-up: ## Start PostgreSQL
	docker compose up -d postgres

db-down: ## Stop PostgreSQL
	docker compose down

migrate: ## Run database migrations up
	cd backend && go run github.com/golang-migrate/migrate/v4/cmd/migrate@latest \
		-path migrations -database "$(DATABASE_URL)" up

migrate-down: ## Rollback last migration
	cd backend && go run github.com/golang-migrate/migrate/v4/cmd/migrate@latest \
		-path migrations -database "$(DATABASE_URL)" down 1

# ─── Backend ─────────────────────────────────────────────────────────

api: ## Run API server
	cd backend && go run cmd/api/main.go -f cmd/api/etc/api.yaml

api-build: ## Build API binary
	cd backend && go build -o bin/api cmd/api/main.go

api-gen: ## Regenerate go-zero code from .api file
	cd backend && goctl api go -api api/api.api -dir . --style goZero

# ─── Seed ────────────────────────────────────────────────────────────

seed: ## Seed demo data (Kababjees + users)
	cd infra/seed && go run .

# ─── Frontend ────────────────────────────────────────────────────────

merchant-ui: ## Run merchant admin portal (dev)
	cd frontend/merchant && npm run dev

consumer-ui: ## Run consumer storefront (dev)
	cd frontend/consumer && npm run dev

# ─── Keys ────────────────────────────────────────────────────────────

keys: ## Generate RS256 key pair for JWT signing
	mkdir -p keys
	openssl genrsa -out keys/private.pem 2048
	openssl rsa -in keys/private.pem -pubout -out keys/public.pem
	@echo "Keys generated in ./keys/"

# ─── Quality ─────────────────────────────────────────────────────────

lint: ## Run Go linter
	cd backend && golangci-lint run ./...

test: ## Run Go tests
	cd backend && go test ./...
