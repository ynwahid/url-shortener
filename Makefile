APP_NAME ?= url-shortener
BIN_DIR ?= bin
CMD_DIR ?= ./cmd

.PHONY: help tidy fmt vet test build run clean check mocks

help:
	@echo "Available targets:"
	@echo "  make tidy   - Tidy go.mod/go.sum"
	@echo "  make fmt    - Format all Go files"
	@echo "  make vet    - Run go vet"
	@echo "  make test   - Run unit tests"
	@echo "  make mocks  - Generate mocks from go:generate directives"
	@echo "  make build  - Build binary into $(BIN_DIR)/$(APP_NAME)"
	@echo "  make run    - Run the app from $(CMD_DIR)"
	@echo "  make clean  - Remove build artifacts"
	@echo "  make check  - Run fmt, vet, and test"

tidy:
	go mod tidy

fmt:
	go fmt ./...

vet:
	go vet ./...

test:
	go test ./...

mocks:
	go generate ./...

build:
	mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/$(APP_NAME) $(CMD_DIR)

run:
	go run $(CMD_DIR)

clean:
	rm -rf $(BIN_DIR)

check: fmt vet test
