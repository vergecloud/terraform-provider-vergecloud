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
  # VERGECLOUD_TOKEN
  # VERGECLOUD_ENDPOINT
}


data "vergecloud_waf_packages" "example_waf_packages" {
  domain_name = "example.com"
}
