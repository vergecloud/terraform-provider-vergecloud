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
