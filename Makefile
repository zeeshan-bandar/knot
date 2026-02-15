# Makefile for knot

# Variables
BINARY_NAME=knot
CMD_DIR=./cmd/knot

# Go commands
GO=go
GOBUILD=$(GO) build
GOCLEAN=$(GO) clean
GOTEST=$(GO) test
GOGET=$(GO) get
GOFMT=$(GO) fmt
GOVET=$(GO) vet

# Build flags
LDFLAGS=-ldflags "-s -w"

.PHONY: all build clean test fmt vet run help

all: fmt vet test build

build: ## Build the binary
	$(GOBUILD) $(LDFLAGS) -o $(BINARY_NAME) $(CMD_DIR)

clean: ## Remove the binary
	$(GOCLEAN)
	rm -f $(BINARY_NAME)

test: ## Run tests
	$(GOTEST) -v ./...

fmt: ## Format the code
	$(GOFMT) ./...

vet: ## Vet the code
	$(GOVET) ./...

run: build ## Build and run the binary
	./$(BINARY_NAME)

deps: ## Download dependencies
	$(GO) mod download
	$(GO) mod tidy

help: ## Show this help message
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'
