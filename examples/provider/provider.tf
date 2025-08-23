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

provider "vergecloud" {
  token = var.vergecloud_api_token
}

# Create a DNS record
resource "vergecloud_dns_record" "www" {
  domain_name = "example.com"
  name        = "www"
  type        = "A"
  content     = "192.0.2.1"
  ttl         = 300
  proxied     = true
}
