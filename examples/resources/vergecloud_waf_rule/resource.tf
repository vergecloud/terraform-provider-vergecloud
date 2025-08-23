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


resource "vergecloud_waf_rule" "example_waf_rule" {
  domain_name = "example.com"
  rule_id     = "100001"
  action      = "block"
  is_enabled  = true
}
