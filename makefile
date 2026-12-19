# Project variables
BINARY_NAME=location-tracker
MAIN_PATH=./cmd/api/main.go
BUILD_DIR=./bin
VERSION?=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS=-ldflags="-s -w -X main.version=$(VERSION)"

# Declare phony targets (targets that don't produce files of the same name)
.PHONY: all build run test test-cover lint fmt tidy clean help

# Default target
all: tidy fmt lint test build

## help: Show this help message
help:
	@echo "Usage: make [target]"
	@sed -n 's/^##//p' $(MAKEFILE_LIST) | column -t -s ':' | sed -e 's/^/ /'

## build: Compile the binary for the current OS/arch
build:
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 $(MAIN_PATH)
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 $(MAIN_PATH)

## run: Run the application locally
run:
	go run $(MAIN_PATH)

## test: Run all unit tests with race detection
test:
	go test -v -race ./...

## test-cover: Run tests and generate an HTML coverage report
test-cover:
	go test -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

## fmt: Format Go source files
fmt:
	gofmt -s -w .

## lint: Run static analysis (go vet and golangci-lint if installed)
lint:
	go vet ./...
	@which golangci-lint > /dev/null && golangci-lint run || echo "golangci-lint not installed, skipping"

## tidy: Clean up go.mod and go.sum
tidy:
	go mod tidy

## clean: Remove build artifacts and coverage files
clean:
	rm -rf $(BUILD_DIR) coverage.out coverage.html
