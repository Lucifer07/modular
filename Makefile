APP_NAME := modular
BIN_DIR := ./bin

.PHONY: build run test vet lint clean

build:
	@echo "Building $(APP_NAME)..."
	@mkdir -p $(BIN_DIR)
	@go build -o $(BIN_DIR)/$(APP_NAME) ./cmd/server

run:
	@go run ./cmd/server --env environments/.env.example --config environments/config.yml

test:
	@go test -race -v ./...

vet:
	@go vet ./...

lint:
	@golangci-lint run ./...

clean:
	@rm -rf $(BIN_DIR)
