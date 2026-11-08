# Quick Start: Using specgen

## The Three Commands

### 1. `make spec-check` — Audit Coverage

Runs on every commit. Fails if any SDK operation is uncovered and not explicitly ignored.

```bash
make spec-check
# Output: "spec-check: every SDK operation is covered or ignored" ✅
# Or: "spec-check: 3 uncovered operation(s); run `make spec-scaffold`" ❌
```

**Exit code:** 0 (OK), 1 (gaps found).

### 2. `make spec-scaffold` — Generate Stubs

Creates resource, data-source, and example files for every uncovered operation. Prints follow-up instructions.

```bash
make spec-scaffold
# Output:
# wrote internal/service/waf/new_rule_resource.go
# wrote examples/resources/vergecloud_waf_new_rule/resource.tf
#
# # Append to provider_spec.yaml:
#   - name: vergecloud_waf_new_rule
#     kind: resource
#     operations: [waf.new_rule.store, waf.new_rule.show, waf.new_rule.update, waf.new_rule.destroy]
#
# # Register in internal/provider/provider.go:
#     waf.NewRuleResource,
#     waf.NewRuleDataSource,
```

**Exit code:** 0 (all mapped), 1 (unmapped operations remain).

### 3. `make spec-list` — Discover Operations

Lists all SDK operations grouped by tag. Use for discovery.

```bash
make spec-list
# Output:
# ### Firewall (8 operations)
#    firewall.rules.store                             [POST] /domains/{domain}/firewall/rules
#    firewall.rules.show                              [GET] /domains/{domain}/firewall/rules/{id}
#    firewall.rules.update                            [PATCH] /domains/{domain}/firewall/rules/{id}
#    firewall.rules.destroy                           [DELETE] /domains/{domain}/firewall/rules/{id}
#    firewall.rules.index                             [GET] /domains/{domain}/firewall/rules
#    firewall.settings.show                           [GET] /domains/{domain}/firewall/settings
#    firewall.settings.update                         [PATCH] /domains/{domain}/firewall/settings
#    firewall.templates.index                         [GET] /domains/{domain}/firewall/templates
```

---

## Common Workflows

### Scenario 1: SDK Bumped, New Operations Exist

```bash
# Bump the SDK
go get -u github.com/vergecloud/cdn-go-sdk && go mod tidy

# Check what's new
make spec-check
# Output: "gap: waf.rules.clone [POST ...]" etc.

# Scaffold the new types
make spec-scaffold

# Follow the printed instructions:
# 1. Append YAML to provider_spec.yaml
# 2. Register types in internal/provider/provider.go
# 3. Edit generated files to fill in schemas
# 4. Run make fmt test spec-check
# 5. Commit
```

### Scenario 2: Developing a New Resource Locally

```bash
# Generate the skeleton
make spec-scaffold

# Fill in the schema
vim internal/service/waf/new_rule_resource.go
# - Edit Schema() to declare attributes
# - Implement flattenNewRule() to map SDK → Terraform

# Register it
vim internal/provider/provider.go
# - Add waf.NewRuleResource to Resources()

# Test
make test
terraform apply

# Commit
git add provider_spec.yaml internal/service/waf/new_rule* examples/
git commit -m "feat: add vergecloud_waf_new_rule resource"
```

### Scenario 3: An Operation Doesn't Fit CRUD

```bash
make spec-scaffold
# Output: "# Operations that did not fit a CRUD shape; model by hand:"
# # waf.rules.clone [POST ...]
# # waf.rules.reprioritize [POST ...]

# 1. Decide: Should this be a resource action, or ignored?
# 2. Edit provider_spec.yaml to add it to the ignored list:
#    - operation: waf.rules.clone
#      reason: "imperative action, not declarative state"
# 3. Commit the decision
```

---

## Key Concepts (TL;DR)

| Concept | Meaning |
|---|---|
| **Spec** | `provider_spec.yaml` — declares every Terraform type + operation |
| **Check** | Audit: every SDK op covered or ignored? |
| **Scaffold** | Generate: stubs for uncovered ops in the correct package |
| **Infer** | CRUD rule: operations → resource vs data-source |
| **Ignore** | Operations not exposed to Terraform + reason why |

---

## File Locations

```
provider_spec.yaml                    ← Contract: edit to declare new types
tools/specgen/                        ← Toolchain (don't edit unless extending)
internal/service/<pkg>/               ← Generated resources + data sources
examples/resources/                   ← Generated examples
SPECGEN_GUIDE.md                      ← Complete reference (500 lines)
SPECGEN_IMPROVEMENTS.md               ← Architecture + development guide (450 lines)
```

---

## Troubleshooting

| Problem | Fix |
|---|---|
| `make spec-check` reports gaps | Run `make spec-scaffold` to generate stubs |
| Generated code doesn't compile | Implement TODO comments (flatten function, schema) |
| Resource not showing up in Terraform | Register in `internal/provider/provider.go` |
| `provider_spec.yaml` syntax error | Use YAML validator online or `go run ./tools/specgen check` (prints error) |

---

## What Gets Generated

**Resource template** (200 lines):
- Metadata, Schema, Configure
- Create, Read, Update, Delete, Import
- All boilerplate for CRUD lifecycle
- `TODO(specgen):` markers for custom logic

**Data-source template** (100 lines):
- Metadata, Schema, Configure, Read
- Boilerplate for read-only access
- Stores raw JSON response

**Examples** (2 files per resource):
- `resource.tf` — copy-paste usage
- `import.sh` — import instructions

---

## Next: Deeper Dive

See:
- **SPECGEN_GUIDE.md** — complete workflow, CI/CD, testing, best practices
- **SPECGEN_IMPROVEMENTS.md** — architecture, extension points, pitfalls

---

## One-Liner Reference

```bash
make spec-list                    # Discover operations
make spec-check                   # Audit coverage
make spec-scaffold                # Generate stubs
make fmt test spec-check          # Full validation cycle
```

That's it. Happy generating! 🚀
