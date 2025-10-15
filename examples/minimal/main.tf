terraform {
  required_providers {
    vergecloud = {
      source  = "vergecloud/vergecloud"
      version = "~> 1.0"
    }
  }

}

variable "vergecloud_api_token" {
  description = "VergeCloud API token"
  type        = string
  sensitive   = true
}

variable "vergecloud_endpoint" {
  description = "VergeCloud API endpoint URL (e.g., https://api.vergecloud.com)"
  type        = string
}

variable "domain_name" {
  description = "The domain to manage in VergeCloud"
  type        = string
}

provider "vergecloud" {
  token    = var.vergecloud_api_token
  endpoint = var.vergecloud_endpoint
}

# Minimal working example: adopt an existing domain (zone) and create a single DNS record under it
resource "vergecloud_domain" "this" {
  name        = var.domain_name
  domain_type = "full"
}

resource "vergecloud_dns_record" "www" {
  domain_name = vergecloud_domain.this.name
  name        = "www"
  type        = "A"
  content     = "192.0.2.1"
  ttl         = 300
  proxied     = true
}

output "domain_id" {
  description = "The ID of the created domain"
  value       = vergecloud_domain.this.id
}