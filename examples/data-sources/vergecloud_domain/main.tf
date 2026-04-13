# Example: Using vergecloud_domain data source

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

# Get information about an existing domain
data "vergecloud_domain" "example" {
  name = "example.com"
}

# Output domain information
output "domain_id" {
  description = "The domain ID"
  value       = data.vergecloud_domain.example.id
}

output "domain_status" {
  description = "The domain status"
  value       = data.vergecloud_domain.example.status
}

output "name_servers" {
  description = "Domain name servers"
  value       = data.vergecloud_domain.example.name_servers
}

output "domain_type" {
  description = "Domain type (full or partial)"
  value       = data.vergecloud_domain.example.domain_type
}

# Use domain data in other resources
resource "vergecloud_dns_record" "www" {
  domain_name = data.vergecloud_domain.example.name
  name        = "www"
  type        = "A"
  content     = "192.0.2.1"
  ttl         = 300
  proxied     = true
}
