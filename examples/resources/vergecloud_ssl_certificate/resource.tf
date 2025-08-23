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


resource "vergecloud_ssl_certificate" "example_ssl_certificate" {
  domain_name  = "example.com"
  domain_names = ["example.com", "www.example.com"]
  key_type     = "rsa"
}
