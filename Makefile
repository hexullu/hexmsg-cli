.PHONY: build build-all clean test install help

# Binary name
BINARY_NAME=hexmsg

# Version
VERSION?=0.1.0

# Build directory
BUILD_DIR=build

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

# LDFLAGS
LDFLAGS=-ldflags "-X github.com/hexullu/hexmsg/cmd.version=$(VERSION)"

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build for current platform
	$(GOBUILD) $(LDFLAGS) -o $(BINARY_NAME) -v .

build-all: ## Build for all platforms (Linux, macOS, Windows)
	@mkdir -p $(BUILD_DIR)/linux-amd64
	@mkdir -p $(BUILD_DIR)/darwin-amd64
	@mkdir -p $(BUILD_DIR)/darwin-arm64
	@mkdir -p $(BUILD_DIR)/windows-amd64
	@echo "Building for Linux (amd64)..."
	@GOOS=linux GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/linux-amd64/$(BINARY_NAME) -v .
	@echo "Building for macOS (amd64)..."
	@GOOS=darwin GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/darwin-amd64/$(BINARY_NAME) -v .
	@echo "Building for macOS (arm64)..."
	@GOOS=darwin GOARCH=arm64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/darwin-arm64/$(BINARY_NAME) -v .
	@echo "Building for Windows (amd64)..."
	@GOOS=windows GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/windows-amd64/$(BINARY_NAME) -v .
	@echo "Build complete! Binaries are in $(BUILD_DIR)/"
	@echo "  - Linux:   $(BUILD_DIR)/linux-amd64/$(BINARY_NAME)"
	@echo "  - macOS:   $(BUILD_DIR)/darwin-amd64/$(BINARY_NAME) (Intel)"
	@echo "  - macOS:   $(BUILD_DIR)/darwin-arm64/$(BINARY_NAME) (Apple Silicon)"
	@echo "  - Windows: $(BUILD_DIR)/windows-amd64/$(BINARY_NAME)"

clean: ## Clean build artifacts
	$(GOCLEAN)
	rm -rf $(BUILD_DIR)
	rm -f $(BINARY_NAME)
	rm -f $(BINARY_NAME).exe

test: ## Run tests
	$(GOTEST) -v ./...

deps: ## Download dependencies
	$(GOMOD) download
	$(GOMOD) tidy

install: build ## Build and install to GOPATH/bin
	$(GOBUILD) $(LDFLAGS) -o $$(go env GOPATH)/bin/$(BINARY_NAME) -v ./...

run: ## Run the application
	$(GOBUILD) $(LDFLAGS) -o $(BINARY_NAME) -v ./...
	./$(BINARY_NAME)

