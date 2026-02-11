.PHONY: help run build clean dev install-air

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

run: ## Run the gateway
	go run main.go

build: ## Build the gateway binary
	go build -o gateway main.go

clean: ## Clean build artifacts and tmp files
	rm -rf tmp/ gateway api-gateway *.log

dev: ## Run with Air (hot reloading)
	air

install-air: ## Install Air for hot reloading
	go install github.com/air-verse/air@latest
	@echo "Add $(shell go env GOPATH)/bin to your PATH if not already done"
