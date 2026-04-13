# Example: Using vergecloud_domains data source to list all domains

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

# Get all domains in the account
data "vergecloud_domains" "all" {}

# Output all domain names
output "all_domain_names" {
  description = "List of all domain names"
  value       = [for domain in data.vergecloud_domains.all.domains : domain.name]
}

# Output active domains only
output "active_domains" {
  description = "List of active domains"
  value = [
    for domain in data.vergecloud_domains.all.domains : domain.name
    if domain.status == "active"
  ]
}

# Create DNS records for all domains
resource "vergecloud_dns_record" "health_check" {
  for_each = {
    for domain in data.vergecloud_domains.all.domains : domain.name => domain
    if domain.status == "active"
  }

  domain_name = each.value.name
  name        = "health"
  type        = "A"
  content     = "192.0.2.100"
  ttl         = 300
  proxied     = false
}
