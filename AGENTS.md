# Repository Guidelines

## Project Structure & Module Organization
- Core provider logic lives under `internal/provider`, grouped by resource or data source file (e.g., `resource_project.go`, `data_source_region.go`).
- API integrations live in `internal/client` with shared models in `internal/models`; `main.go` wires the provider.
- Docs reside in `docs/`, examples in `examples/`, and automation helpers in `scripts/` and `templates/`.

## Build, Test, and Development Commands
- `make fmt` runs `gofmt` and module tidying across tracked Go sources.
- `make lint` executes the lint suite (golangci-lint) with repo-standard settings.
- `make test` triggers the Go unit test suite; use for quick validation before opening a PR.
- `make testacc` runs acceptance tests; set `VERGECLOUD_TOKEN` and `VERGECLOUD_ENDPOINT` beforehand and expect live API calls.
- `make docs` regenerates resource and data source docs; run whenever schemas change.
- `make check` bundles formatting, linting, and tests for a pre-commit gate.

## Coding Style & Naming Conventions
- Follow idiomatic Go: gofmt-formatted code, tabs for indentation, and exported identifiers documented with full sentences.
- Name resource files `resource_<name>.go` and data sources `data_source_<name>.go` to keep `provider.go` wiring obvious.
- Keep Terraform schema attribute names snake_case and align struct tags with API fields; add plan modifiers only when behavior differs from defaults.

## Testing Guidelines
- Unit tests use Go’s standard `testing` package; place them alongside source files with `_test.go` suffix and descriptive `TestResourceName` functions.
- Mock external calls with fakes or fixtures in `internal/client`; reserve real API calls for acceptance tests.
- Acceptance tests need valid VergeCloud credentials and can incur costs—skip suites only when blocked by external issues and document the reason.

## Commit & Pull Request Guidelines
- Write conventional commits (`feat:`, `fix:`, `chore:`); scope in lowercase and keep summary under 72 characters.
- Open PRs with a problem statement, high-level solution, test evidence (`make check` output), and any schema-impacting notes.
- Reference related issues or tickets in the PR body and highlight doc or example updates.
- Request review once CI passes and keep follow-up commits focused; squash cleanly before merging if the project prefers linear history.

## Security & Configuration Tips
- Never commit VergeCloud credentials; export them in your shell and remind reviewers in PR notes when acceptance tests were run.
- Review generated docs and templates for accidental secrets or tenant identifiers before pushing.
