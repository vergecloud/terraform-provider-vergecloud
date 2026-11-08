# VergeCloud Terraform Provider Smoke Test

**Complete test suite for the VergeCloud Terraform provider** covering all 18 resources + 26 data sources across 8 service categories.

Domain: `sajad.run.place` (change in `terraform.tfvars` if needed).

## Quick Start (3 minutes)

```bash
# 1. Build provider
cd /Users/sajad/Documents/vergecloud/terraform-provider-vergecloud
make build

# 2. Enable dev override
export TF_CLI_CONFIG_FILE=$HOME/.terraform.d/dev-overrides.tfrc
cat > $TF_CLI_CONFIG_FILE <<'EOF'
dev_overrides {
  "vergecloud/vergecloud" = "/Users/sajad/Documents/vergecloud/terraform-provider-vergecloud"
}
disable_checkpoint = true
EOF

# 3. Set credentials
export VERGECLOUD_API_KEY="your-api-key"
export VERGECLOUD_ENDPOINT="https://api.vergecloud.com"

# 4. Validate config
cd examples/api-smoke
terraform validate

# 5. Plan
terraform plan -out=tfplan

# 6. Apply (creates 18 resources on sajad.run.place)
terraform apply tfplan

# 7. View outputs
terraform output

# 8. Clean up
terraform destroy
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

## Troubleshooting

See [TUTORIAL.md § 11 Troubleshooting](TUTORIAL.md#step-11-troubleshooting) for:
- "Provider not found" → dev override setup
- "API auth error" → credential check
- "Domain not found" → verify domain exists
- "DNS conflict" → rename smoke subdomains
- And more...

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
**Go SDK**: cdn-go-sdk v1.51.1  
**Tested Domain**: sajad.run.place
