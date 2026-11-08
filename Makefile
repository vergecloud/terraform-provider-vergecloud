default: build

# Variables
BINARY_NAME=terraform-provider-vergecloud
VERSION?=1.0.0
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

# Report SDK operations not yet covered by provider_spec.yaml
.PHONY: spec-check
spec-check:
	@go run ./tools/specgen check -spec provider_spec.yaml -root .

# Scaffold service, example and import files for every uncovered operation
# into the service package that matches its SDK tag. Existing files are kept.
.PHONY: spec-scaffold
spec-scaffold:
	@go run ./tools/specgen scaffold -spec provider_spec.yaml -root .

# Generate documentation
.PHONY: docs
docs:
	@echo "Installing terraform-plugin-docs..."
	@go install github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs@latest
	@echo "Generating documentation..."
	@$(shell go env GOPATH)/bin/tfplugindocs generate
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
	gofmt -s -w .
	go mod tidy

# Lint code
.PHONY: lint
lint:
	golangci-lint run --timeout=15m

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

# Run all checks (including spec coverage)
.PHONY: check
check: fmt lint test spec-check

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
	@echo ""
	@echo "Build & Test:"
	@echo "  build             - Build the provider binary"
	@echo "  install           - Install the provider locally"
	@echo "  test              - Run unit tests"
	@echo "  testacc           - Run acceptance tests (requires VERGECLOUD_API_KEY)"
	@echo "  check             - Run fmt, lint, test, and spec-check"
	@echo ""
	@echo "Documentation:"
	@echo "  docs              - Generate documentation"
	@echo "  docs-validate     - Validate documentation"
	@echo "  examples-validate - Validate example configurations"
	@echo ""
	@echo "Code Quality:"
	@echo "  fmt               - Format Go code"
	@echo "  lint              - Run linter"
	@echo "  sec               - Run security scan (gosec)"
	@echo "  vuln              - Check for vulnerabilities (govulncheck)"
	@echo ""
	@echo "Specification & Code Generation:"
	@echo "  spec-check        - Audit SDK coverage vs provider_spec.yaml"
	@echo "  spec-scaffold     - Generate stubs for uncovered SDK operations"
	@echo ""
	@echo "Maintenance:"
	@echo "  clean             - Clean build artifacts"
	@echo "  deps              - Download and tidy dependencies"
	@echo "  dev-setup         - Set up development environment"
	@echo "  release           - Build cross-platform binaries"
	@echo "  help              - Show this help message"
	@echo ""
	@echo "See SPECGEN_GUIDE.md for detailed workflow documentation."
