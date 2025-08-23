# Gemini Project Briefing: terraform-provider-vergecloud

## 1. Project Overview

This repository contains the source code for the VergeCloud Terraform provider. It allows users to manage their VergeCloud infrastructure using HashiCorp's Terraform. The provider is written in Go and uses the `terraform-plugin-framework`.

## 2. Core Technologies

- **Language:** Go
- **Framework:** `terraform-plugin-framework`
- **Build:** Go build tools, `make`
- **Dependencies:** `hashicorp/terraform-plugin-framework`, `hashicorp/terraform-plugin-go`, etc. (see `go.mod`)

## 3. Project Structure

- `main.go`: Entry point for the provider.
- `internal/provider/`: Main provider logic, including resource and data source implementations.
- `internal/client/`: HTTP client for interacting with the VergeCloud API.
- `docs/`: Documentation for the provider's resources and data sources.
- `examples/`: Example Terraform configurations.
- `Makefile`: Contains common development tasks.

## 4. Development Workflow

### Setup

1.  Install Go (see `go.mod` for version).
2.  Install Terraform.
3.  Clone the repository.
4.  Run `make dev-setup` to install dependencies.

### Common Commands

-   `make build`: Build the provider binary.
-   `make install`: Build and install the provider locally for testing.
-   `make test`: Run unit tests.
-   `make testacc`: Run acceptance tests (requires VergeCloud API credentials).
-   `make fmt`: Format the Go code.
-   `make lint`: Run the linter.
-   `make docs`: Generate documentation.
-   `make check`: Run all checks (format, lint, test).

## 5. Architectural Patterns

- The provider follows the standard structure for a `terraform-plugin-framework`-based provider.
- The `provider.go` file in `internal/provider` configures the provider.
- Each resource and data source has its own file (e.g., `domain_resource.go`, `dns_records_data_source.go`).
- A dedicated HTTP client is used to communicate with the VergeCloud API.

## 6. Key Files for Review

-   `main.go`: To understand the provider's entry point and configuration.
-   `internal/provider/provider.go`: To understand the overall provider structure.
-   `internal/client/client.go`: To understand how the provider interacts with the VergeCloud API.
-   `Makefile`: To understand the available development commands.
-   `README.md`: For a high-level overview of the project.