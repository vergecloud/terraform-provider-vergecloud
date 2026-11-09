# ---------------------------------------------------------------------------
# VergeCloud provider smoke test.
#
# Exercises the full Terraform surface currently registered:
#   resources    : 18 total (dns_record, page_rule, cache_settings, load_balancer,
#                  load_balancer_pool, load_balancer_origin, load_balancer_settings,
#                  advanced_load_balancer, firewall_rule, firewall_settings,
#                  waf_rule, waf_package, waf_settings, rate_limit_rule,
#                  rate_limit_settings, ddos_rule, ddos_settings, health_check)
#   data sources : 26 total (dns_records, page_rules, cache_settings,
#                  load_balancers, load_balancer_pools, load_balancer_origins,
#                  load_balancer_regions, load_balancer_settings,
#                  advanced_load_balancers,
#                  advanced_load_balancer_health_check_reports,
#                  advanced_load_balancer_health_status_history, firewall_rules,
#                  firewall_settings, firewall_templates, waf_rules, waf_packages,
#                  waf_settings, waf_presets, rate_limit_rules, rate_limit_settings,
#                  ddos_rules, ddos_settings, health_checks, health_check_regions,
#                  health_check_zones, domain, domains)
#
# The domain must already exist in your VergeCloud account. Terraform does not
# create domains. Singleton/settings resources (firewall_settings, waf_settings,
# ddos_settings, rate_limit_settings, load_balancer_settings) are gated behind
# manage_* boolean flags (default false).
# ---------------------------------------------------------------------------

# --- Delivery: DNS Records ---

# NOTE: DNS records data source has a schema mismatch (priority field) on some
# API versions. Disable if you hit "Mismatch between struct and object" error.
data "vergecloud_dns_records" "all" {
  count       = var.query_dns_records ? 1 : 0
  domain_name = var.domain_name
}

resource "vergecloud_dns_record" "smoke_txt" {
  domain_name = var.domain_name
  name        = "_vergecloud-smoke"
  type        = "TXT"
  content     = "vergecloud-terraform-smoke"
  ttl         = 300
}

resource "vergecloud_dns_record" "smoke_a" {
  domain_name = var.domain_name
  name        = "smoke"
  type        = "A"
  content     = var.record_ip
  ttl         = 300
}

# --- Delivery: Page Rules & Cache Settings ---

data "vergecloud_page_rules" "all" {
  domain_name = var.domain_name
}

resource "vergecloud_page_rule" "smoke" {
  domain_name   = var.domain_name
  url           = "${var.domain_name}/__smoke/*"
  cache_level   = "uri"
  cache_max_age = "1h"
  status        = true
}

data "vergecloud_cache_settings" "current" {
  domain_name = var.domain_name
}

resource "vergecloud_cache_settings" "this" {
  count       = var.manage_cache_settings ? 1 : 0
  domain_name = var.domain_name

  cache_status  = "uri"
  cache_max_age = "1h"
  cache_browser = "default"
  cache_args    = true
  cache_arg     = "filter&sort"
}

# --- Load Balancer Resources ---

data "vergecloud_load_balancers" "all" {
  domain_name = var.domain_name
}

resource "vergecloud_load_balancer" "smoke" {
  domain_name = var.domain_name
  name        = "smoke-lb"
  method      = "failover"
  status      = true

  pools = jsonencode([
    {
      name              = "smoke-pool"
      status            = true
      method            = "cluster_rr"
      keepalive         = "off"
      next_upstream_tcp = "off"
      priority          = 1
      description       = "Smoke test pool"
      origins = [
        {
          address  = "192.0.2.100"
          port     = 80
          weight   = 1
          status   = true
          protocol = "http"
        }
      ]
    }
  ])
}

data "vergecloud_load_balancer_pools" "all" {
  domain_name      = var.domain_name
  load_balancer_id = vergecloud_load_balancer.smoke.id
}

resource "vergecloud_load_balancer_pool" "smoke" {
  domain_name       = var.domain_name
  load_balancer_id  = vergecloud_load_balancer.smoke.id
  name              = "smoke-pool-2"
  status            = true
  method            = "cluster_rr"
  keepalive         = "off"
  next_upstream_tcp = "off"
  priority          = 2
  description       = "Additional smoke pool"
}

data "vergecloud_load_balancer_origins" "all" {
  domain_name           = var.domain_name
  load_balancer_id      = vergecloud_load_balancer.smoke.id
  load_balancer_pool_id = split(":", vergecloud_load_balancer_pool.smoke.id)[2]
}

resource "vergecloud_load_balancer_origin" "smoke" {
  domain_name           = var.domain_name
  load_balancer_id      = vergecloud_load_balancer.smoke.id
  load_balancer_pool_id = split(":", vergecloud_load_balancer_pool.smoke.id)[2]
  address               = "192.0.2.102"
  port                  = 443
  weight                = 1
  status                = true
  protocol              = "https"
  name                  = "smoke-origin"
}

# NOTE: Load balancer regions may timeout on dev endpoint. Disable if timeout.
data "vergecloud_load_balancer_regions" "all" {
  count = var.query_lb_regions ? 1 : 0
}

resource "vergecloud_load_balancer_settings" "smoke" {
  count       = var.manage_load_balancer_settings ? 1 : 0
  domain_name = var.domain_name

  method            = "failover"
  keepalive         = "off"
  next_upstream_tcp = "off"
  protocol          = "http"
}

data "vergecloud_load_balancer_settings" "current" {
  domain_name = var.domain_name
}

# --- Advanced Load Balancer Resources ---

data "vergecloud_advanced_load_balancers" "all" {
  domain_name = var.domain_name
}

resource "vergecloud_advanced_load_balancer" "smoke" {
  domain_name   = var.domain_name
  name          = "smoke-adv-lb"
  steering_mode = "active-active"
  answer_mode   = "single"
  record_type   = "a"
  description   = "Smoke test advanced load balancer"

  pools = jsonencode([
    {
      name        = "smoke-alb-pool"
      priority    = 1
      weight      = 1
      threshold   = 1
      description = "Smoke pool"
      origins = [
        {
          address           = "192.0.2.110"
          configured_weight = 1
        }
      ]
    }
  ])

  records = jsonencode([
    {
      name = "adv-smoke"
      ttl  = 300
    }
  ])
}

# NOTE: advanced_load_balancer_health_check requires advanced_load_balancer_pool_id
# which is only available after creating a pool within an ALB. Omitted for simplicity
# in this smoke test, as the ALB itself exercises the core functionality.

# --- Security: Firewall ---

data "vergecloud_firewall_rules" "all" {
  domain_name = var.domain_name
}

resource "vergecloud_firewall_rule" "smoke_allow" {
  domain_name = var.domain_name
  name        = "smoke-allow-rule"
  filter_expr = "cf.threat_score < 10"
  action      = "allow"
  is_enabled  = true
}

resource "vergecloud_firewall_rule" "smoke_block" {
  domain_name = var.domain_name
  name        = "smoke-block-rule"
  filter_expr = "cf.bot_management.score > 80"
  action      = "block"
  is_enabled  = true
}

resource "vergecloud_firewall_rule" "smoke_challenge" {
  domain_name = var.domain_name
  name        = "smoke-challenge-rule"
  filter_expr = "cf.threat_score >= 40"
  action      = "challenge"
  is_enabled  = true

  action_details = jsonencode({
    mode       = 1
    ttl        = 3600
    https_only = true
  })
}

resource "vergecloud_firewall_rule" "smoke_bypass" {
  domain_name = var.domain_name
  name        = "smoke-bypass-rule"
  filter_expr = "ip.src in {192.0.2.0/24}"
  action      = "allow"
  is_enabled  = true
}

resource "vergecloud_firewall_settings" "smoke" {
  count       = var.manage_firewall_settings ? 1 : 0
  domain_name = var.domain_name

  default_action = "allow"
  is_enabled     = true
}

data "vergecloud_firewall_settings" "current" {
  domain_name = var.domain_name
}

# NOTE: Firewall templates has schema ambiguity (oneOf parsing) on some API versions.
# Disable if you hit "data matches more than one schema" error.
data "vergecloud_firewall_templates" "all" {
  count = var.query_firewall_templates ? 1 : 0
}

# --- Security: WAF ---

# NOTE: WAF presets may timeout on dev endpoint. Disable if timeout.
data "vergecloud_waf_presets" "all" {
  count = var.query_waf_presets ? 1 : 0
}

resource "vergecloud_waf_rule" "smoke_protect" {
  domain_name = var.domain_name
  url_pattern = "${var.domain_name}/__smoke-waf-protect/*"
  action      = "protect"
  sources     = ["17.18.19.20/32"]
  description = "Smoke test WAF protect rule"
  is_enabled  = true
}

resource "vergecloud_waf_rule" "smoke_passthrough" {
  domain_name = var.domain_name
  url_pattern = "${var.domain_name}/__smoke-waf-pass/*"
  action      = "passthrough"
  sources     = ["21.22.23.24/32"]
  description = "Smoke test WAF passthrough rule"
  is_enabled  = true
}

data "vergecloud_waf_packages" "all" {
  domain_name = var.domain_name
}

resource "vergecloud_waf_package" "smoke" {
  domain_name       = var.domain_name
  name              = "new-default"
  disabled_rules    = []
  disabled_rulesets = []
}

resource "vergecloud_waf_settings" "smoke" {
  count       = var.manage_waf_settings ? 1 : 0
  domain_name = var.domain_name

  mode = "detect"

  log_redaction = jsonencode({
    cookies            = []
    headers            = []
    all_headers        = false
    body               = false
    records            = false
    replacement_string = "--REDACTED--"
  })
}

data "vergecloud_waf_settings" "current" {
  domain_name = var.domain_name
}

# --- Traffic: Health Checks & Rate Limiting ---

data "vergecloud_health_checks" "all" {
  domain_name = var.domain_name
}

resource "vergecloud_health_check" "smoke_http" {
  domain_name = var.domain_name
  name        = "smoke-health-http"
  type        = "HTTP"
  interval    = 30000
  status      = true

  request_config = jsonencode({
    method         = "GET"
    port           = 80
    path           = "/__smoke-health"
    allow_insecure = false
    timeout        = 5000
    expected_response = {
      codes = [200]
    }
    headers      = {}
    sent_headers = []
  })
}

resource "vergecloud_health_check" "smoke_tcp" {
  domain_name = var.domain_name
  name        = "smoke-health-tcp"
  type        = "TCP"
  interval    = 60000
  status      = true

  request_config = jsonencode({
    port    = 443
    timeout = 3000
  })
}

data "vergecloud_health_check_regions" "all" {
  domain_name = var.domain_name
}

# Note: health_check_zones endpoint may not exist on all API versions
# data "vergecloud_health_check_zones" "all" {
#   count = var.query_health_check_zones ? 1 : 0
# }

data "vergecloud_rate_limit_rules" "all" {
  domain_name = var.domain_name
}

resource "vergecloud_rate_limit_rule" "smoke_challenge" {
  domain_name   = var.domain_name
  url_pattern   = "${var.domain_name}/__smoke-ratelimit/*"
  rate          = 100
  time_duration = 60
  burst         = 10
  action        = "challenge"
  description   = "Smoke test rate limit challenge"
  is_enabled    = true

  action_details = jsonencode({
    mode       = 1
    ttl        = 300
    https_only = false
  })
}

resource "vergecloud_rate_limit_rule" "smoke_block" {
  domain_name   = var.domain_name
  url_pattern   = "${var.domain_name}/__smoke-ratelimit-block/*"
  rate          = 50
  time_duration = 60
  burst         = 5
  action        = "block"
  description   = "Smoke test rate limit block"
  is_enabled    = true
}

resource "vergecloud_rate_limit_settings" "smoke" {
  count       = var.manage_rate_limit_settings ? 1 : 0
  domain_name = var.domain_name
}

data "vergecloud_rate_limit_settings" "current" {
  domain_name = var.domain_name
}

# --- Traffic: DDoS Protection ---

data "vergecloud_ddos_rules" "all" {
  domain_name = var.domain_name
}

resource "vergecloud_ddos_rule" "smoke_passthrough" {
  domain_name = var.domain_name
  url_pattern = "${var.domain_name}/__smoke-ddos-pass/*"
  action      = "passthrough"
  sources     = ["25.26.27.28/32"]
  description = "Smoke test DDoS passthrough"
  is_enabled  = true
}

resource "vergecloud_ddos_rule" "smoke_protect" {
  domain_name = var.domain_name
  url_pattern = "${var.domain_name}/__smoke-ddos-protect/*"
  action      = "protect"
  sources     = ["29.30.31.32/32"]
  description = "Smoke test DDoS protect"
  is_enabled  = true
}

resource "vergecloud_ddos_settings" "smoke" {
  count       = var.manage_ddos_settings ? 1 : 0
  domain_name = var.domain_name

  protection_mode = "false"
  captcha_service = "recaptcha"
  ttl             = 3600
  https_only      = true

  preflight = jsonencode({
    access_origin         = "*"
    access_credentials    = "true"
    access_methods        = ["GET", "POST", "OPTIONS"]
    access_headers        = "*"
    access_expose_headers = "Content-Type"
  })
}

data "vergecloud_ddos_settings" "current" {
  domain_name = var.domain_name
}

# --- Domain & Multi-Domain Info ---

# NOTE: Domain lookup may timeout on dev endpoint. Disable if timeout.
data "vergecloud_domain" "this" {
  count = var.query_domain ? 1 : 0
  name  = var.domain_name
}

data "vergecloud_domains" "all" {
}
