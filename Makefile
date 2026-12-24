# Variables
APP_NAME=devboard
MAIN_PATH=./cmd/api
MIGRATE_PATH=./migrations
DB_URL=postgresql://postgres:password@localhost:5432/devboard?sslmode=disable
IDENTITY_MAIN_PATH=./services/identity/cmd/api
IDENTITY_MIGRATE_PATH=./services/identity/migrations
IDENTITY_DB_URL=postgresql://identity:identity@localhost:5433/identity?sslmode=disable
REDIS_ADDR=localhost:6379
JWT_SECRET=dev-secret-key-change-in-production-min-32-chars
WORKSPACE_MAIN_PATH=./services/workspace/cmd/api
WORKSPACE_DB_URL=postgresql://workspace:workspace@localhost:5434/workspace?sslmode=disable
WORKSPACE_MIGRATE_PATH=./services/workspace/migrations
TASK_MAIN_PATH=./services/task/cmd/api
TASK_DB_URL=postgresql://task:task@localhost:5435/task?sslmode=disable
TASK_MIGRATE_PATH=./services/task/migrations

.PHONY: run run-identity run-workspace run-task check-monolith-imports build test lint migrate-up migrate-identity-up migrate-workspace-up migrate-task-up migrate-down migrate-task-down migrate-create migrate-create-workspace migrate-create-task generate tidy help docs dev-init

## run: correr la aplicación
run:
	GO_ENV=debug DATABASE_URL=$(DB_URL) JWT_SECRET=$(JWT_SECRET) REDIS_ADDR=$(REDIS_ADDR) go run $(MAIN_PATH)/main.go

## run-workspace: correr el Workspace Service
run-identity:
	IDENTITY_HTTP_ADDR=:8081 IDENTITY_DATABASE_URL=$(IDENTITY_DB_URL) JWT_SECRET=$(JWT_SECRET) go run $(IDENTITY_MAIN_PATH)/main.go

## run-workspace: correr el Workspace Service
run-workspace:
	WORKSPACE_HTTP_ADDR=:8082 WORKSPACE_DATABASE_URL=$(WORKSPACE_DB_URL) JWT_SECRET=$(JWT_SECRET) go run $(WORKSPACE_MAIN_PATH)/main.go

## run-task: correr el Task Service
run-task:
	TASK_HTTP_ADDR=:8083 TASK_DATABASE_URL=$(TASK_DB_URL) JWT_SECRET=$(JWT_SECRET) go run $(TASK_MAIN_PATH)/main.go

## check-monolith-imports: detectar servicios que importan paquetes del monolito
check-monolith-imports:
	@matches="$$(rg -n 'github\.com/fmulet/devboard/internal/' services --glob '*.go' || true)"; \
	if [ -n "$$matches" ]; then \
		echo "Se encontraron imports del monolito en services/:"; \
		echo "$$matches"; \
		exit 1; \
	else \
		echo "OK: no hay imports del monolito en services/"; \
	fi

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

## migrate-workspace-up: aplicar migraciones de Workspace
migrate-workspace-up:
	migrate -path $(WORKSPACE_MIGRATE_PATH) -database "$(WORKSPACE_DB_URL)" up

## migrate-task-up: aplicar migraciones de Task
migrate-task-up:
	migrate -path $(TASK_MIGRATE_PATH) -database "$(TASK_DB_URL)" up


## migrate-down: revertir la última migración
migrate-down:
	migrate -path $(MIGRATE_PATH) -database "$(DB_URL)" down 1

## migrate-task-down: revertir la última migración de Task
migrate-task-down:
	migrate -path $(TASK_MIGRATE_PATH) -database "$(TASK_DB_URL)" down 1

## migrate-create: crea una nueva migración (OJO para usarlo su uso es: make migrate-create name=create_users)
migrate-create:
	migrate create -ext sql -dir migrations -seq $(name)

## migrate-create-workspace: crea una nueva migración workspace (OJO para usarlo su uso es: make migrate-create name=create_users)
migrate-create-workspace:
	migrate create -ext sql -dir $(WORKSPACE_MIGRATE_PATH) -seq $(name)	

## migrate-create-task: crea una migración para Task usando las migraciones raíz
migrate-create-task:
	migrate create -ext sql -dir $(TASK_MIGRATE_PATH) -seq $(name)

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
	migrate -path $(WORKSPACE_MIGRATE_PATH) -database "$(WORKSPACE_DB_URL)" up
	migrate -path $(TASK_MIGRATE_PATH) -database "$(TASK_DB_URL)" up

## docker-down: detener los servicios de desarrollo
docker-down:
	docker compose down

## docker-logs: ver logs de todos los servicios
docker-logs:
	docker compose logs -f

## docs: generar la documentación de la API
docs:
	swag init -g cmd/api/main.go -o docs
