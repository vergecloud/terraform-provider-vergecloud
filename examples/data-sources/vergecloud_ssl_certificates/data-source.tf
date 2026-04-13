# Example: Using vergecloud data source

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


data "vergecloud_ssl_certificates" "example_ssl_certificates" {
  domain_name = "example.com"
}
