.DEFAULT_GOAL := help

# Terraform Provider Variables
BINARY_NAME = terraform-provider-vergecloud
VERSION ?= 1.0.0
GOOS ?= $(shell go env GOOS)
GOARCH ?= $(shell go env GOARCH)
TERRAFORM_PLUGINS_DIR = ~/.terraform.d/plugins
REGISTRY_HOSTNAME = registry.terraform.io
NAMESPACE = vergecloud
PROVIDER_TYPE = vergecloud

# ===== Core Commands =====

## Build the provider binary
.PHONY: build
build:
	go build -ldflags="-s -w -X main.version=$(VERSION)" -o $(BINARY_NAME)

## Install provider locally (requires build)
.PHONY: install
install: build
	mkdir -p $(TERRAFORM_PLUGINS_DIR)/$(REGISTRY_HOSTNAME)/$(NAMESPACE)/$(PROVIDER_TYPE)/$(VERSION)/$(GOOS)_$(GOARCH)
	cp $(BINARY_NAME) $(TERRAFORM_PLUGINS_DIR)/$(REGISTRY_HOSTNAME)/$(NAMESPACE)/$(PROVIDER_TYPE)/$(VERSION)/$(GOOS)_$(GOARCH)/

# ===== Code Generation =====

## Regenerate internal/sources/cdn from the cdn-api spec (siblings: ../cdn-api, ../platform-blueprints)
CDN_API ?= ../cdn-api
GEN_MAKEFILE ?= ../platform-blueprints/ci-templates/generate-clients/Makefile
.PHONY: generate
generate:
	cd $(CDN_API) && $(MAKE) -f $(abspath $(GEN_MAKEFILE)) terraform SPEC=docs/v1.openapi.yml PACKAGE_NAME=cdn
	rsync -a --delete $(CDN_API)/.generated/terraform-provider-vergecloud/internal/sources/cdn/ internal/sources/cdn/

## Regenerate, then fail on broken/duplicate/unusable generated resources (CI gate)
.PHONY: validate-generated
validate-generated: generate
	go build ./...
	go vet ./internal/sources/...
	go test ./internal/provider -run 'TestGenerated'

# ===== Documentation =====

## Generate Terraform documentation
.PHONY: docs
docs:
	@go install github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs@latest
	@$(shell go env GOPATH)/bin/tfplugindocs generate

## Validate documentation
.PHONY: docs-validate
docs-validate:
	@go install github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs@latest
	@$(shell go env GOPATH)/bin/tfplugindocs validate

# ===== Testing =====

## Run unit tests
.PHONY: test
test:
	go test -v -race -coverprofile=coverage.out ./...

## Run acceptance tests (requires VERGECLOUD_API_KEY)
.PHONY: testacc
testacc:
	TF_ACC=1 go test ./... -v $(TESTARGS) -timeout 120m

# ===== Code Quality =====

## Format Go code
.PHONY: fmt
fmt:
	gofmt -s -w .
	go mod tidy

## Lint code with golangci-lint
.PHONY: lint
lint:
	golangci-lint run --timeout=15m

## Security scan with gosec
.PHONY: sec
sec:
	gosec ./...

## Check for vulnerabilities
.PHONY: vuln
vuln:
	govulncheck ./...

## Run all checks (fmt, lint, test, build)
.PHONY: check
check: fmt lint test build

# ===== Maintenance =====

## Clean build artifacts
.PHONY: clean
clean:
	rm -f $(BINARY_NAME)

## Download and tidy dependencies
.PHONY: deps
deps:
	go mod download
	go mod tidy

## Build cross-platform binaries (linux, darwin, windows)
.PHONY: release
release:
	mkdir -p dist
	GOOS=linux GOARCH=amd64 go build -o dist/$(BINARY_NAME)_linux_amd64
	GOOS=darwin GOARCH=amd64 go build -o dist/$(BINARY_NAME)_darwin_amd64
	GOOS=windows GOARCH=amd64 go build -o dist/$(BINARY_NAME)_windows_amd64.exe

## Show this help message
.PHONY: help
help:
	@echo "VergeCloud Terraform Provider - Available Targets"
	@echo ""
	@grep -E "^##" $(MAKEFILE_LIST) | sed 's/^## //' | nl
