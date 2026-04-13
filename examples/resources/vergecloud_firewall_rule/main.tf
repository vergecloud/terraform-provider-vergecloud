# Example: Creating firewall rules for security

terraform {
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

variable "domain_name" {
  description = "Domain name for firewall rules"
  type        = string
  default     = "example.com"
}

variable "blocked_countries" {
  description = "List of country codes to block"
  type        = list(string)
  default     = ["CN", "RU", "KP"]
}

variable "allowed_ips" {
  description = "List of IP addresses to always allow"
  type        = list(string)
  default     = ["192.0.2.100", "203.0.113.50"]
}

# Block traffic from specific countries
resource "vergecloud_firewall_rule" "block_countries" {
  domain_name = var.domain_name
  name        = "Block High-Risk Countries"
  filter_expr = "(ip.geoip.country in {${join(" ", [for country in var.blocked_countries : "\"${country}\""])}})"
  action      = "block"
  is_enabled  = true
  priority    = 1
  note        = "Block traffic from high-risk countries: ${join(", ", var.blocked_countries)}"
}

# Allow specific IP addresses
resource "vergecloud_firewall_rule" "allow_trusted_ips" {
  domain_name = var.domain_name
  name        = "Allow Trusted IPs"
  filter_expr = "(ip.src in {${join(" ", [for ip in var.allowed_ips : "\"${ip}\""])}})"
  action      = "allow"
  is_enabled  = true
  priority    = 2
  note        = "Always allow trusted IP addresses"
}

# Block bad bots
resource "vergecloud_firewall_rule" "block_bad_bots" {
  domain_name = var.domain_name
  name        = "Block Bad Bots"
  filter_expr = "(cf.client.bot and not cf.verified_bot)"
  action      = "block"
  is_enabled  = true
  priority    = 3
  note        = "Block unverified bots and scrapers"
}

# Challenge suspicious traffic
resource "vergecloud_firewall_rule" "challenge_suspicious" {
  domain_name = var.domain_name
  name        = "Challenge Suspicious Traffic"
  filter_expr = "(cf.threat_score gt 10)"
  action      = "challenge"
  is_enabled  = true
  priority    = 4
  note        = "Challenge traffic with high threat score"
}

# Rate limit login attempts
resource "vergecloud_firewall_rule" "rate_limit_login" {
  domain_name = var.domain_name
  name        = "Rate Limit Login"
  filter_expr = "(http.request.uri.path eq \"/login\" and http.request.method eq \"POST\")"
  action      = "challenge"
  is_enabled  = true
  priority    = 5
  note        = "Rate limit login attempts"
}

# Block specific user agents
resource "vergecloud_firewall_rule" "block_user_agents" {
  domain_name = var.domain_name
  name        = "Block Bad User Agents"
  filter_expr = "(http.user_agent contains \"badbot\" or http.user_agent contains \"scraper\")"
  action      = "block"
  is_enabled  = true
  priority    = 6
  note        = "Block requests with suspicious user agents"
}

# Output firewall rule IDs
output "firewall_rule_ids" {
  description = "Created firewall rule IDs"
  value = {
    block_countries      = vergecloud_firewall_rule.block_countries.id
    allow_trusted_ips    = vergecloud_firewall_rule.allow_trusted_ips.id
    block_bad_bots       = vergecloud_firewall_rule.block_bad_bots.id
    challenge_suspicious = vergecloud_firewall_rule.challenge_suspicious.id
    rate_limit_login     = vergecloud_firewall_rule.rate_limit_login.id
    block_user_agents    = vergecloud_firewall_rule.block_user_agents.id
  }
}
