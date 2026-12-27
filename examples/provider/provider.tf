terraform {
  required_providers {
    vergecloud = {
      source  = "vergecloud/vergecloud"
      version = "1.0.0-beta.4"
    }
  }
}

variable "vergecloud_api_key" {
  description = "VergeCloud API key (X-API-Key)"
  type        = string
  sensitive   = true
}

variable "vergecloud_endpoint" {
  description = "VergeCloud API base URL, e.g. https://api.vergecloud.com"
  type        = string
}

provider "vergecloud" {
  endpoint = var.vergecloud_endpoint
  api_key  = var.vergecloud_api_key
}

# Look up a domain already added to the account
data "vergecloud_domains" "example" {
  domain = "example.com"
}

# Create a DNS record
resource "vergecloud_dns_records" "www" {
  domain = data.vergecloud_domains.example.domain
  name   = "www"
  type   = "a"
  a      = [{ ip = "192.0.2.1" }]
  ttl    = 300
  cloud  = true
}
