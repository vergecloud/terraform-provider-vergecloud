# VergeCloud Terraform Provider — Feature Reference

Quick lookup for what each resource and data source does.

---

## Resources (18 total — Create/Read/Update/Delete)

### DNS Management

**`vergecloud_dns_record`** — Create/manage DNS records (A, AAAA, CNAME, MX, TXT, SRV, NS).
- Required: `domain_name`, `name`, `type`, `content`
- Optional: `ttl` (default 3600), `priority` (for MX/SRV)
- Test: TXT record on `_vergecloud-smoke`, A record on `smoke` subdomain

---

### Content Delivery (Cache & Rules)

**`vergecloud_page_rule`** — Cache and performance rules per URL pattern.
- Required: `domain_name`, `url`
- Optional: `cache_level`, `cache_max_age`, `cache_browser`, `status` (default true)
- Test: Rule for `/__smoke/*` path

**`vergecloud_cache_settings`** — Domain-wide cache settings (singleton).
- Required: `domain_name`
- Optional: `cache_status`, `cache_max_age`, `cache_browser`, `cache_args`, `cache_arg`
- ⚠️ **Gated by `manage_cache_settings`** (patches live domain; default false)

---

### Load Balancing (Standard)

**`vergecloud_load_balancer`** — Distribute traffic across origin pools.
- Required: `domain_name`, `name`, `method` (failover/round_robin/least_conn)
- Optional: `description`, `status`, `time_slice`, `pools` (JSON)
- Test: Failover load balancer with 2 pools

**`vergecloud_load_balancer_pool`** — Collection of origins for a load balancer.
- Required: `domain_name`, `load_balancer_id`, `name`, `method`
- Optional: `description`, `status`, `priority`, `grpc_status`, `keepalive`, `next_upstream_tcp`, `regions`, `health_check`, `monitoring_status` (computed)
- Test: 2 pools (primary, secondary)

**`vergecloud_load_balancer_origin`** — Individual origin server.
- Required: `domain_name`, `load_balancer_id`, `load_balancer_pool_id`, `name`, `address`
- Optional: `port`, `weight`, `protocol`, `host_header`, `status`, `health_check_status` (computed)
- Test: 2 origins per pool

**`vergecloud_load_balancer_settings`** — Load balancer domain-wide config (singleton).
- Required: `domain_name`
- Optional: JSON settings (e.g., timeout, retries, balancing algorithm)
- ⚠️ **Gated by `manage_load_balancer_settings`** (default false)

---

### Advanced Load Balancing (Active-Active)

**`vergecloud_advanced_load_balancer`** — Active-active multi-origin load balancing.
- Required: `domain_name`, `name`
- Optional: `description`, `method` (single_answer/append), `status`, `pools` (embedded JSON), `request_config` (JSON), `origins` (embedded JSON)
- Test: Active-active ALB with health checks in JSON pools

**`vergecloud_advanced_load_balancer_health_check`** — Health monitoring for ALB (requires `advanced_load_balancer_pool_id`).
- ⚠️ **Omitted from smoke test**: Pools are embedded JSON within ALB resource; no separate pool resource exists for ALB.

---

### Security (Firewall)

**`vergecloud_firewall_rule`** — Allow/deny/challenge/bypass traffic based on filters.
- Required: `domain_name`, `name`
- Optional: `filter_expr` (Wireshark-like syntax), `action` (allow/block/challenge/bypass), `priority`, `is_enabled` (default true), `note`, `action_details` (JSON)
- Test: 4 rules (allow, deny, challenge, bypass) with various actions

**`vergecloud_firewall_settings`** — Firewall domain config (singleton).
- Required: `domain_name`
- Optional: JSON settings (e.g., log level, detection sensitivity)
- ⚠️ **Gated by `manage_firewall_settings`** (default false)

---

### WAF (Web Application Firewall)

**`vergecloud_waf_package`** — WAF protection package (includes rules, presets).
- Required: `domain_name`, `name`
- Optional: `waf_provider` (e.g., "vergecloud"), `params` (JSON), `disabled_rules`, `disabled_rulesets`, `is_enabled` (default true)
- Test: 1 package with basic config

**`vergecloud_waf_rule`** — Custom WAF rule.
- Required: `domain_name`, `package_id`, `name`
- Optional: `filter_expr`, `action` (allow/block/challenge), `priority`, `is_enabled`, `note`, `action_details` (JSON)
- Test: 2 rules within WAF package

**`vergecloud_waf_settings`** — WAF domain config (singleton).
- Required: `domain_name`
- Optional: `is_enabled` (default true), `log_redaction` (JSON), other JSON settings
- ⚠️ **Gated by `manage_waf_settings`** (default false)

---

### DDoS Protection

**`vergecloud_ddos_rule`** — Mitigate DDoS attacks on specific URL patterns.
- Required: `domain_name`, `url_pattern`
- Optional: `sources` (list), `description`, `action` (allow/block), `is_enabled` (default true), `note`
- Test: 2 rules (one blocking IPs, one bypassing)

**`vergecloud_ddos_settings`** — DDoS domain config (singleton).
- Required: `domain_name`
- Optional: JSON settings (e.g., thresholds, preflight CORS handling)
- ⚠️ **Gated by `manage_ddos_settings`** (default false)

---

### Rate Limiting

**`vergecloud_rate_limit_rule`** — Limit request rate per IP/user.
- Required: `domain_name`
- Optional: `url_pattern`, `description`, `action` (allow/block/challenge), `is_enabled`, `exclude_sources`, `rate`, `burst`, `block_duration`, `time_duration`, `allowed_methods`, `action_details` (JSON)
- Test: 2 rules (API limit, login limit)

**`vergecloud_rate_limit_settings`** — Rate limiting domain config (singleton).
- Required: `domain_name`
- Optional: JSON settings (e.g., counting methods, storage backend)
- ⚠️ **Gated by `manage_rate_limit_settings`** (default false)

---

### Health Checks (Traffic Monitoring)

**`vergecloud_health_check`** — Monitor origin availability (HTTP or TCP).
- Required: `domain_name`, `name`, `type` (http/tcp)
- Optional: `description`, `origin`, `origin_type`, `upstreams`, `interval`, `threshold`, `status`, `retries`, `zones` (JSON), `request_config` (JSON with HTTP method, path, headers)
- Test: 2 checks (HTTP, TCP)

---

## Data Sources (26 total — Read-Only)

### Domain Info

**`vergecloud_domain`** — Look up a single domain.
- Input: `domain_name` (required)
- Returns: `id`, `name`, `type`, `status`, `is_active`, `name_servers`, `created_at`, `updated_at`

**`vergecloud_domains`** — List all domains.
- Input: (none)
- Returns: List of domains with metadata

---

### DNS Records

**`vergecloud_dns_records`** — List DNS records for a domain.
- Input: `domain_name` (required)
- Returns: List of `records` with `id`, `name`, `type`, `content`, `ttl`, etc.

---

### Page Rules & Cache

**`vergecloud_page_rules`** — List page rules for a domain.
- Input: `domain_name` (required)
- Returns: List of `page_rules` with `id`, `url`, `cache_level`, `status`, etc.

**`vergecloud_cache_settings`** — Get cache settings for a domain.
- Input: `domain_name` (required)
- Returns: `id`, `cache_status`, `cache_max_age`, `cache_browser`, etc.

---

### Load Balancers (Standard)

**`vergecloud_load_balancer`** — Get a single load balancer.
- Input: `domain_name` (required), `id` (required)
- Returns: `id`, `name`, `method`, `status`, `pools`, `description`

**`vergecloud_load_balancers`** — List all load balancers for a domain.
- Input: `domain_name` (required)
- Returns: List of load balancers

**`vergecloud_load_balancer_pool`** — Get a single pool.
- Input: `domain_name`, `load_balancer_id` (required), `id` (required)
- Returns: `id`, `name`, `method`, `priority`, `regions`, etc.

**`vergecloud_load_balancer_pools`** — List pools for a load balancer.
- Input: `domain_name` (required), `load_balancer_id` (required)
- Returns: List of pools

**`vergecloud_load_balancer_origin`** — Get a single origin.
- Input: `domain_name`, `load_balancer_id`, `load_balancer_pool_id` (required), `id` (required)
- Returns: `id`, `name`, `address`, `port`, `weight`, `status`

**`vergecloud_load_balancer_origins`** — List origins for a pool.
- Input: `domain_name` (required), `load_balancer_id` (required), `load_balancer_pool_id` (required)
- Returns: List of origins

**`vergecloud_load_balancer_settings`** — Get LB settings.
- Input: `domain_name` (required)
- Returns: JSON configuration

**`vergecloud_load_balancer_regions`** — List available regions for LB.
- Input: (none)
- Returns: List of region names/codes

---

### Advanced Load Balancers

**`vergecloud_advanced_load_balancer`** — Get a single advanced LB.
- Input: `domain_name` (required), `id` (required)
- Returns: `id`, `name`, `method`, `status`, `pools`, `origins`

**`vergecloud_advanced_load_balancers`** — List advanced LBs for a domain.
- Input: `domain_name` (required)
- Returns: List of advanced LBs

**`vergecloud_advanced_load_balancer_health_check_reports`** — Health reports for ALB.
- Input: `domain_name` (required), `advanced_load_balancer_id` (required)
- Returns: Health status reports (JSON)

**`vergecloud_advanced_load_balancer_health_status_history`** — Historical health data.
- Input: `domain_name` (required), `advanced_load_balancer_id` (required)
- Returns: Time-series health events (JSON)

---

### Firewall

**`vergecloud_firewall_rule`** — Get a single firewall rule.
- Input: `domain_name` (required), `id` (required)
- Returns: `id`, `name`, `filter_expr`, `action`, `priority`, `is_enabled`

**`vergecloud_firewall_rules`** — List firewall rules.
- Input: `domain_name` (required)
- Returns: List of rules

**`vergecloud_firewall_settings`** — Get firewall settings.
- Input: `domain_name` (required)
- Returns: JSON configuration

**`vergecloud_firewall_templates`** — List available firewall rule templates.
- Input: (none)
- Returns: Template library for building rules

---

### WAF

**`vergecloud_waf_package`** — Get a single WAF package.
- Input: `domain_name` (required), `id` (required)
- Returns: `id`, `name`, `waf_provider`, `is_enabled`, `disabled_rules`, `disabled_rulesets`

**`vergecloud_waf_packages`** — List WAF packages.
- Input: `domain_name` (required)
- Returns: List of packages

**`vergecloud_waf_rule`** — Get a single WAF rule.
- Input: `domain_name` (required), `package_id` (required), `id` (required)
- Returns: `id`, `name`, `filter_expr`, `action`, `is_enabled`

**`vergecloud_waf_rules`** — List WAF rules in a package.
- Input: `domain_name` (required), `package_id` (required) — *Note: Currently returns all WAF rules across domain (API limitation)*
- Returns: List of rules

**`vergecloud_waf_settings`** — Get WAF settings.
- Input: `domain_name` (required)
- Returns: JSON configuration

**`vergecloud_waf_presets`** — List available WAF providers/presets.
- Input: `domain_name` (required)
- Returns: Available WAF options (e.g., ["vergecloud", "other_providers"])

---

### DDoS Protection

**`vergecloud_ddos_rules`** — List DDoS rules.
- Input: `domain_name` (required)
- Returns: List of rules

**`vergecloud_ddos_settings`** — Get DDoS settings.
- Input: `domain_name` (required)
- Returns: JSON configuration

---

### Rate Limiting

**`vergecloud_rate_limit_rules`** — List rate-limit rules.
- Input: `domain_name` (required)
- Returns: List of rules

**`vergecloud_rate_limit_settings`** — Get rate-limit settings.
- Input: `domain_name` (required)
- Returns: JSON configuration

---

### Health Checks

**`vergecloud_health_check`** — Get a single health check.
- Input: `domain_name` (required), `id` (required)
- Returns: `id`, `name`, `type`, `status`, `origin`, `upstreams`, `zones`

**`vergecloud_health_checks`** — List health checks.
- Input: `domain_name` (required)
- Returns: List of checks

**`vergecloud_health_check_regions`** — List available regions for health checks.
- Input: (none)
- Returns: List of region names/codes

**`vergecloud_health_check_zones`** — List zones within regions.
- Input: (none)
- Returns: Zone mapping (JSON)

---

## Attribute Notes

### JSON Fields

Many resources use JSON-encoded attributes for complex nested data:
- `pools` (load balancer)
- `origins` (advanced LB)
- `action_details` (firewall, WAF, rate-limit rules)
- `request_config` (health checks)
- `zones` (health checks)
- `log_redaction` (WAF settings)
- `preflight_cors` (DDoS settings)

**In Terraform HCL**, use `jsonencode()`:
```hcl
request_config = jsonencode({
  method = "GET"
  path   = "/health"
  ...
})
```

### Boolean Defaults

Most resources have `is_enabled` or `status` defaulting to `true`:
- `vergecloud_firewall_rule.is_enabled` (default true)
- `vergecloud_waf_package.is_enabled` (default true)
- `vergecloud_health_check.status` (default true)

If you want a rule to be inactive on creation, set to `false` (e.g., for testing without impact).

### Domain Parent Reference

All resources require `domain_name`. Child resources also require parent IDs:
```hcl
vergecloud_load_balancer_pool.example {
  domain_name       = "sajad.run.place"
  load_balancer_id  = vergecloud_load_balancer.parent.id  # Reference parent
  name              = "pool1"
  ...
}
```

### Singleton Resources

Some resources are singletons (one per domain) and patch live domain config:
- `vergecloud_cache_settings`
- `vergecloud_load_balancer_settings`
- `vergecloud_firewall_settings`
- `vergecloud_waf_settings`
- `vergecloud_ddos_settings`
- `vergecloud_rate_limit_settings`

Manage these carefully in production. The smoke test gates them behind `manage_*` variables.

---

## Smoke Test Coverage

| Feature | Resources | Data Sources | Status |
|---------|-----------|--------------|--------|
| DNS | `dns_record` ✅ | `dns_records` ✅ | Full |
| Delivery | `page_rule`, `cache_settings` ✅ | `page_rules`, `cache_settings` ✅ | Full |
| Load Balancing | LB, pool, origin, settings ✅ | LB, pools, origins, regions, settings ✅ | Full |
| Advanced LB | ALB, (health check omitted) ⚠️ | ALB, health reports, history ✅ | Partial* |
| Security | `firewall_rule`, settings ✅ | rules, settings, templates ✅ | Full |
| WAF | package, rule, settings ✅ | packages, rules, settings, presets ✅ | Full |
| DDoS | rule, settings ✅ | rules, settings ✅ | Full |
| Rate Limiting | rule, settings ✅ | rules, settings ✅ | Full |
| Health Checks | HTTP, TCP ✅ | health_checks, regions, zones ✅ | Full |
| Domain | — | domain, domains ✅ | Full |

**\*Advanced LB health check resource omitted:** Requires `advanced_load_balancer_pool_id`, but ALB pools are embedded JSON (no separate pool resource). ALB resource itself exercises the JSON schema adequately.

---
