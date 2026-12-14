# Interacting with the `terraform-provider-vergecloud` Repository

This document provides guidance for an AI agent on how to interact with this codebase.

## 1. Code Layout

-   **Primary Language:** Go.
-   **Generated code:** `internal/sources/cdn/` is generated from the CDN OpenAPI spec. **Never edit it by hand**.
-   **Hand-written code:** `internal/provider/` (provider config, client, tests), `templates/`, `examples/`.

## 2. Modifying Code

-   **Code Formatting:** Use `make fmt` to format your changes before submitting.
-   **Linting:** Use `make lint` to check for any style issues.
-   **Regenerating Docs:** If any resource or data source schema changed, run `make docs`. Do not edit `docs/` by hand; edit `templates/` or `examples/` instead.

## 3. Running Tests

-   **Unit Tests:** Run `make test` (offline schema and generated-resource checks).
-   **Acceptance Tests:** Run `make testacc`. Requires `VERGECLOUD_API_KEY` and `VERGECLOUD_ENDPOINT`.

## 4. Creating Commits

-   Follow conventional commit standards (e.g., `feat: add new resource`, `fix: correct bug in domain resource`). Commit type drives the semantic-release version bump.
-   Ensure all checks pass (`make check`) before committing.
-   Branch from and target `dev` (beta releases); `main` produces stable releases.

## 5. Examples and Docs

1.  Keep `examples/` valid against the current schema (`terraform validate` with a local build).
2.  Run `make docs` after any schema or example change.
