.PHONY: build run test lint docker-up docker-down migrate clean

APP_NAME := taskmanager
GO := go

build:
	$(GO) build -trimpath -ldflags="-s -w" -o bin/$(APP_NAME) ./cmd/server

run:
	$(GO) run ./cmd/server

test:
	$(GO) test -race -coverprofile=coverage.out ./...
	$(GO) tool cover -func=coverage.out

test-integration:
	$(GO) test -race -tags=integration -coverprofile=coverage.out -count=1 ./...

lint:
	golangci-lint run ./...

docker-up:
	docker compose up --build -d

docker-down:
	docker compose down

docker-logs:
	docker compose logs -f app

clean:
	rm -rf bin/ coverage.out
