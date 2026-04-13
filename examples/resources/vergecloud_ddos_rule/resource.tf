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


# Basic DDoS rule to block specific patterns
resource "vergecloud_ddos_rule" "block_admin" {
  domain_name = "example.com"
  url_pattern = "/admin/*"
  action      = "block"
  description = "Block access to admin area during DDoS attacks"
  is_enabled  = true
}

# DDoS rule to challenge suspicious requests
resource "vergecloud_ddos_rule" "challenge_api" {
  domain_name = "example.com"
  url_pattern = "/api/*"
  action      = "challenge"
  description = "Challenge API requests during DDoS attacks"
  is_enabled  = true
}

# DDoS rule with specific source IP restrictions
resource "vergecloud_ddos_rule" "allow_trusted" {
  domain_name = "example.com"
  url_pattern = "/internal/*"
  action      = "allow"
  description = "Always allow trusted sources to internal endpoints"
  is_enabled  = true
  sources     = ["192.168.1.0/24", "10.0.0.0/8"]
}
