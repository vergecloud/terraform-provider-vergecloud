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


resource "vergecloud_waf_package" "example_waf_package" {
  domain_name = "example.com"
  package_id  = "owasp"
  is_enabled  = true
}
