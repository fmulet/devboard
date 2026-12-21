# Variables
APP_NAME=devboard
MAIN_PATH=./cmd/api
MIGRATE_PATH=./migrations
DB_URL=postgresql://postgres:password@localhost:5432/devboard?sslmode=disable
IDENTITY_MIGRATE_PATH=./services/identity/migrations
IDENTITY_DB_URL=postgresql://identity:identity@localhost:5433/identity?sslmode=disable
REDIS_ADDR=localhost:6379
JWT_SECRET=dev-secret-key-change-in-production-min-32-chars

.PHONY: run build test lint migrate-up migrate-identity-up migrate-down migrate-create generate tidy help docs dev-init

## run: correr la aplicación
run:
	GO_ENV=debug DATABASE_URL=$(DB_URL) JWT_SECRET=$(JWT_SECRET) REDIS_ADDR=$(REDIS_ADDR) go run $(MAIN_PATH)/main.go

## build: compilar el binario
build:
	go build -o bin/$(APP_NAME) $(MAIN_PATH)

## test: correr todos los tests con race detector
test:
	go test -race -cover ./...

## lint: analizar el código con golangci-lint
lint:
	golangci-lint run ./...

## migrate-up: aplicar todas las migraciones pendientes
migrate-up:
	migrate -path $(MIGRATE_PATH) -database "$(DB_URL)" up

## migrate-identity-up: aplicar migraciones de Identity
migrate-identity-up:
	migrate -path $(IDENTITY_MIGRATE_PATH) -database "$(IDENTITY_DB_URL)" up

## migrate-down: revertir la última migración
migrate-down:
	migrate -path $(MIGRATE_PATH) -database "$(DB_URL)" down 1

## migrate-create: crea una nueva migración (OJO para usarlo su uso es: make migrate-create name=create_users)
migrate-create:
	migrate create -ext sql -dir migrations -seq $(name)

## generate: correr go generate en todo el proyecto
generate:
	sqlc generate
	go generate ./...

## tidy: limpiar y verificar dependencias
tidy:
	go mod tidy
	go mod verify

## help: mostrar este menú
help:
	@grep -E '^##' Makefile | sed 's/## //'

## docker-up: levantar los servicios de desarrollo
docker-up:
	docker compose up -d

## dev-init: levantar dependencias y aplicar migraciones
dev-init:
	docker compose up -d --wait
	migrate -path $(MIGRATE_PATH) -database "$(DB_URL)" up
	migrate -path $(IDENTITY_MIGRATE_PATH) -database "$(IDENTITY_DB_URL)" up

## docker-down: detener los servicios de desarrollo
docker-down:
	docker compose down

## docker-logs: ver logs de todos los servicios
docker-logs:
	docker compose logs -f

## docs: generar la documentación de la API
docs:
	swag init -g cmd/api/main.go -o docs
