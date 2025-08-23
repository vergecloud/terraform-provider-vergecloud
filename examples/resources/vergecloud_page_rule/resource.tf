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


resource "vergecloud_page_rule" "example_page_rule" {
  domain_name = "example.com"
  url         = "example.com/static/*"
  status      = true
}
