default: build

# Variables
BINARY_NAME=terraform-provider-vergecloud
VERSION?=0.1.0
GOOS?=$(shell go env GOOS)
GOARCH?=$(shell go env GOARCH)
TERRAFORM_PLUGINS_DIR=~/.terraform.d/plugins
REGISTRY_HOSTNAME=registry.terraform.io
NAMESPACE=vergecloud
PROVIDER_TYPE=vergecloud

# Build the provider
.PHONY: build
build:
	go build -ldflags="-s -w -X main.version=$(VERSION)" -o $(BINARY_NAME)

# Install the provider locally
.PHONY: install
install: build
	mkdir -p $(TERRAFORM_PLUGINS_DIR)/$(REGISTRY_HOSTNAME)/$(NAMESPACE)/$(PROVIDER_TYPE)/$(VERSION)/$(GOOS)_$(GOARCH)
	cp $(BINARY_NAME) $(TERRAFORM_PLUGINS_DIR)/$(REGISTRY_HOSTNAME)/$(NAMESPACE)/$(PROVIDER_TYPE)/$(VERSION)/$(GOOS)_$(GOARCH)/

# Run unit tests
.PHONY: test
test:
	go test -v -race -coverprofile=coverage.out ./...

# Run acceptance tests
.PHONY: testacc
testacc:
	TF_ACC=1 go test ./... -v $(TESTARGS) -timeout 120m

# Generate documentation
.PHONY: docs
docs:
	@echo "Installing terraform-plugin-docs..."
	@go install github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs@latest
	@echo "Generating documentation..."
 	@$(shell go env GOPATH)/bin/tfplugindocs generate --provider-name vergecloud
	@echo "Documentation generated in docs/ directory"

# Validate documentation
.PHONY: docs-validate
docs-validate:
	@echo "Installing terraform-plugin-docs..."
	@go install github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs@latest
	@echo "Validating documentation..."
 	@$(shell go env GOPATH)/bin/tfplugindocs validate

# Validate examples
.PHONY: examples-validate
examples-validate: build
	@echo "Validating example Terraform configurations..."
	@./scripts/validate-examples.sh

# Install documentation generation tool
.PHONY: install-docs-tool
install-docs-tool:
	@echo "Installing terraform-plugin-docs..."
	@go install github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs@latest

# Format code
.PHONY: fmt
fmt:
	gofumpt -w .
	go mod tidy

# Lint code
.PHONY: lint
lint:
	golangci-lint run --timeout=5m

# Security scan
.PHONY: sec
sec:
	gosec ./...

# Vulnerability check
.PHONY: vuln
vuln:
	govulncheck ./...

# Clean build artifacts
.PHONY: clean
clean:
	rm -f terraform-provider-vergecloud

# Download dependencies
.PHONY: deps
deps:
	go mod download
	go mod tidy

# Run all checks
.PHONY: check
check: fmt lint test

# Development setup
.PHONY: dev-setup
dev-setup:
	go mod download
	go mod tidy

# Release build (cross-platform)
.PHONY: release
release:
	GOOS=linux GOARCH=amd64 go build -o dist/terraform-provider-vergecloud_linux_amd64
	GOOS=darwin GOARCH=amd64 go build -o dist/terraform-provider-vergecloud_darwin_amd64
	GOOS=windows GOARCH=amd64 go build -o dist/terraform-provider-vergecloud_windows_amd64.exe

# Help
.PHONY: help
help:
	@echo "Available targets:"
	@echo "  build             - Build the provider binary"
	@echo "  install           - Install the provider locally"
	@echo "  test              - Run unit tests"
	@echo "  testacc           - Run acceptance tests"
	@echo "  docs              - Generate documentation"
	@echo "  docs-validate     - Validate documentation"
	@echo "  examples-validate - Validate example configurations"
	@echo "  fmt               - Format Go code"
	@echo "  lint              - Run linter"
	@echo "  clean             - Clean build artifacts"
	@echo "  deps              - Download and tidy dependencies"
	@echo "  check             - Run fmt, lint, and test"
	@echo "  dev-setup         - Set up development environment"
	@echo "  release           - Build cross-platform binaries"
	@echo "  help              - Show this help message"
