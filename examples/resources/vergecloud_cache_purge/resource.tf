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

# Purge all cache for a domain
resource "vergecloud_cache_purge" "purge_all" {
  domain_name = "example.com"
  purge_type  = "all"
}

# Purge cache by specific URLs
resource "vergecloud_cache_purge" "purge_urls" {
  domain_name = "example.com"
  purge_type  = "urls"
  purge_urls = [
    "https://example.com/api/v1/users",
    "https://example.com/static/css/main.css",
    "https://example.com/images/logo.png"
  ]
}

# Purge cache by tags
resource "vergecloud_cache_purge" "purge_tags" {
  domain_name = "example.com"
  purge_type  = "tags"
  purge_tags = [
    "api",
    "user-data",
    "static-assets"
  ]
}

# Example with lifecycle management
resource "vergecloud_cache_purge" "deployment_purge" {
  domain_name = "example.com"
  purge_type  = "all"

  # Note: In a real scenario, you would trigger this based on resource changes
  # For example: replace_triggered_by = [vergecloud_dns_record.www]
}
