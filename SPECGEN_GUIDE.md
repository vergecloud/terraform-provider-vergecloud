# VergeCloud Terraform Provider: Auto-Sync Strategy Guide

## Overview

`tools/specgen` is an automated synchronization mechanism that ensures the Terraform provider surface stays in sync with new SDK features as they're released. It reads the OpenAPI document shipped with `github.com/vergecloud/cdn-go-sdk`, compares it against `provider_spec.yaml`, and either audits coverage (`check`) or generates boilerplate code (`scaffold`).

**Key principle:** The categorization is **NOT invented** — it mirrors the SDK's own tag hierarchy from OpenAPI, so one new tag = one new service package automatically.

---

## How It Works

### 1. **Data Flow**

```
go.mod (pins cdn-go-sdk v1.51.1)
    ↓
go list -m -f {{.Dir}} (resolves SDK dir on disk)
    ↓
api/openapi.yaml (read operations + tags)
    ↓
operationsByTag() → map[string][]Operation
    ↓
provider_spec.yaml (compare coverage)
    ↓
--check: audit gaps | --scaffold: generate stubs
```

### 2. **The Spec Contract**

`provider_spec.yaml` is the source of truth for **every** Terraform type and operation. Structure:

```yaml
sdk_version: v1.51.1  # Must match go.mod; `make check` fails otherwise
services:
  - tag: "Firewall"                     # OpenAPI tag, verbatim
    package: security                   # internal/service/security → all types live here
    types:                              # Covered operations
      - name: vergecloud_firewall_rule
        kind: resource                  # resource | data-source
        operations: [firewall.rules.store, firewall.rules.show, ...]
      - name: vergecloud_firewall_rules
        kind: data-source
        operations: [firewall.rules.index]
    ignored:                            # Deliberately NOT exposed to Terraform
      - operation: firewall.reprioritize
        reason: "imperative action, not declarative state"
```

**Ignore categories:**
- `imperative action` — ordered state (`prioritize`, `clone`, `import`, `export`)
- `reporting endpoint` — read-only analytics (`reports.*`, `*.download`, `*.csv`)
- `domain registration` — requires plan selection, handled outside Terraform
- `not implemented yet` — intentional placeholder for future types

### 3. **Inference Rules (CRUD → Terraform Type)**

Given operations grouped by **noun** (e.g., `waf.rules.*`), the tool infers the Terraform type:

| Operations present | Inferred type | Example |
|---|---|---|
| `store` + `show` + `update` + `destroy` | **resource** + **data-source** (singular) | `vergecloud_firewall_rule` (resource) + `vergecloud_firewall_rule` (data-source) |
| Also has `index` | + **data-source** (plural) | + `vergecloud_firewall_rules` |
| `show`/`index` + `update` (no store/destroy) | **singleton settings resource** | `vergecloud_firewall_settings` (resource, read+update only) |
| `index` only | **data-source** (plural) | `vergecloud_waf_packages` |
| `show` only | **data-source** (singular) | `vergecloud_domain` |
| `<custom action>` | **unmapped** → reported for manual modeling | `reprioritize`, `health_check.reports` |

### 4. **What Gets Generated**

`specgen scaffold` produces:

```
internal/service/<package>/
  ├── <resource>_resource.go           # CRUD boilerplate: Create/Read/Update/Delete + Import
  └── <resource>_data_source.go        # Read-only boilerplate

examples/
  ├── resources/<type_name>/
  │   ├── resource.tf                  # Quick example
  │   └── import.sh                    # Import docs
  └── data-sources/<type_name>/
      └── data-source.tf
```

**Template features** (matching existing code):
- Typed scalars (`types.String`, `types.Int64`, `types.Bool`)
- JSON strings for nested objects (e.g., `SecurityFilter types.String` holding JSON)
- SDK error handling via `client.SDKError(err, httpResp)`
- 404 → `RemoveResource(ctx)` automatically
- Domain-scoped import format: `terraform import vergecloud_waf_rule.example example.com:id`
- `TODO(specgen):` markers for hand-written logic (flatten/map functions, attribute schemas)

---

## Using specgen

### Command: `make spec-check`

Audits coverage without writing any files:

```bash
make spec-check
```

Output: either ✅ "every SDK operation is covered or ignored" or reports **gaps**:

```
gap: waf.rules.reprioritize [POST ...] uncovered under tag "WAF" (package "waf")
gap: reports.domain_logs.index [GET ...] uncovered under tag "Reports" (package "null")
...
spec-check: 15 uncovered operation(s); run `make spec-scaffold` to generate stubs
```

**Exit code:** 0 (OK) or 1 (gaps found). CI can fail on exit code 1.

### Command: `make spec-scaffold`

Generates stubs for every uncovered operation, then prints manual follow-up steps:

```bash
make spec-scaffold
```

Output:

```
wrote   internal/service/waf/custom_action_resource.go
wrote   examples/resources/vergecloud_custom_action/resource.tf
exists  internal/service/waf/custom_action_resource.go  # (already exists, skipped)

# Append to provider_spec.yaml under the matching service:
# tag: "WAF"
  - name: vergecloud_custom_action
    kind: resource
    operations: [waf.custom_action.store, waf.custom_action.show, waf.custom_action.destroy]

# Register in internal/provider/provider.go:
    waf.CustomActionResource,
    waf.CustomActionDataSource,

# Operations that did not fit a CRUD shape; model by hand:
# waf.reprioritize [POST ...]
# waf.packages.clone [POST ...]
```

**Exit code:** 0 (all mapped) or 1 (unmapped operations remain).

### Command: `make spec-list`

Lists all operations from the SDK grouped by tag (useful for discovery):

```bash
make spec-list
```

---

## Workflow: Adding a New Feature from the SDK

### Scenario: SDK v1.52.0 adds `waf.advanced_settings` operations

**Step 1: Bump the SDK**

```bash
go get -u github.com/vergecloud/cdn-go-sdk
go mod tidy
```

**Step 2: Run the check**

```bash
make spec-check
```

Output:

```
gap: waf.advanced_settings.index [GET ...] uncovered under tag "WAF" (package "waf")
gap: waf.advanced_settings.update [PATCH ...] uncovered under tag "WAF" (package "waf")
spec-check: 2 uncovered operation(s); run `make spec-scaffold` to generate stubs
```

**Step 3: Scaffold**

```bash
make spec-scaffold
```

Generates:

```
internal/service/waf/advanced_settings_resource.go  # singleton settings resource
internal/service/waf/advanced_settings_data_source.go

# Append to provider_spec.yaml:
  - name: vergecloud_waf_advanced_settings
    kind: resource
    operations: [waf.advanced_settings.index, waf.advanced_settings.update]
  - name: vergecloud_waf_advanced_settings
    kind: data-source
    operations: [waf.advanced_settings.index]
```

**Step 4: Manual steps** (takes 5–10 minutes per resource)

1. Copy the `# Append to provider_spec.yaml` block into your spec file.
2. Edit `internal/service/waf/advanced_settings_resource.go`:
   - Fill in the schema attributes (remove TODOs).
   - Implement `flatten*` function to map SDK model → Terraform model.
   - Adjust imports if needed.
3. Register the resource + data source in `internal/provider/provider.go`:
   - Add to the `Resources()` and `DataSources()` slices.
4. Run `make fmt`, `make vet`, `make test`.
5. Run `make docs` to regenerate documentation.

**Step 5: Commit**

```bash
git add provider_spec.yaml internal/service/waf/advanced_settings*.go examples/
git commit -m "feat: add vergecloud_waf_advanced_settings resource

- Mirrors SDK waf.advanced_settings.* operations (index, update)
- Singleton settings resource: read + update only, no create/delete
- Scaffolded from tools/specgen; attributes hand-tuned from SDK model"
```

---

## Testing & Development

### Local Development Workflow

**1. Set up a test domain**

```bash
export VERGECLOUD_ENDPOINT="https://api.vergecloud.com"
export VERGECLOUD_API_KEY="yk_..."

cd examples/api-smoke
terraform init -input=false
terraform plan -input=false
```

**2. Develop a new resource**

```bash
# Run specgen to scaffold
make spec-scaffold

# Edit internal/service/<pkg>/<resource>_resource.go
# - Fill schema attributes
# - Implement flatten* function
# - Test attribute mapping

# Build and test locally
make build
make test

# Test with Terraform
terraform plan -input=false
terraform apply -input=false
```

**3. Verify schema correctness**

Schemas must:
- Match the API model fields (check the SDK's `model_*.go`)
- Be named as they appear in JSON (e.g., `cache_max_size`)
- Have `Computed: true` if the API sets them (e.g., `ID`, `CreatedAt`)
- Use plan modifiers:
  - `RequiresReplace()` for immutable fields (domain_name, type)
  - `UseStateForUnknown()` for computed fields

**4. Test edge cases**

```go
// In <resource>_test.go or acceptance tests:
// - Create a resource
// - Read it back
// - Update fields
// - Delete it
// - Import by ID
// - Try invalid input (should error, not panic)
```

### What to Know About Each Layer

| Layer | What it does | Key files | How to extend |
|---|---|---|---|
| **Spec** | Contract: every SDK op → Terraform type or ignored | `provider_spec.yaml` | Edit YAML; run `make spec-check` |
| **Inference** | CRUD rules: operations → resource vs data-source | `tools/specgen/infer.go` | Add cases to `inferCandidates()` |
| **Templates** | Boilerplate code generator | `tools/specgen/templates.go` | Edit resource/datasource/example templates |
| **Service pkg** | Hand-written logic: flatten, schema details, CRUD | `internal/service/<pkg>/*` | Implement after scaffold |
| **Provider** | Registration: type name → factory | `internal/provider/provider.go` | Add factories to `Resources()`/`DataSources()` |
| **Client** | SDK wrapper: auth, error handling, path building | `internal/client/client.go`, `internal/client/sdk.go` | Add SDK service helpers if needed |

### Build & Test Cycle

```bash
# Format code
make fmt

# Lint
make lint

# Unit tests
make test

# Acceptance tests (requires API credentials)
make testacc

# Regenerate docs (IMPORTANT after schema changes!)
make docs

# Full audit
make check  # Runs fmt, vet, test, spec-check
```

---

## CI/CD Integration

### GitHub Actions (Recommended)

Add to `.github/workflows/test.yml`:

```yaml
- name: Check spec coverage
  run: make spec-check

- name: Build provider
  run: make build

- name: Run tests
  run: make test
```

Add to `.github/workflows/bump-sdk.yml` (or create new):

```yaml
name: Bump SDK Version

on:
  schedule:
    - cron: '0 2 * * MON'  # Weekly Monday bump
  workflow_dispatch:

jobs:
  bump:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v4
        with:
          go-version: 1.22
      
      - name: Bump SDK
        run: go get -u github.com/vergecloud/cdn-go-sdk && go mod tidy
      
      - name: Check spec coverage
        run: make spec-check
        # Fails if new operations exist but aren't covered
      
      - name: Create PR with changes
        uses: peter-evans/create-pull-request@v5
        with:
          title: "chore: bump cdn-go-sdk to latest"
          body: "Auto-generated SDK bump. Run `make spec-scaffold` to add new types."
```

### Makefile Targets

```makefile
.PHONY: spec-check spec-scaffold spec-list check

spec-check:
	go run ./tools/specgen check

spec-scaffold:
	go run ./tools/specgen scaffold

spec-list:
	go run ./tools/specgen check --verbose 2>&1 | grep -E "^(###|   )" || true

check: fmt vet test spec-check
	@echo "✅ All checks passed"
```

---

## Key Insights

### Why This Strategy Works

1. **Minimal manual effort:** Only the logic unique to Terraform needs hand-writing; boilerplate is auto-generated.
2. **Never silent failures:** Every SDK operation is either covered, explicitly ignored with a reason, or flagged by CI.
3. **Categorization mirrors the SDK:** New tags automatically become new packages. No naming decisions.
4. **Version-pinned sync:** `go.mod` pins the SDK version; `tools/specgen` always reads the exact spec that matches.
5. **Human-readable contract:** `provider_spec.yaml` is YAML, not code; product managers or docs can read it.

### Common Patterns

**Singleton settings (no create/delete):**
```yaml
operations: [firewall.settings.index, firewall.settings.update]
```
Infers:
- 1 resource (read+update only)
- 1 data-source

**List + detail endpoints:**
```yaml
operations: [firewall.rules.index, firewall.rules.show]
```
Infers:
- 1 data-source for `index` (plural)
- 1 data-source for `show` (singular)
- NO resource (read-only catalog)

**Full CRUD:**
```yaml
operations: [firewall.rules.store, firewall.rules.show, firewall.rules.update, firewall.rules.destroy]
```
Infers:
- 1 resource (CRUD)
- 1 data-source for `show` (singular)
- 1 data-source for `index` (plural, if present)

---

## Troubleshooting

| Problem | Solution |
|---|---|
| `spec-check` reports gaps after SDK bump | Run `make spec-scaffold` to generate stubs, then manually fill in schemas. |
| Generated code doesn't compile | Check the TODO comments; implement `flatten*` functions and schema attributes. |
| `go build ./...` fails on new types | Ensure `internal/provider/provider.go` registers them in `Resources()`/`DataSources()`. |
| Attribute name mismatch | Compare SDK model JSON tags (`json:"cache_max_size"`) with TF schema name (`cache_max_size`). |
| 404 handling doesn't work | Ensure read path uses `client.IsNotFoundError()` and calls `resp.State.RemoveResource(ctx)`. |

---

## Next Steps

1. **Lock this in:** Commit `provider_spec.yaml`, `tools/specgen/`, and the updated `Makefile` targets.
2. **Test the workflow:** Bump `cdn-go-sdk` in `go.mod` to a test version, run `make spec-check` and `make spec-scaffold`, verify the outputs.
3. **Add CI checks:** Integrate `make spec-check` into GitHub Actions to fail PRs with uncovered operations.
4. **Document for the team:** Share this guide; new contributors just need to run `make spec-scaffold` and fill in schemas.

---

## Example: From SDK Operation to Live Terraform Type

**SDK defines:** `waf.advanced_rules.store`, `waf.advanced_rules.show`, `waf.advanced_rules.update`, `waf.advanced_rules.destroy`

**Step 1: specgen detects gap**
```
make spec-check
gap: waf.advanced_rules.store [POST ...] uncovered
```

**Step 2: specgen infers and scaffolds**
```
make spec-scaffold
wrote internal/service/waf/advanced_rule_resource.go
wrote internal/service/waf/advanced_rule_data_source.go
wrote examples/resources/vergecloud_waf_advanced_rule/resource.tf
```

**Step 3: Manually complete**
```go
// internal/service/waf/advanced_rule_resource.go
func (r *advancedRuleResource) Schema(...) {
    resp.Schema.Attributes = map[string]schema.Attribute{
        "id": ...,
        "domain_name": ...,
        "action": schema.StringAttribute{ Required: true, ... },  // ← fill in
        "filter": schema.StringAttribute{ Required: true, ... },  // ← fill in
        // ... etc
    }
}

func flattenAdvancedRule(src *cdn.WAFAdvancedRule, data *advancedRuleModel) {
    data.ID = types.StringValue(src.GetId())
    data.Action = types.StringValue(src.GetAction())
    data.Filter = tfhelper.JSONStringOrNull(src.GetFilter())
    // ... map all fields
}
```

**Step 4: Register in provider**
```go
// internal/provider/provider.go
func (p *VergeCloudProvider) Resources(...) []func() resource.Resource {
    return []func() resource.Resource{
        ...
        waf.AdvancedRuleResource,  // ← add
        ...
    }
}
```

**Step 5: Test**
```bash
terraform apply
# Creates a vergecloud_waf_advanced_rule in your account
```

Done. The new type is live and fully integrated.
