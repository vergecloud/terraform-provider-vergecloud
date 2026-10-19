# Complete VergeCloud Setup Example
# This example demonstrates a comprehensive setup including domain, DNS, SSL, security, and performance features

terraform {
  required_version = ">= 1.0"
  required_providers {
    vergecloud = {
      source  = "vergecloud/vergecloud"
      version = "~> 1.0"
    }
  }
}

# Variables are defined in variables.tf

# Provider configuration
provider "vergecloud" {
  # Configuration via environment variables:
  # VERGECLOUD_API_KEY
  # VERGECLOUD_ENDPOINT
}

# Domain setup
resource "vergecloud_domain" "main" {
  name        = var.domain_name
  domain_type = "full"
}

# DNS Records
resource "vergecloud_dns_record" "root" {
  domain_name = vergecloud_domain.main.name
  name        = "@"
  type        = "A"
  content     = var.origin_ip
  ttl         = 300
  proxied     = true
}

resource "vergecloud_dns_record" "www" {
  domain_name = vergecloud_domain.main.name
  name        = "www"
  type        = "CNAME"
  content     = var.domain_name
  ttl         = 300
  proxied     = true
}

resource "vergecloud_dns_record" "api" {
  domain_name = vergecloud_domain.main.name
  name        = "api"
  type        = "A"
  content     = var.api_ip
  ttl         = 300
  proxied     = true
}

resource "vergecloud_dns_record" "mail" {
  domain_name = vergecloud_domain.main.name
  name        = "@"
  type        = "MX"
  content     = "mail.${var.domain_name}"
  priority    = 10
  ttl         = 3600
  proxied     = false
}

# SSL Certificate
resource "vergecloud_ssl_certificate" "main" {
  domain_name  = vergecloud_domain.main.name
  domain_names = [var.domain_name, "www.${var.domain_name}"]
  key_type     = "rsa"
}

# Security - Firewall Rules
resource "vergecloud_firewall_rule" "block_bad_countries" {
  domain_name = vergecloud_domain.main.name
  name        = "Block Bad Countries"
  filter_expr = "(ip.geoip.country in {\"CN\" \"RU\" \"KP\"})"
  action      = "block"
  is_enabled  = true
  priority    = 1
  note        = "Block traffic from high-risk countries"
}

resource "vergecloud_firewall_rule" "block_bad_bots" {
  domain_name = vergecloud_domain.main.name
  name        = "Block Bad Bots"
  filter_expr = "(cf.client.bot) and not (cf.verified_bot)"
  action      = "block"
  is_enabled  = true
  priority    = 2
  note        = "Block unverified bots"
}

resource "vergecloud_firewall_rule" "challenge_suspicious" {
  domain_name = vergecloud_domain.main.name
  name        = "Challenge Suspicious Traffic"
  filter_expr = "(cf.threat_score gt 10)"
  action      = "challenge"
  is_enabled  = true
  priority    = 3
  note        = "Challenge traffic with high threat score"
}

# WAF Configuration
resource "vergecloud_waf_package" "owasp" {
  domain_name = vergecloud_domain.main.name
  package_id  = "owasp"
  is_enabled  = true
}

# Performance - Page Rules
resource "vergecloud_page_rule" "cache_static_assets" {
  domain_name = vergecloud_domain.main.name
  url         = "${var.domain_name}/static/*"
  status      = true
}

resource "vergecloud_page_rule" "cache_api_responses" {
  domain_name = vergecloud_domain.main.name
  url         = "api.${var.domain_name}/v1/public/*"
  status      = true
}

# Rate Limiting
resource "vergecloud_rate_limit_rule" "api_rate_limit" {
  domain_name   = vergecloud_domain.main.name
  url_pattern   = "api.${var.domain_name}/*"
  rate          = 1000
  time_duration = 60
  is_enabled    = true
  description   = "Rate limit for API endpoints - 1000 requests per minute"
}

resource "vergecloud_rate_limit_rule" "login_rate_limit" {
  domain_name   = vergecloud_domain.main.name
  url_pattern   = "${var.domain_name}/login"
  rate          = 5
  time_duration = 60
  is_enabled    = true
  description   = "Rate limit for login endpoint - 5 attempts per minute"
}

# Load Balancer (if needed)
resource "vergecloud_load_balancer" "api" {
  domain_name = vergecloud_domain.main.name
  name        = "api-lb"
  description = "Load balancer for API endpoints"
  enabled     = var.enable_load_balancer
  region      = "us-east-1"
}

# Health Check
resource "vergecloud_health_check" "api" {
  domain_name = vergecloud_domain.main.name
  name        = "api-health"
  type        = "https"
  address     = "api.${var.domain_name}"
  path        = "/health"
  port        = 443
  enabled     = var.enable_health_checks
}

# Log Forwarding (optional)
resource "vergecloud_log_forwarder" "security_logs" {
  domain_name = vergecloud_domain.main.name
  name        = "security-logs"
  type        = "syslog"
  destination = "logs.example.com:514"
  description = "Forward security logs to external SIEM"
  enabled     = var.enable_log_forwarding
}

# Outputs
output "domain_id" {
  description = "The ID of the created domain"
  value       = vergecloud_domain.main.id
}

output "name_servers" {
  description = "Name servers for the domain"
  value       = vergecloud_domain.main.name_servers
}

output "ssl_certificate_id" {
  description = "SSL certificate ID"
  value       = vergecloud_ssl_certificate.main.id
}

output "dns_records" {
  description = "Created DNS records"
  value = {
    root = vergecloud_dns_record.root.id
    www  = vergecloud_dns_record.www.id
    api  = vergecloud_dns_record.api.id
    mail = vergecloud_dns_record.mail.id
  }
}

output "firewall_rules" {
  description = "Created firewall rules"
  value = {
    block_countries      = vergecloud_firewall_rule.block_bad_countries.id
    block_bots           = vergecloud_firewall_rule.block_bad_bots.id
    challenge_suspicious = vergecloud_firewall_rule.challenge_suspicious.id
  }
}

output "rate_limits" {
  description = "Created rate limit rules"
  value = {
    api_limit   = vergecloud_rate_limit_rule.api_rate_limit.id
    login_limit = vergecloud_rate_limit_rule.login_rate_limit.id
  }
}
