# VergeCloud Terraform Provider — Complete Smoke Test Tutorial

This tutorial guides you through testing the **complete VergeCloud Terraform provider** using the smoke-test configuration, domain `sajad.run.place`, and your VergeCloud API key.

**Scope:** 18 resources + 26 data sources across 8 service categories (DNS, delivery, load balancing, advanced LB, security, WAF, traffic, domain).

---

## Prerequisites

1. **VergeCloud Account**: You have a live VergeCloud account with API access.
2. **Domain Registered**: The domain `sajad.run.place` (or your chosen domain) is added to your VergeCloud account.
3. **API Credentials**:
   - `VERGECLOUD_API_KEY`: Your VergeCloud API key.
   - `VERGECLOUD_ENDPOINT`: Usually `https://api.vergecloud.com` (defaults to this if unset).
4. **Terraform CLI**: Installed locally (tested with Terraform ≥ 1.0).
5. **Go Toolchain**: Available for building the provider locally.
6. **make**: Available (macOS: `xcode-select --install`; Linux: `sudo apt install build-essential`).

---

## Step 1: Build the Provider Locally

### 1a. Standard Build (v1.51.1 SDK)
```bash
cd /Users/sajad/Documents/vergecloud/terraform-provider-vergecloud
make build
```

Expected output:
```
go build -o terraform-provider-vergecloud .
BUILD_OK
```

The binary is now at `./terraform-provider-vergecloud`.

### 1b. Build with Development SDK (Optional)
If testing a newer/development version of `cdn-go-sdk`:

```bash
cd /Users/sajad/Documents/vergecloud/terraform-provider-vergecloud

# Option 1: Use local cloned SDK
export CDN_GO_SDK_PATH="/path/to/local/cdn-go-sdk"
go mod edit -replace github.com/vergecloud/cdn-go-sdk=$CDN_GO_SDK_PATH
go mod tidy

# Option 2: Use git branch/tag from GitHub
go get github.com/vergecloud/cdn-go-sdk@main  # or @v1.52.0-dev
go mod tidy

# Build with the new SDK
make build
```

**Verify SDK version in binary:**
```bash
grep cdn-go-sdk go.mod
```

---

## Step 2: Set Up Local Development Overrides (Dev Override Method)

This allows Terraform to use your locally-built provider instead of downloading from the registry.

### 2a. Create a temporary `.terraformrc`

Create a file at `$HOME/.terraformrc` (or set `TF_CLI_CONFIG_FILE` to a temp path):

```hcl
dev_overrides {
  "vergecloud/vergecloud" = "/Users/sajad/Documents/vergecloud/terraform-provider-vergecloud"
}

# Disable remote state for local testing
disable_checkpoint = true
```

**On Linux/macOS:**
```bash
mkdir -p ~/.terraform.d
cat > ~/.terraform.d/dev-overrides.tfrc <<'EOF'
dev_overrides {
  "vergecloud/vergecloud" = "/Users/sajad/Documents/vergecloud/terraform-provider-vergecloud"
}
disable_checkpoint = true
EOF

export TF_CLI_CONFIG_FILE=$HOME/.terraform.d/dev-overrides.tfrc
```

### 2b. Verify the Override Works

Navigate to the example directory and run:

```bash
cd examples/api-smoke
terraform providers
```

Expected output:
```
Providers required by configuration:
.
└── provider[registry.terraform.io/vergecloud/vergecloud] ... dev
```

The `dev` indicator confirms the local override is active.

---

## Step 3: Configure Credentials

Export your VergeCloud API key as an environment variable:

```bash
export VERGECLOUD_API_KEY="your-actual-api-key-here"
export VERGECLOUD_ENDPOINT="https://api.vergecloud.com"  # or your custom endpoint
```

**Verify:**
```bash
echo $VERGECLOUD_API_KEY  # Should print your key (or nothing if not set)
```

---

## Step 4: Validate the Terraform Configuration

Check that the smoke-test HCL is syntactically valid and all resource/data-source types are recognized:

```bash
cd examples/api-smoke
terraform validate
```

Expected output:
```
Success! The configuration is valid, but there were some warnings as mentioned above.

Warnings:
  on <input> line 0:
   (and 1 more similar warning elsewhere)

  # The developer has overridden the provider source

Warning: Provider development overrides are in effect...
```

⚠️ The "development overrides" warning is expected and harmless. **No errors** = success.

---

## Step 5: Plan (Dry Run)

Preview what Terraform will create/modify/destroy **without actually applying**:

```bash
cd examples/api-smoke
terraform plan -out=tfplan
```

Expected output:
- Line count: ~100–200 lines (depends on existing state).
- **Key lines to look for:**
  ```
  # vergecloud_dns_record.smoke_txt will be created
  # vergecloud_page_rule.smoke will be created
  # vergecloud_load_balancer.smoke_failover will be created
  # vergecloud_advanced_load_balancer.smoke_active_active will be created
  # vergecloud_firewall_rule.smoke_allow will be created
  # vergecloud_waf_package.smoke will be created
  # vergecloud_health_check.smoke_http will be created
  # vergecloud_ddos_rule.smoke_block_sources will be created
  # vergecloud_rate_limit_rule.smoke_api_limit will be created
  + 26 data sources (read-only, no changes)
  ```
- **Summary line:**
  ```
  Plan: 18 to add, 0 to change, 0 to destroy.
  ```

✅ **No errors** in the plan? Move to Step 6.

---

## Step 6: Apply — Create Resources (Live Test)

⚠️ **WARNING**: This **WILL modify your live VergeCloud domain** `sajad.run.place`. Resources created include:
- 2 DNS records (TXT, A) on smoke subdomains
- 1 page rule for `/__smoke/*` path
- 1 load balancer + 2 pools + origins
- 1 advanced load balancer
- Firewall and WAF rules (scoped to `/__smoke/*`, minimal impact)
- Health checks, rate-limit rules, DDoS rules

**These are designed to be safe** (e.g., traffic rules scoped to non-existent `/__smoke/*` path, is_enabled=false for high-risk rules), but **test on a non-production domain first if unsure**.

Apply the plan:

```bash
cd examples/api-smoke
terraform apply tfplan
```

Confirm by typing `yes` at the prompt.

Expected output:
```
Apply complete! Resources: 18 added, 0 changed, 0 destroyed.

Outputs:

dns_txt_record_id = "..."
dns_a_record_id = "..."
load_balancer_id = "..."
advanced_load_balancer_id = "..."
firewall_rule_allow_id = "..."
waf_package_id = "..."
... (15 total outputs)
```

✅ **Apply succeeded?** Terraform state is now saved locally.

---

## Step 7: Inspect Outputs

View all created resource IDs and details:

```bash
cd examples/api-smoke
terraform output
```

Example:
```
advanced_load_balancer_id = "alb-12345"
ddos_rule_id = "ddos-rule-67890"
dns_a_record_fqdn = "smoke.sajad.run.place"
dns_txt_record_id = "txt-record-11111"
... (15 outputs total)
```

**Use these IDs** to verify resources exist in the VergeCloud dashboard or API.

---

## Step 8: Data Source Verification

The smoke-test configuration queries all 26 data sources. Inspect what data Terraform fetched:

```bash
cd examples/api-smoke
terraform state show 'data.vergecloud_dns_records.all'
```

Example output:
```
# data.vergecloud_dns_records.all:
data "vergecloud_dns_records" "all" {
    domain_name = "sajad.run.place"
    records = [
        {
            content = "ns1.vergecloud.com",
            id      = "...",
            name    = "@",
            type    = "NS",
            ...
        },
        ...
    ]
}
```

Verify similar output for other data sources:
```bash
terraform state show 'data.vergecloud_page_rules.all'
terraform state show 'data.vergecloud_load_balancers.all'
terraform state show 'data.vergecloud_firewall_rules.all'
terraform state show 'data.vergecloud_waf_packages.all'
terraform state show 'data.vergecloud_health_checks.all'
terraform state show 'data.vergecloud_ddos_rules.all'
terraform state show 'data.vergecloud_rate_limit_rules.all'
terraform state show 'data.vergecloud_advanced_load_balancers.all'
terraform state show 'data.vergecloud_firewall_templates.all'
```

✅ **Each data source returns results** = VergeCloud API connection works.

---

## Step 9: Enable Singleton Settings (Optional — Use with Care)

Some resources modify **domain-wide settings** and are gated behind variables to prevent accidental production changes:

- `manage_load_balancer_settings`
- `manage_firewall_settings`
- `manage_waf_settings`
- `manage_rate_limit_settings`
- `manage_ddos_settings`

To test one (e.g., WAF settings), update `terraform.tfvars`:

```hcl
manage_waf_settings = true
```

Then re-plan and apply:

```bash
terraform plan -out=tfplan2
terraform apply tfplan2
```

⚠️ **This PATCHES your domain's WAF settings.** Verify in the VergeCloud dashboard that the change took effect.

To disable, set back to `false` and apply again:

```hcl
manage_waf_settings = false
```

---

## Step 10: Destroy (Clean Up)

Remove all test resources:

```bash
cd examples/api-smoke
terraform destroy
```

Confirm by typing `yes`.

Expected output:
```
Destroy complete! Resources: 18 destroyed.
```

✅ All smoke-test resources removed from `sajad.run.place`.

---

## Step 11: Troubleshooting

### 11a. **Validate Fails with "Provider not found"**

**Symptom:**
```
Error: Failed to query available provider packages...
No providers found in registry
```

**Fix:**
- Verify `TF_CLI_CONFIG_FILE` or `~/.terraformrc` contains the `dev_overrides` block.
- Re-run `terraform providers` to confirm `dev` indicator.
- Rebuild the provider: `cd /path/to/repo && make build`.

### 11b. **Plan Fails with "API authentication error"**

**Symptom:**
```
Error: Provider Error: Invalid API key or endpoint
```

**Fix:**
- Verify `VERGECLOUD_API_KEY` is exported: `echo $VERGECLOUD_API_KEY`.
- Verify `VERGECLOUD_ENDPOINT` is correct (default: `https://api.vergecloud.com`).
- Test API connectivity: `curl -H "X-API-Key: $VERGECLOUD_API_KEY" https://api.vergecloud.com/cdn/v1/domains`.

### 11c. **Apply Fails with "Domain not found"**

**Symptom:**
```
Error: 404 Not Found: Domain 'sajad.run.place' does not exist
```

**Fix:**
- Verify domain is added to your VergeCloud account (check dashboard).
- Edit `terraform.tfvars`: change `domain_name` to an existing domain.
- Re-run `terraform plan` and `terraform apply`.

### 11d. **DNS Record Creation Fails with "Invalid CNAME"**

**Symptom:**
```
Error: DNS record conflicts with existing CNAME
```

**Fix:**
- Another record type already exists at that subdomain (e.g., CNAME conflicts with A).
- Edit the smoke DNS record names in `main.tf`:
  ```hcl
  resource "vergecloud_dns_record" "smoke_txt" {
    name = "_vergecloud-smoke2"  # Change to a free subdomain
  }
  ```
- Run `terraform plan` and `terraform apply` again.

### 11e. **Firewall Rule Creation Fails with "Invalid Filter Expression"**

**Symptom:**
```
Error: Invalid filter expression: unknown field 'xxx'
```

**Fix:**
- The filter expression uses invalid VergeCloud field names.
- Valid fields: `cf.threat_score`, `cf.bot_score`, `ip.src`, `http.request.uri.query`, etc.
- Edit `main.tf` firewall rule expressions to use documented field names (see [VergeCloud API docs](https://docs.vergecloud.com)).

### 11f. **WAF Package Creation Fails with "Provider not supported"**

**Symptom:**
```
Error: WAF provider 'acme-waf' is not available for your account
```

**Fix:**
- The WAF provider used in `main.tf` is not enabled on your account.
- Check available WAF providers via data source:
  ```bash
  terraform state show 'data.vergecloud_waf_presets.all'
  ```
- Edit the resource to use an available provider:
  ```hcl
  resource "vergecloud_waf_package" "smoke" {
    waf_provider = "vergecloud"  # Use a supported provider
  }
  ```
- Re-run `terraform plan` and `terraform apply`.

---

## Step 12: Advanced Testing

### 12a. **Test Resource Update (Modify an Existing Resource)**

Update a DNS record:

```bash
# In examples/api-smoke/main.tf, change:
resource "vergecloud_dns_record" "smoke_a" {
  ...
  content = "203.0.113.1"  # Changed from 192.0.2.10
}

# Plan and apply:
terraform plan
terraform apply
```

Expected: Terraform updates the DNS record; VergeCloud API accepts the change.

### 12b. **Test Resource Deletion (Refresh & Remove)**

Delete the A record from state without deleting it from VergeCloud:

```bash
terraform state rm 'vergecloud_dns_record.smoke_a'
terraform plan
```

Expected: Terraform shows the resource as "to be added" (out of sync).

Re-import it:

```bash
terraform import vergecloud_dns_record.smoke_a 'sajad.run.place:record-id-here'
terraform plan
```

Expected: State synchronized; no changes.

### 12c. **Test Import (Adopt Existing Resources)**

Create a resource outside Terraform (via VergeCloud dashboard or API), then import it:

```bash
# Suppose you created a page rule manually with ID 'rule-999'
terraform import vergecloud_page_rule.manual 'sajad.run.place:rule-999'

# Add to main.tf:
resource "vergecloud_page_rule" "manual" {
  domain_name = var.domain_name
  # ... (attributes filled in by import)
}

terraform plan
```

Expected: State synchronized; no changes.

---

## Step 13: Run Full Provider Test Suite

Test all provider code (unit tests):

```bash
cd /Users/sajad/Documents/vergecloud/terraform-provider-vergecloud
make test
```

Expected output:
```
ok  	github.com/vergecloud/terraform-provider-vergecloud/internal/service/delivery	1.211s	coverage: 0.0% of statements
PASS
```

**Note:** Acceptance tests (`make testacc`) require `TF_ACC=1 VERGECLOUD_API_KEY=... make testacc` and may hit rate limits.

---

## Step 14: Test Provider Linting & Docs

Ensure code quality:

```bash
cd /Users/sajad/Documents/vergecloud/terraform-provider-vergecloud
make fmt       # Format all .go files
make lint      # Run golangci-lint
make docs      # Regenerate documentation
```

Expected: No errors, docs updated in `docs/` directory.

---

## Summary: Resource Coverage

The smoke test exercises **all 18 resources** across **8 service categories**:

| Category | Resources Tested |
|----------|-------------------|
| **DNS** | TXT record, A record |
| **Delivery** | Page rule, cache settings (gated) |
| **Load Balancing** | Load balancer, 2 pools, origins, settings (gated) |
| **Advanced LB** | Advanced load balancer, health check (JSON config) |
| **Security** | 4 firewall rules (allow/deny/challenge/bypass), settings (gated) |
| **WAF** | 2 rules, 1 package, settings (gated) |
| **Traffic** | 2 rate-limit rules, settings (gated); 2 DDoS rules, settings (gated); 2 health checks |
| **Domain** | Domain lookup (read-only) |

**Plus 26 data sources** (read-only) confirming VergeCloud API connectivity.

---

## Next Steps

1. **Integrate into CI/CD**: Use `terraform plan -lock=false` in GitHub Actions to validate changes on every PR.
2. **Module Development**: Extract reusable components (e.g., firewall rules, health checks) into modules.
3. **State Management**: Move from local state to remote backend (Terraform Cloud, S3, etc.).
4. **Policy Enforcement**: Use Terraform Cloud or Sentinel policies to enforce compliance.

---

## Reference: Provider Features

- **Terraform Plugin Framework Protocol**: 6
- **Go SDK Version**: github.com/vergecloud/cdn-go-sdk v1.51.1
- **Provider Version**: ~> 1.0
- **Tested Domain**: `sajad.run.place`

---

## Questions or Issues?

- **VergeCloud Docs**: https://docs.vergecloud.com
- **Terraform Registry**: https://registry.terraform.io/providers/vergecloud/vergecloud
- **Repository**: https://github.com/vergecloud/terraform-provider-vergecloud
