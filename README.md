# Terraform Provider for VergeCloud

[![Release](https://img.shields.io/github/v/release/vergecloud/terraform-provider-vergecloud?include_prereleases)](https://github.com/vergecloud/terraform-provider-vergecloud/releases)
[![Registry](https://img.shields.io/badge/registry-terraform-blue)](https://registry.terraform.io/providers/vergecloud/vergecloud)
[![License](https://img.shields.io/badge/license-MPL--2.0-blue)](LICENSE)
[![Go Report Card](https://goreportcard.com/badge/github.com/vergecloud/terraform-provider-vergecloud)](https://goreportcard.com/report/github.com/vergecloud/terraform-provider-vergecloud)

The official Terraform/OpenTofu provider for [VergeCloud](https://vergecloud.com), an edge computing and CDN platform.

## Table of Contents

- [Features](#features)
- [Requirements](#requirements)
- [Installation](#installation)
- [Configuration](#configuration)
- [Usage](#usage)
- [Project Structure](#project-structure)
- [Local Development](#local-development)
- [Testing](#testing)
- [Releasing](#releasing)
- [Troubleshooting](#troubleshooting)
- [Contributing](#contributing)

---

## Features

All resources and data sources are generated from the VergeCloud CDN OpenAPI spec. Full list and schemas: [`docs/`](docs/) or the [Terraform Registry](https://registry.terraform.io/providers/vergecloud/vergecloud/latest/docs).

| Area | Resources (`vergecloud_*`) |
|------|----------------------------|
| Domains | `domains`, `domains_host_header_whitelists`, `customer_domains` |
| DNS | `dns_records` |
| Caching & delivery | `caching`, `acceleration`, `page_rules`, `response_transforms`, `image_resize`, `custom_pages` |
| SSL | `ssl`, `ssl_cert` |
| Security | `firewall_rules`, `firewall_settings`, `account_firewall_rules`, `waf_rules`, `waf_packages`, `waf_settings`, `global_waf`, `ddos_rules`, `ddos_settings`, `rate_limiting_rules`, `rate_limiting_settings`, `lists`, `lists_items` |
| Load balancing | `load_balancers`, `load_balancers_pools`, `load_balancers_pools_origins`, `advanced_load_balancers`, `active_health_check`, `transport_layer_proxies` |
| Logging | `log_forwarders` |

Most resources have a matching data source with the same name.

---

## Requirements

- [Terraform](https://developer.hashicorp.com/terraform/install) >= 1.0 or [OpenTofu](https://opentofu.org)
- VergeCloud account with an API key
- Development only: [Go](https://go.dev/doc/install) >= 1.26 (see `go.mod`), [golangci-lint](https://golangci-lint.run) v2 built with Go >= 1.26

---

## Installation

```hcl
terraform {
  required_providers {
    vergecloud = {
      source  = "vergecloud/vergecloud"
      version = "1.0.0-beta.4"
    }
  }
}
```

The provider is in beta. Terraform only selects a pre-release when `version` names it exactly; `~> 1.0` does not match. See [releases](https://github.com/vergecloud/terraform-provider-vergecloud/releases) for the newest version and [`docs/` on `dev`](https://github.com/vergecloud/terraform-provider-vergecloud/tree/dev/docs) for the beta schemas.

---

## Configuration

The provider sends the API key as the `X-API-Key` header. `endpoint` is the API host only; the provider calls `/cdn/v1/...` under it.

```bash
export VERGECLOUD_API_KEY="your-api-key"
export VERGECLOUD_ENDPOINT="https://api.vergecloud.com"
```

Or in the provider block:

```hcl
provider "vergecloud" {
  endpoint = "https://api.vergecloud.com"
  api_key  = var.vergecloud_api_key
}
```

---

## Usage

```hcl
provider "vergecloud" {}

# Look up a domain already added to the account
data "vergecloud_domains" "example" {
  domain = "example.com"
}

# Create a DNS record
resource "vergecloud_dns_records" "www" {
  domain = data.vergecloud_domains.example.domain
  name   = "www"
  type   = "a"
  a      = [{ ip = "192.0.2.1" }]
  ttl    = 300
  cloud  = true
}
```

More examples: [`examples/`](examples/).

---

## Project Structure

```
internal/
├── provider/            # provider config, client setup, tests
└── sources/cdn/         # generated from the CDN OpenAPI spec — do not edit by hand
    ├── registry.go      # Resources() / DataSources() consumed by provider.go
    ├── client/          # API client
    └── <tag>/           # one package per API tag (dns_records, firewall, waf, ...)
```

---

## Local Development

```bash
make build    # build ./terraform-provider-vergecloud
make test     # unit tests (race + coverage)
make fmt      # gofmt + go mod tidy
make lint     # golangci-lint
make docs     # regenerate docs/ from schemas + templates/ + examples/
make check    # fmt + lint + test + build
make help     # all targets
```

---

## Testing

### Unit tests

```bash
make test
```

Offline checks: provider schema validation and generated-resource checks (`TestGenerated*`).

### Testing a local build

```hcl
# ~/.terraformrc or a file referenced by TF_CLI_CONFIG_FILE
provider_installation {
  dev_overrides {
    "registry.terraform.io/vergecloud/vergecloud" = "/path/to/terraform-provider-vergecloud"
  }
  direct {}
}
```

Run `make build`, skip `terraform init`, then run `plan`/`apply` directly. After `apply`, a second `plan -detailed-exitcode` must exit 0. Debug HTTP traffic with `TF_LOG=DEBUG`.

---

## Releasing

Releases are automated by [`.github/workflows/release.yml`](.github/workflows/release.yml) using semantic-release and GoReleaser:

| Push to | Result |
|---------|--------|
| `dev` | pre-release `vX.Y.Z-beta.N` |
| `main` | stable `vX.Y.Z` |

The version bump comes from [Conventional Commits](https://www.conventionalcommits.org/): `fix:`/`perf:` = patch, `feat:` = minor, `feat!:`/`BREAKING CHANGE` = major, anything else = no release. The Terraform Registry picks up new GitHub releases via webhook. Pushing a `v*` tag manually releases that exact tag.

---

## Troubleshooting

| Problem | Fix |
|---------|-----|
| `golangci-lint ... lower than the targeted Go version` | `go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest` and put `$(go env GOPATH)/bin` first in `PATH` |
| `An argument named "x" is not expected here` | Schema changed after regeneration; check `docs/resources/<name>.md` |
| `no available releases match the given constraints` | Pin the exact beta version, see [Installation](#installation) |
| `value` rejected on `vergecloud_dns_records` | Since `1.0.0-beta.4` each record type has its own attribute: `type = "a"` with `a = [{ ip = "192.0.2.1" }]`. State upgrades automatically; configs need rewriting |
| Second `plan` not empty after `apply` | Read/write mismatch in that resource; open an issue |
| `init` fails with dev overrides | Expected; skip `init` |

---

## Contributing

1. Branch from `dev`.
2. Make your changes (do not edit `internal/sources/cdn` by hand).
3. Run `make check` and `make docs`.
4. Open a PR to `dev` with a Conventional Commit title (`feat: ...`, `fix: ...`, `docs: ...`).

---

## License

Mozilla Public License 2.0 — see [LICENSE](LICENSE).

## Support

- [VergeCloud documentation](https://vergecloud.com/docs)
- [GitHub issues](https://github.com/vergecloud/terraform-provider-vergecloud/issues)
