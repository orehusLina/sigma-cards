.PHONY: all build run tidy proto docker-up docker-down migrate-up migrate-down test lint

# ─── Build ────────────────────────────────────────────────────────────────────

all: tidy build

tidy:
	go mod tidy

build:
	CGO_ENABLED=0 go build -ldflags="-w -s" -o bin/api ./cmd/api

run:
	go run ./cmd/api

# ─── Proto (requires protoc + plugins) ───────────────────────────────────────
# Install: go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
#          go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
proto:
	protoc \
		--go_out=proto/gen --go_opt=paths=source_relative \
		--go-grpc_out=proto/gen --go-grpc_opt=paths=source_relative \
		-I proto \
		proto/card_generation.proto

# ─── Docker ───────────────────────────────────────────────────────────────────

docker-up:
	docker compose up -d --build

docker-down:
	docker compose down -v

# ─── Migrations ───────────────────────────────────────────────────────────────

migrate-up:
	migrate -path migrations -database "$$DATABASE_DSN" up

migrate-down:
	migrate -path migrations -database "$$DATABASE_DSN" down 1

# ─── Tests ────────────────────────────────────────────────────────────────────

test:
	go test ./...

lint:
	golangci-lint run ./...
