.PHONY: help build-server test run-server run-ui clean build-image push-image deploy dev-setup dev

.DEFAULT_GOAL := help
GOLANGCI_LINT ?= golangci-lint
GOLANGCI_LINT_VERSION ?= v2.11.4
LOCALBIN ?= $(shell pwd)/bin
GOLANGCI_LINT = $(LOCALBIN)/golangci-lint

# # Get the currently used golang install path (in GOPATH/bin, unless GOBIN is set)
# ifeq (,$(shell go env GOBIN))
# GOBIN=$(shell go env GOPATH)/bin
# else
# GOBIN=$(shell go env GOBIN)
# endif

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

deploy: ## Deploy to cluster with custom image and namespace (requires IMG and NAMESPACE variables)
	@if [ -z "$(IMG)" ]; then \
		echo "Error: IMG variable is required. Usage: make deploy IMG=<image> NAMESPACE=<namespace>"; \
		exit 1; \
	fi
	@if [ -z "$(NAMESPACE)" ]; then \
		echo "Error: NAMESPACE variable is required. Usage: make deploy IMG=<image> NAMESPACE=<namespace>"; \
		exit 1; \
	fi
	@echo "Deploying with image: $(IMG) to namespace: $(NAMESPACE)"
	mkdir -p ./tmp/deploy
	cp -r config/* ./tmp/deploy/
	cd ./tmp/deploy && kustomize edit set namespace $(NAMESPACE)
	cd ./tmp/deploy && kustomize edit set image claw-console=$(IMG)
	kustomize build ./tmp/deploy/ | kubectl apply -f -
	rm -rf ./tmp/deploy
	echo "Deployment complete"

dev-setup: ## Build, push, and deploy with git-based tag (requires NAMESPACE variable)
	@if [ -z "$(NAMESPACE)" ]; then \
		echo "Error: NAMESPACE variable is required. Usage: make dev-setup NAMESPACE=<namespace>"; \
		exit 1; \
	fi
	$(eval TAG := $(shell git rev-parse --short HEAD)-$(shell date +%s))
	@echo "Using tag: $(TAG)"
	@echo "Deploying to namespace: $(NAMESPACE)"
	$(MAKE) build-image IMG=quay.io/xcoulon/claw-console:$(TAG)
	$(MAKE) push-image IMG=quay.io/xcoulon/claw-console:$(TAG)
	$(MAKE) deploy IMG=quay.io/xcoulon/claw-console:$(TAG) NAMESPACE=$(NAMESPACE)

dev: run-server ## Development mode: build and run server

lint: golangci-lint ## Run golangci-lint linter
	$(GOLANGCI_LINT) run

golangci-lint: $(GOLANGCI_LINT) ## Download golangci-lint locally if necessary.
$(GOLANGCI_LINT): $(LOCALBIN)
	$(call go-install-tool,$(GOLANGCI_LINT),github.com/golangci/golangci-lint/v2/cmd/golangci-lint,$(GOLANGCI_LINT_VERSION))

# go-install-tool will 'go install' any package with custom target and name of binary, if it doesn't exist
# $1 - target path with name of binary
# $2 - package url which can be installed
# $3 - specific version of package
define go-install-tool
@[ -f "$(1)-$(3)" ] || { \
set -e; \
package=$(2)@$(3) ;\
echo "Downloading $${package}" ;\
rm -f $(1) || true ;\
GOBIN=$(LOCALBIN) go install $${package} ;\
} ;\
ln -sf $(1)-$(3) $(1)
endef