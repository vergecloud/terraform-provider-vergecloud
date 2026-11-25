# Interacting with the `terraform-provider-vergecloud` Repository

This document provides guidance for an AI agent on how to interact with this codebase.

## 1. Modifying Code

-   **Primary Language:** Go.
-   **Code Formatting:** Use `make fmt` to format your changes before submitting.
-   **Linting:** Use `make lint` to check for any style issues.
-   **Regenerating Docs:** If you modify any of the resource or data source schemas, you must run `make docs` to regenerate the documentation.

## 2. Running Tests

-   **Unit Tests:** Run `make test` to execute the unit tests.
-   **Acceptance Tests:** Run `make testacc` to execute the acceptance tests. These tests require valid VergeCloud API credentials to be configured as environment variables (`VERGECLOUD_API_KEY` and `VERGECLOUD_ENDPOINT`).

## 3. Creating Commits

-   Follow conventional commit standards (e.g., `feat: add new resource`, `fix: correct bug in domain resource`).
-   Ensure all checks pass (`make check`) before committing.

## 4. Creating New Resources or Data Sources

1.  Create a new file in `internal/provider/` for the resource or data source (e.g., `new_resource.go`).
2.  Implement the resource or data source using the `terraform-plugin-framework`.
3.  Add the new resource or data source to the `provider.go` file.
4.  Add documentation for the new resource or data source in the `docs/` directory.
5.  Add example usage in the `examples/` directory.
6.  Add unit and acceptance tests.
7.  Run `make docs` to generate the documentation.