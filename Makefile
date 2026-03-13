.PHONY: dev build migrate test

# Copy .env if it doesn't exist, then start all services
dev:
	@[ -f .env ] || cp .env.example .env
	docker compose up --build

# Build Docker images without starting
build:
	docker compose build

# Run database migrations manually (backend must be running)
migrate:
	docker compose exec backend ./snip migrate

# Run Go unit tests
test:
	cd backend && go test ./... -v
