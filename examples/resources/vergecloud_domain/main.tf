# Example: Creating and managing a VergeCloud domain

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

variable "domain_name" {
  description = "Domain name to create"
  type        = string
  default     = "example.com"
}

variable "domain_type" {
  description = "Domain type (full or partial)"
  type        = string
  default     = "full"

  validation {
    condition     = contains(["full", "partial"], var.domain_type)
    error_message = "Domain type must be either 'full' or 'partial'."
  }
}

# Create a new domain
resource "vergecloud_domain" "example" {
  name        = var.domain_name
  domain_type = var.domain_type
}

# Output domain information
output "domain_id" {
  description = "The created domain ID"
  value       = vergecloud_domain.example.id
}

output "domain_status" {
  description = "The domain status"
  value       = vergecloud_domain.example.status
}

output "name_servers" {
  description = "Name servers for the domain"
  value       = vergecloud_domain.example.name_servers
}

output "verification_key" {
  description = "Domain verification key"
  value       = vergecloud_domain.example.verification_key
  sensitive   = true
}
