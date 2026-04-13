# Static Website Hosting with VergeCloud
# This example shows how to set up a static website with CDN, SSL, and security

terraform {
  required_version = ">= 1.0"
  required_providers {
    vergecloud = {
      source  = "vergecloud/vergecloud"
      version = "~> 1.0"
    }
  }
}

provider "vergecloud" {
  # Configuration via environment variables:
  # VERGECLOUD_API_KEY
  # VERGECLOUD_ENDPOINT
}

# Variables
variable "domain_name" {
  description = "Domain name for the static website"
  type        = string
  default     = "mystaticsite.com"
}

variable "origin_ip" {
  description = "Origin server IP (e.g., S3, GitHub Pages, etc.)"
  type        = string
  default     = "192.0.2.1"
}

variable "enable_www_redirect" {
  description = "Enable www to non-www redirect"
  type        = bool
  default     = true
}

# Domain setup
resource "vergecloud_domain" "website" {
  name        = var.domain_name
  domain_type = "full"
}

# DNS Records
resource "vergecloud_dns_record" "root" {
  domain_name = vergecloud_domain.website.name
  name        = "@"
  type        = "A"
  content     = var.origin_ip
  ttl         = 300
  proxied     = true
}

resource "vergecloud_dns_record" "www" {
  domain_name = vergecloud_domain.website.name
  name        = "www"
  type        = "CNAME"
  content     = var.domain_name
  ttl         = 300
  proxied     = var.enable_www_redirect
}

# SSL Certificate
resource "vergecloud_ssl_certificate" "website" {
  domain_name  = vergecloud_domain.website.name
  domain_names = [var.domain_name, "www.${var.domain_name}"]
  key_type     = "rsa"
}

# Security Rules
resource "vergecloud_firewall_rule" "block_threats" {
  domain_name = vergecloud_domain.website.name
  name        = "Block High Threat Traffic"
  filter_expr = "(cf.threat_score gt 10)"
  action      = "block"
  is_enabled  = true
  priority    = 1
  note        = "Block high threat score traffic"
}

resource "vergecloud_firewall_rule" "block_bad_bots" {
  domain_name = vergecloud_domain.website.name
  name        = "Block Bad Bots"
  filter_expr = "(cf.client.bot and not cf.verified_bot)"
  action      = "block"
  is_enabled  = true
  priority    = 2
  note        = "Block unverified bots"
}

# Performance - Page Rules for Static Assets
resource "vergecloud_page_rule" "cache_static_assets" {
  domain_name = vergecloud_domain.website.name
  url         = "${var.domain_name}/static/*"
  status      = true
}

resource "vergecloud_page_rule" "cache_images" {
  domain_name = vergecloud_domain.website.name
  url         = "${var.domain_name}/*.{jpg,jpeg,png,gif,ico,svg,webp}"
  status      = true
}

resource "vergecloud_page_rule" "cache_css_js" {
  domain_name = vergecloud_domain.website.name
  url         = "${var.domain_name}/*.{css,js}"
  status      = true
}

# Rate Limiting for Contact Forms
resource "vergecloud_rate_limit_rule" "contact_form" {
  domain_name   = vergecloud_domain.website.name
  url_pattern   = "${var.domain_name}/contact"
  rate          = 5
  time_duration = 60
  is_enabled    = true
  description   = "Rate limit contact form submissions"
}

# Health Check
resource "vergecloud_health_check" "website" {
  domain_name = vergecloud_domain.website.name
  name        = "website-health"
  type        = "https"
  address     = var.domain_name
  path        = "/"
  port        = 443
  enabled     = true
}

# Outputs
output "website_url" {
  description = "Website URL"
  value       = "https://${var.domain_name}"
}

output "www_url" {
  description = "WWW URL"
  value       = "https://www.${var.domain_name}"
}

output "name_servers" {
  description = "Name servers to configure at your domain registrar"
  value       = vergecloud_domain.website.name_servers
}

output "ssl_status" {
  description = "SSL certificate status"
  value       = vergecloud_ssl_certificate.website.active ? "active" : "inactive"
}

output "setup_instructions" {
  description = "Setup instructions"
  value = [
    "1. Update name servers at your domain registrar to: ${join(", ", vergecloud_domain.website.name_servers)}",
    "2. Wait for DNS propagation (up to 24 hours)",
    "3. Verify SSL certificate is active",
    "4. Test your website at https://${var.domain_name}",
    "5. Configure your origin server to serve content"
  ]
}
