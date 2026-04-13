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


resource "vergecloud_load_balancer" "example_load_balancer" {
  domain_name = "example.com"
  name        = "api-lb"
  description = "Example load balancer"
  enabled     = true
  region      = "us-east-1"

  origins {
    name    = "origin1"
    address = "192.168.1.1"
    weight  = 1
    enabled = true
  }

  health_check {
    enabled  = true
    path     = "/health"
    interval = 30
    timeout  = 5
    retries  = 3
  }
}
