terraform {
  required_providers {
    vergecloud = {
      source = "vergecloud/vergecloud"
    }
  }
}

provider "vergecloud" {
  # Configuration will be provided via environment variables:
  # VERGECLOUD_TOKEN
  # VERGECLOUD_ENDPOINT
}

# Create a domain
resource "vergecloud_domain" "example" {
  name        = "example.com"
  domain_type = "full"
}

# Create DNS records
resource "vergecloud_dns_record" "www" {
  domain_name = vergecloud_domain.example.name
  name        = "www"
  type        = "A"
  content     = "192.0.2.1"
  ttl         = 300
  proxied     = true
}

resource "vergecloud_dns_record" "api" {
  domain_name = vergecloud_domain.example.name
  name        = "api"
  type        = "A"
  content     = "192.0.2.2"
  ttl         = 300
  proxied     = true
}

resource "vergecloud_dns_record" "mail" {
  domain_name = vergecloud_domain.example.name
  name        = "@"
  type        = "MX"
  content     = "mail.example.com"
  priority    = 10
  ttl         = 3600
  proxied     = false
}

# Create a firewall rule
resource "vergecloud_firewall_rule" "block_bad_bots" {
  domain_name = vergecloud_domain.example.name
  name        = "Block Bad Bots"
  filter_expr = "(cf.client.bot) and not (cf.verified_bot)"
  action      = "block"
  is_enabled  = true
  priority    = 1
  note        = "Block unverified bots"
}

# Create a page rule for caching
resource "vergecloud_page_rule" "cache_static" {
  domain_name = vergecloud_domain.example.name
  url         = "example.com/static/*"
  status      = true

  # Cache settings would be configured here
  # This is a stub implementation
}

# Create a rate limit rule
resource "vergecloud_rate_limit_rule" "api_limit" {
  domain_name   = vergecloud_domain.example.name
  url_pattern   = "api.example.com/*"
  rate          = 100
  time_duration = 60
  is_enabled    = true
  description   = "Rate limit for API endpoints"
}

# Data sources examples

# Get domain information
data "vergecloud_domain" "example" {
  name = "example.com"
}

# Get all domains
data "vergecloud_domains" "all" {}

# Get DNS records for a domain
data "vergecloud_dns_records" "example" {
  domain_name = "example.com"
}

# Get available countries for geo-filtering
data "vergecloud_countries" "all" {}

# Get load balancer regions
data "vergecloud_load_balancer_regions" "all" {}

# Get health check zones
data "vergecloud_health_check_zones" "all" {}

# Output examples
output "domain_id" {
  description = "The ID of the created domain"
  value       = vergecloud_domain.example.id
}

output "domain_name_servers" {
  description = "Name servers for the domain"
  value       = vergecloud_domain.example.name_servers
}

output "www_record_id" {
  description = "The ID of the www DNS record"
  value       = vergecloud_dns_record.www.id
}

output "all_domains" {
  description = "All domains in the account"
  value       = data.vergecloud_domains.all.domains
}

output "available_countries" {
  description = "Available countries for geo-filtering"
  value       = data.vergecloud_countries.all.countries
}
