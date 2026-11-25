# Terraform Provider for VergeCloud

[![Release](https://img.shields.io/github/v/release/vergecloud/terraform-provider-vergecloud)](https://github.com/vergecloud/terraform-provider-vergecloud/releases)
[![Registry](https://img.shields.io/badge/registry-terraform-blue)](https://registry.terraform.io/providers/vergecloud/vergecloud)
[![License](https://img.shields.io/badge/license-MPL--2.0-blue)](LICENSE)
[![Go Report Card](https://goreportcard.com/badge/github.com/vergecloud/terraform-provider-vergecloud)](https://goreportcard.com/report/github.com/vergecloud/terraform-provider-vergecloud)

The official Terraform provider for [VergeCloud](https://vergecloud.com), a comprehensive edge computing and CDN platform. Manage infrastructure as code using Terraform.

## Table of Contents

- [Features](#-features)
- [Installation](#-installation)
- [Configuration](#-configuration)
- [Usage](#-usage)
- [Local Development](#-local-development)
- [Syncing with SDK Updates](#-syncing-with-sdk-updates)
- [Automated Version Updates](#-automated-version-updates)
- [Testing](#-testing)
- [Contributing](#-contributing)

---

## 🚀 Features

### Resources
- **🔗 DNS Records** — A, AAAA, CNAME, MX, TXT and other DNS record types
- **📄 Page Rules** — Cache and performance rules
- **⚙️ Cache Settings** — Cache behavior configuration

### Data Sources
- **🌐 Domains** — Read domains from account
- **🔗 DNS Records** — Query DNS records
- **📄 Page Rules** — Query page rules
- **⚙️ Cache Settings** — Query cache settings
- **More** — Firewall rules, WAF, load balancing, health checks, and more

Domains are added outside Terraform (in the dashboard) and exposed via read-only data sources.

---

## 📋 Requirements

- [Terraform](https://www.terraform.io/downloads.html) >= 1.0
- VergeCloud account with API access
- [Go](https://golang.org/doc/install) >= 1.24 (for development only)
- golangci-lint (for linting)

---

## 📦 Installation

### From Terraform Registry (Recommended)

The VergeCloud provider is available on the [Terraform Registry](https://registry.terraform.io/providers/vergecloud/vergecloud).

```hcl
terraform {
  required_version = ">= 1.0"
  required_providers {
    vergecloud = {
      source  = "vergecloud/vergecloud"
      version = "~> 1.0"
    }
  }
}
```

### For Development

```bash
git clone https://github.com/vergecloud/terraform-provider-vergecloud.git
cd terraform-provider-vergecloud
go install
```

---

## 🔧 Configuration

### Authentication

The provider authenticates with a VergeCloud **API key** sent as the `X-API-Key` header.

#### Option 1: Environment Variables (Recommended)

```bash
export VERGECLOUD_API_KEY="your-api-key"
export VERGECLOUD_ENDPOINT="https://api.vergecloud.com"
```

#### Option 2: Provider Configuration

```hcl
provider "vergecloud" {
  api_key  = var.vergecloud_api_key
  endpoint = "https://api.vergecloud.com"
}
```

#### Option 3: Terraform Variables

```hcl
variable "vergecloud_api_key" {
  description = "VergeCloud API key"
  type        = string
  sensitive   = true
}
```

---

## 💻 Usage

### Quick Start: Using the Provider

```hcl
terraform {
  required_providers {
    vergecloud = {
      source = "vergecloud/vergecloud"
    }
  }
}

provider "vergecloud" {
  api_key  = var.vergecloud_api_key
  endpoint = var.vergecloud_endpoint
}

# Look up a domain
data "vergecloud_domain" "example" {
  name = "example.com"
}

# Create a DNS record
resource "vergecloud_dns_record" "www" {
  domain_name = data.vergecloud_domain.example.name
  name        = "www"
  type        = "A"
  content     = "192.0.2.1"
  ttl         = 300
}

# Configure cache settings
resource "vergecloud_cache_settings" "example" {
  domain_name                = data.vergecloud_domain.example.name
  cache_everything           = true
  default_cache_ttl          = 3600
  browser_cache_ttl          = 1800
  respect_server_expires     = true
}
```

---

## 🛠 Local Development

### Prerequisites

- Go 1.24+
- golangci-lint

### Building

```bash
# Build the provider
make build

# Build and install locally for Terraform
make install
```

### Quick Commands

```bash
make build              # Build provider binary
make install           # Install locally
make test              # Run unit tests
make testacc           # Run acceptance tests (requires VERGECLOUD_API_KEY)
make fmt               # Format code
make lint              # Lint code
make docs              # Generate Terraform documentation
make check             # Run all checks (fmt, lint, test, spec-check)
make help              # Show all available commands
```

See `make help` for complete list of targets.

### Development Workflow

1. **Make changes** in `internal/service/<tag>/` organized by SDK operations
2. **Test locally**: `make test`
3. **Format and lint**: `make fmt && make lint`
4. **Generate docs**: `make docs`
5. **Full validation**: `make check`

### Adding New Resources

This provider follows the **Cloudflare pattern**: resources wrap the auto-generated SDK without custom scaffolding.

**To add a new resource:**

1. **Copy existing resource** from `internal/service/{package}/`:
```bash
cp internal/service/dns/dns_record_resource.go internal/service/newservice/new_resource.go
```

2. **Update the new resource** to match your API:
   - Replace SDK method calls with the ones for your resource
   - Update schema attributes from API response structure
   - Implement Create/Read/Update/Delete logic

3. **Register in provider** (`internal/provider/provider.go`):
```go
// Add import
"github.com/vergecloud/terraform-provider-vergecloud/internal/service/newservice"

// Add to Resources()
newservice.NewResource,
```

4. **Test and document:**
```bash
make fmt && make lint && make build
make docs  # Auto-generate docs from schema
make test
```

**Resource template pattern** (copy from `dns_record_resource.go`):
- Schema definition from SDK types
- CRUD operations calling SDK methods
- Error handling and retries (handled by SDK client)
- Attributes mapped 1:1 from API response

### Project Structure

```
internal/service/
├── domain/          # Domain operations
├── dns/             # DNS record operations
├── delivery/        # Cache and page rule operations
├── loadbalancer/    # Load balancing operations
├── security/        # Firewall operations
├── traffic/         # DDoS and rate limiting
├── waf/             # WAF operations
└── advancedlb/      # Advanced load balancing
```

Resources are organized by their SDK operation tags for clarity and maintainability.

---

## 🔄 Syncing with SDK Updates

When the [cdn-go-sdk](https://github.com/vergecloud/cdn-go-sdk) is updated:

```bash
go get -u github.com/vergecloud/cdn-go-sdk && go mod tidy
```

Then add new resources following the **copy-paste pattern** above. The SDK update brings new API methods; wrap them as Terraform resources.

**Workflow:**
1. Update SDK: `go get -u github.com/vergecloud/cdn-go-sdk`
2. Check SDK docs for new methods
3. Add resources by copying existing templates
4. Implement CRUD calls to new SDK methods
5. Test: `make fmt && make lint && make build && make test`
   - Add tests and examples

5. **Update provider registration:**
   - Edit `internal/provider/provider.go`
   - Add generated resources to `.Resources()` slice
   - Add generated data sources to `.DataSources()` slice
   - (PRs can auto-update this; see GitHub Workflow section)

6. **Validate and commit:**
   ```bash
   make fmt        # Format code
   make lint       # Lint
   make test       # Unit tests
   make docs       # Generate Terraform docs
   make check      # All checks
   ```

### Understanding the Contract File

`provider_spec.yaml` maps SDK operations to Terraform resources:

```yaml
sdk_version: v1.70.4-beta.0
services:
  - tag: 'Domain'
    package: domain
    types:
      - name: vergecloud_domain
        kind: data-source
        operations: [domains.show, domains.index]
    ignored:
      - operation: domains.store
        reason: domain registration requires plan selection
```

This ensures every SDK operation is either:
- **Covered**: Mapped to a Terraform resource or data source
- **Ignored**: Deliberately excluded with documented reason

---

## 🤖 Automated Version Updates

The provider automatically syncs when the SDK releases updates.

### How It Works

1. **SDK publishes a release** (e.g., v1.70.5)

2. **GitHub Actions triggers automatically**
   ```
   .github/workflows/sync-provider.yml
   ```

3. **Workflow runs:**
   - Updates go.mod with new SDK version
   - Formats code
   - Runs linting
   - Runs unit tests
   - Regenerates documentation
   - Creates a **draft pull request**

4. **Draft PR includes:**
   - Automated changes (SDK update, formatting, etc.)
   - Detailed next steps for implementation
   - Checklist for reviewer
   - Labels: `dependencies`, `automated`, `provider-sync`

5. **Developer reviews PR:**
   - Check coverage gaps: `make spec-check`
   - Implement new resources if needed: `make spec-scaffold`
   - Update `provider_spec.yaml`
   - Run full validation: `make check`

6. **Merge and release**
   - Merge PR to main
   - Tag new version
   - GitHub Actions publishes to Terraform Registry

### Manual Trigger

If needed, manually trigger the sync:
- Go to Actions → "Sync Terraform Provider from SDK"
- Click "Run workflow"
- Enter SDK version (e.g., `1.70.4`)

---

## 🧪 Testing

### Unit Tests

```bash
make test
```

Runs unit tests with race detection and coverage reporting.

### Acceptance Tests

```bash
export VERGECLOUD_API_KEY="your-api-key"
export VERGECLOUD_ENDPOINT="https://api.vergecloud.com"
make testacc
```

Acceptance tests require live API access.

### Local Testing with Dev Override

For local provider testing without installing to Terraform plugins directory:

1. **Build the provider:**
   ```bash
   make build
   ```

2. **Create a `.terraformrc` in your Terraform working directory:**
   ```hcl
   provider_installation {
     dev_overrides {
       "vergecloud/vergecloud" = "/path/to/terraform-provider-vergecloud"
     }
     direct {}
   }
   ```

3. **Run Terraform with the dev override:**
   ```bash
   terraform init
   terraform plan
   terraform apply
   ```

   Terraform will use the locally built provider instead of downloading from registry.

---

## 🔍 Troubleshooting

### Build fails with "cannot find package"

**Fix:** Update go.mod and verify imports:
```bash
go mod tidy
make build
```

### Resource CRUD logic missing

Resources are templates wrapping SDK methods. Check existing resource in `internal/service/dns/dns_record_resource.go` for the pattern to follow.

### New SDK methods not auto-wired

There's no auto-scaffolding—follow the copy-paste pattern to add resources. See "Adding New Resources" section above.

### "uncovered operation(s)"

A new SDK operation isn't yet mapped to Terraform.

**Fix:**
```bash
make spec-list        # Find the operation
# Decide: resource, data-source, or ignore?
# Update provider_spec.yaml
make spec-check       # Verify
```

### Linting fails

**Fix:**
```bash
make fmt      # Auto-format
make lint     # Check again
```

### Tests fail

**Fix:**
```bash
go test -v ./internal/service/pkg -run TestName  # Run specific test
# Fix the code
make test     # Verify
```

---

## 🚀 Versioning

### Automated Versioning

The provider uses semantic versioning:
- **Major**: Breaking changes
- **Minor**: New features
- **Patch**: Bug fixes

Versions are:
1. Tagged in Git (e.g., `v1.2.0`)
2. Built by GitHub Actions
3. Published to Terraform Registry
4. Available via `terraform init`

### Release Process

1. **Merge changes** to main branch
2. **Tag release:**
   ```bash
   git tag v1.2.0
   git push origin v1.2.0
   ```
3. **GitHub Actions** automatically:
   - Builds cross-platform binaries
   - Creates release on GitHub
   - Publishes to Terraform Registry

---

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Write tests
5. Run checks:
   ```bash
   make check
   ```
6. Submit a pull request

Follow [Conventional Commits](https://www.conventionalcommits.org/):
- `feat: add new resource`
- `fix: correct bug in domain resource`
- `docs: update README`

---

## 📄 License

This project is licensed under the Mozilla Public License 2.0 - see the [LICENSE](LICENSE) file for details.

---

## 💬 Support

For support and questions:
- Check [VergeCloud documentation](https://vergecloud.com/docs)
- Contact VergeCloud support
- Open an issue on [GitHub](https://github.com/vergecloud/terraform-provider-vergecloud/issues)

---

## 🔗 Quick Links

- **Terraform Registry**: https://registry.terraform.io/providers/vergecloud/vergecloud
- **GitHub Repository**: https://github.com/vergecloud/terraform-provider-vergecloud
- **VergeCloud API Docs**: https://vergecloud.com/docs/api
- **VergeCloud Go SDK**: https://github.com/vergecloud/cdn-go-sdk

---

## Key Makefile Commands

| Command | Purpose |
|---------|---------|
| `make help` | Show all available targets |
| `make build` | Build the provider binary |
| `make install` | Install locally for Terraform |
| `make test` | Run unit tests |
| `make testacc` | Run acceptance tests |
| `make spec-check` | Audit SDK coverage |
| `make spec-scaffold` | Generate resource stubs |
| `make spec-list` | List all SDK operations |
| `make fmt` | Format code |
| `make lint` | Lint code |
| `make docs` | Generate Terraform documentation |
| `make check` | Run all checks |
| `make clean` | Clean build artifacts |

Run `make help` for complete documentation.
