.PHONY: help build-server test run-server run-ui clean build-image push-image deploy dev

.DEFAULT_GOAL := help

# Image tag (can be overridden with IMG variable)
IMG ?= quay.io/xcoulon/claw-console:latest

PLATFORM ?= linux/amd64

help: ## Show this help message
	@echo "Available targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'

build-server: ## Build the server binary to bin/claw-console
	@echo "Building claw-console..."
	@mkdir -p bin
	go build -o bin/claw-console cmd/main.go
	@echo "Build complete: bin/claw-console"

test: ## Run Go tests with coverage
	@echo "Running tests..."
	go test -v -race -coverprofile=coverage.out ./...
	@echo "Test complete. Coverage report: coverage.out"

run-server: build-server ## Build and run the server on port 8080
	@echo "Starting server..."
	./bin/claw-console serve

run-ui: ## Run the frontend development server
	@echo "Starting frontend dev server..."
	cd ui && npm run dev

clean: ## Remove build artifacts (bin/ directory)
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	@echo "Clean complete"

build-image: ## Build container image using Podman (use IMG variable to customize tag)
	@echo "Building container image: $(IMG)"
	podman build --platform=$(PLATFORM) -t $(IMG) -f Containerfile .
	@echo "Image built: $(IMG)"

push-image: ## Push container image to registry (use IMG variable to customize tag)
	@echo "Pushing image: $(IMG)"
	podman push $(IMG)
	@echo "Image pushed: $(IMG)"

deploy: ## Deploy to cluster with custom image (requires IMG variable)
	@if [ -z "$(IMG)" ]; then \
		echo "Error: IMG variable is required. Usage: make deploy IMG=<image>"; \
		exit 1; \
	fi
	@echo "Deploying with image: $(IMG)"
	mkdir -p ./tmp/deploy
	cp -r config/* ./tmp/deploy/
	cd ./tmp/deploy && kustomize edit set image claw-console=$(IMG)
	kustomize build ./tmp/deploy/ | kubectl apply -f -
	rm -rf ./tmp/deploy
	echo "Deployment complete"

dev: run-server ## Development mode: build and run server
