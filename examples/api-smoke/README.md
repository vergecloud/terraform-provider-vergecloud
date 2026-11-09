# VergeCloud Terraform Provider Smoke Test

**Complete test suite for the VergeCloud Terraform provider** covering all 18 resources + 26 data sources across 8 service categories.

Domain: `sajad.run.place` (change in `terraform.tfvars` if needed).

## Quick Start (3 minutes)

### Option A: Production API
```bash
cd /Users/sajad/Documents/vergecloud/terraform-provider-vergecloud
make build
export TF_CLI_CONFIG_FILE=$HOME/.terraform.d/dev-overrides.tfrc
cat > $TF_CLI_CONFIG_FILE <<'EOF'
dev_overrides {
  "vergecloud/vergecloud" = "/Users/sajad/Documents/vergecloud/terraform-provider-vergecloud"
}
disable_checkpoint = true
EOF

export VERGECLOUD_API_KEY="your-prod-api-key"
export VERGECLOUD_ENDPOINT="https://api.vergecloud.com"  # or your custom endpoint

cd examples/api-smoke
terraform validate
terraform plan -out=tfplan
terraform apply tfplan
terraform output
terraform destroy
```

### Option B: Development SDK + Dev API (Recommended for testing new SDK versions)
```bash
cd /Users/sajad/Documents/vergecloud/terraform-provider-vergecloud

# Use local/dev SDK version (if different from v1.51.1)
export CDN_GO_SDK_PATH="/path/to/local/cdn-go-sdk"  # Or v1.52.0-dev branch
go mod edit -replace github.com/vergecloud/cdn-go-sdk=$CDN_GO_SDK_PATH
go mod tidy

# Build with dev SDK
make build

# Set up dev override
export TF_CLI_CONFIG_FILE=$HOME/.terraform.d/dev-overrides.tfrc
cat > $TF_CLI_CONFIG_FILE <<'EOF'
dev_overrides {
  "vergecloud/vergecloud" = "/Users/sajad/Documents/vergecloud/terraform-provider-vergecloud"
}
disable_checkpoint = true
EOF

export VERGECLOUD_API_KEY="your-dev-api-key"
export VERGECLOUD_ENDPOINT="https://api.vergecloud.dev"

cd examples/api-smoke
terraform validate
terraform plan -out=tfplan
terraform apply tfplan

# Note: Some data sources may have issues on dev endpoint (timeouts/schema mismatches)
# See "Troubleshooting on Dev Endpoint" section below
```

## What's Tested

| Category | Resources | Data Sources |
|----------|-----------|--------------|
| DNS | TXT, A records | dns_records |
| Delivery | page_rule, cache_settings | page_rules, cache_settings |
| Load Balancing | LB + 2 pools + origins + settings | LB, pools, origins, regions, settings |
| Advanced LB | ALB + health check JSON config | ALB, health reports, history |
| Security | 4 firewall rules + settings | firewall_rules, settings, templates |
| WAF | package + 2 rules + settings | packages, rules, settings, presets |
| DDoS | 2 rules + settings | ddos_rules, settings |
| Rate Limiting | 2 rules + settings | rate_limit_rules, settings |
| Health Checks | HTTP + TCP | health_checks, regions, zones |
| Domain | — | domain, domains |

**Total: 18 resources + 26 data sources**

## Files

- **`main.tf`** — All resources & data sources (506 lines, well-commented)
- **`variables.tf`** — Input variables (domain_name, manage_* gating bools)
- **`terraform.tfvars`** — Defaults (domain = sajad.run.place)
- **`outputs.tf`** — 15 representative outputs (IDs for major resource categories)
- **`provider.tf`** — Provider config
- **`TUTORIAL.md`** — 14 detailed steps with troubleshooting
- **`FEATURES.md`** — Quick reference for all resources & data sources

## Safety

- **Read-only data sources** test API connectivity (no changes).
- **Additive resources** (DNS, page rules, LBs, firewall rules, etc.) are safe to create/destroy.
- **Singleton settings** (cache_settings, firewall_settings, waf_settings, etc.) are **gated behind `manage_*` variables** defaulting to `false` to prevent accidental production changes.
- **URLs scoped to `/__smoke/*`** (doesn't match real traffic).
- **Rules set to `is_enabled=false`** where applicable for safe creation.

## First-Time Users

1. **Read** [TUTORIAL.md](TUTORIAL.md) (14 steps, 10 min read)
2. **Skim** [FEATURES.md](FEATURES.md) for what each resource does
3. **Run** the quick start above

## Troubleshooting on Dev Endpoint

If using `https://api.vergecloud.dev` and see errors like:
- **"DNS records: Mismatch between struct and object type"** — Schema issue with `priority` field
  - Fix: Already patched in provider code, rebuild with `make build`
- **"Firewall templates: data matches more than one schema"** — SDK parsing ambiguity
  - Workaround: Set `query_firewall_templates = false` in `terraform.tfvars`
- **Timeout: context deadline exceeded** — Dev endpoint slow
  - Workaround: Set `query_waf_presets = false`, `query_lb_regions = false` in `terraform.tfvars`
- **"401 Unauthorized"** — Missing/wrong API key
  - Fix: `export VERGECLOUD_API_KEY="your-actual-key"` before plan/apply

**Data source query toggles** in `terraform.tfvars`:
```hcl
query_dns_records        = false  # Set to true only if using prod (fixed in latest)
query_lb_regions         = false  # Set to true only on prod
query_firewall_templates = false  # Set to true only if SDK fixes oneOf parsing
query_waf_presets        = false  # Set to true only on prod
query_domain             = false  # Set to true only on prod
```

See [TUTORIAL.md § 11 Troubleshooting](TUTORIAL.md#step-11-troubleshooting) for more help.

## Advanced Testing

- **Modify a resource**: Change `content = "203.0.113.1"` in the A record, plan/apply
- **Import existing**: Create resource via API/dashboard, then `terraform import`
- **Test acceptance tests**: `TF_ACC=1 VERGECLOUD_API_KEY=... make testacc`

See [TUTORIAL.md § 12 Advanced Testing](TUTORIAL.md#step-12-advanced-testing).

## Next Steps

- **Production Config**: Copy patterns from this smoke test for your real Terraform code
- **Module Development**: Extract reusable components (e.g., firewall rule template modules)
- **CI/CD Integration**: Use `terraform plan` in GitHub Actions on PRs
- **Remote State**: Move from local state to Terraform Cloud or S3 backend

## Docs

- [VergeCloud API Reference](https://docs.vergecloud.com)
- [Terraform Registry: VergeCloud Provider](https://registry.terraform.io/providers/vergecloud/vergecloud)
- [Terraform Plugin Framework Docs](https://developer.hashicorp.com/terraform/plugin/framework)

---

**Provider Version**: ~> 1.0  
**Go SDK**: cdn-go-sdk v1.51.1 (or dev via `CDN_GO_SDK_PATH` env var)  
**Tested Domain**: sajad.run.place  
**Last Updated**: 2025-11-09 (Priority field added to DNS records)
