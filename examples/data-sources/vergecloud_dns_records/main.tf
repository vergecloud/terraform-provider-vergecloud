# Example: Using vergecloud_dns_records data source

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
  description = "Domain name to query DNS records for"
  type        = string
  default     = "example.com"
}

# Get all DNS records for a domain
data "vergecloud_dns_records" "example" {
  domain_name = var.domain_name
}

# Output all A records
output "a_records" {
  description = "All A records for the domain"
  value = [
    for record in data.vergecloud_dns_records.example.records : record
    if record.type == "A"
  ]
}

# Output proxied records
output "proxied_records" {
  description = "All proxied records"
  value = [
    for record in data.vergecloud_dns_records.example.records : record
    if record.proxied == true
  ]
}

# Create a CNAME record based on existing A record
resource "vergecloud_dns_record" "api_cname" {
  count = length([
    for record in data.vergecloud_dns_records.example.records : record
    if record.type == "A" && record.name == "@"
  ]) > 0 ? 1 : 0

  domain_name = var.domain_name
  name        = "api"
  type        = "CNAME"
  content     = var.domain_name
  ttl         = 300
  proxied     = true
}
