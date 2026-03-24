.DEFAULT_GOAL := help

BINARY    := temp-sensor
MODULE    := github.com/h15/temp-sensor
VERSION   := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS   := -s -w -X main.version=$(VERSION)
BUILD_DIR := build

.PHONY: help build build-linux build-darwin-arm64 build-darwin-amd64 install clean fmt lint test tidy

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

build: ## Build binary for current platform
	go build -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/$(BINARY) .

build-linux: ## Build for Linux amd64
	GOOS=linux GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/$(BINARY)-linux-amd64 .

build-darwin-arm64: ## Build for macOS arm64 (Apple Silicon)
	GOOS=darwin GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/$(BINARY)-darwin-arm64 .

build-darwin-amd64: ## Build for macOS amd64 (Intel)
	GOOS=darwin GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/$(BINARY)-darwin-amd64 .

build-all: build-linux build-darwin-arm64 build-darwin-amd64 ## Build for all platforms

install: ## Install to $GOPATH/bin
	go install -ldflags "$(LDFLAGS)" .

clean: ## Remove build artifacts
	rm -rf $(BUILD_DIR)

fmt: ## Format code
	go fmt ./...

lint: ## Run go vet
	go vet ./...

test: ## Run tests
	go test -v ./...

tidy: ## Tidy go modules
	go mod tidy
