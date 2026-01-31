APP=coin-service
CMD=./cmd/api
MIGRATIONS=./migrations

HTTP_ADDR ?= :8090
POSTGRES_DSN ?= postgres://postgres:postgres@localhost:54302/coin_service?sslmode=disable

.PHONY: run build test lint tidy fmt db-up db-down migrate-create migrate-up migrate-down migrate-force

run:
	HTTP_ADDR=$(HTTP_ADDR) POSTGRES_DSN=$(POSTGRES_DSN) go run $(CMD)

build:
	go build -o bin/$(APP) $(CMD)

test:
	go test ./...

lint:
	golangci-lint run

tidy:
	go mod tidy

fmt:
	gofmt -w .

db-up:
	docker compose -f deploy/docker-compose.yml up -d

db-down:
	docker compose -f deploy/docker-compose.yml down

migrate-up:
	migrate -path $(MIGRATIONS) -database "$(POSTGRES_DSN)" up

migrate-down:
	migrate -path $(MIGRATIONS) -database "$(POSTGRES_DSN)" down 1
