terraform {
  required_providers {
    vergecloud = {
      source  = "vergecloud/vergecloud"
      version = "~> 1.0"
    }
  }
}

provider "vergecloud" {
  endpoint  = var.vergecloud_endpoint
  api_key   = var.vergecloud_api_key
}