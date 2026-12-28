.PHONY: build vet test web up down

COMPOSE := docker compose --env-file .env -f deploy/docker-compose.yml

build:
	go build -o bin/ ./cmd/...

vet:
	go vet ./...

# Đặt TEST_DATABASE_URL để chạy cả test với PostgreSQL.
test:
	go test ./...

web:
	cd web/admin && npm ci && npm run build

up:
	$(COMPOSE) up -d --build

down:
	$(COMPOSE) down
