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

# Create an organization first
resource "vergecloud_organization" "example" {
  name        = "Example Organization"
  description = "Example organization for testing"
}

# Organization admin member
resource "vergecloud_organization_member" "admin" {
  organization_id = vergecloud_organization.example.id
  email           = "admin@example.com"
  roles           = ["admin"]
  scope           = "organization"
}

# Organization member with viewer role
resource "vergecloud_organization_member" "viewer" {
  organization_id = vergecloud_organization.example.id
  email           = "viewer@example.com"
  roles           = ["viewer"]
  scope           = "organization"
}

# Domain-scoped member with specific domain access
resource "vergecloud_organization_member" "domain_admin" {
  organization_id = vergecloud_organization.example.id
  email           = "domain-admin@example.com"
  roles           = ["admin"]
  scope           = "domain"
  domains         = ["example.com", "api.example.com"]
}

# Member with multiple roles
resource "vergecloud_organization_member" "multi_role" {
  organization_id = vergecloud_organization.example.id
  email           = "multi-role@example.com"
  roles           = ["member", "viewer"]
  scope           = "organization"
}

# Domain-specific member for staging environment
resource "vergecloud_organization_member" "staging_member" {
  organization_id = vergecloud_organization.example.id
  email           = "staging@example.com"
  roles           = ["member"]
  scope           = "domain"
  domains         = ["staging.example.com", "dev.example.com"]
}
