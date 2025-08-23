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


# Basic organization
resource "vergecloud_organization" "example" {
  name        = "Example Corp"
  description = "Example organization for demonstration"
  website     = "https://example.com"
  industry    = "Technology"
  size        = "medium"
  country     = "US"
}

# Enterprise organization with full configuration
resource "vergecloud_organization" "enterprise" {
  name        = "Enterprise Solutions Inc"
  description = "Large enterprise organization with global presence"
  website     = "https://enterprise-solutions.com"
  industry    = "Financial Services"
  size        = "enterprise"
  country     = "US"
}

# Small startup organization
resource "vergecloud_organization" "startup" {
  name        = "Startup Innovations"
  description = "Fast-growing startup in the AI space"
  website     = "https://startup-innovations.io"
  industry    = "Artificial Intelligence"
  size        = "small"
  country     = "CA"
}
