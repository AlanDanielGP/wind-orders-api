GO ?= go
GO_IMAGE ?= golang:1.25-alpine
GOLANGCI_IMAGE ?= golangci/golangci-lint:v2.8.0

.PHONY: generate fmt tidy test test-race test-integration vet lint \
	test-docker lint-docker run migrate migrate-down migrate-status seed \
	docker-up docker-down docker-logs

generate:
	$(GO) run github.com/99designs/gqlgen generate

fmt:
	$(GO) fmt ./...

tidy:
	$(GO) mod tidy

test:
	$(GO) test ./...

test-race:
	$(GO) test -race ./...

test-integration:
	$(GO) test -tags=integration -count=1 -v ./internal/adapters/repository/postgres

vet:
	$(GO) vet ./...

lint:
	golangci-lint run

test-docker:
	docker run --rm -v "$(CURDIR):/app" -w /app $(GO_IMAGE) go test ./...

lint-docker:
	docker run --rm -v "$(CURDIR):/app" -w /app $(GOLANGCI_IMAGE) golangci-lint run

run:
	$(GO) run ./cmd/api

migrate:
	$(GO) run ./cmd/migrate up

migrate-down:
	$(GO) run ./cmd/migrate down

migrate-status:
	$(GO) run ./cmd/migrate status

seed:
	$(GO) run ./cmd/seed

docker-up:
	docker compose up --build -d

docker-down:
	docker compose down

docker-logs:
	docker compose logs -f app
