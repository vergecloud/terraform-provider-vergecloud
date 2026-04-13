# Getting Started with VergeCloud Terraform Provider
# This example shows the basic setup for a new domain

terraform {
  required_version = ">= 1.0"
  required_providers {
    vergecloud = {
      source  = "vergecloud/vergecloud"
      version = "~> 1.0"
    }
  }
}

# Configure the VergeCloud Provider
provider "vergecloud" {
  # Recommended: Use environment variables for authentication
  # VERGECLOUD_API_KEY="your-api-key"
  # VERGECLOUD_ENDPOINT="https://api.vergecloud.com"

  # Alternative: Configure directly (not recommended for production)
  # api_key  = var.vergecloud_api_key
  # endpoint = "https://api.vergecloud.com"
}

# Variables for customization
variable "domain_name" {
  description = "Your domain name"
  type        = string
  default     = "example.com"
}

variable "origin_ip" {
  description = "Your origin server IP address"
  type        = string
  default     = "192.0.2.1"
}

# Step 1: Create a domain
resource "vergecloud_domain" "main" {
  name        = var.domain_name
  domain_type = "full"
}

# Step 2: Create basic DNS records
resource "vergecloud_dns_record" "root" {
  domain_name = vergecloud_domain.main.name
  name        = "@"
  type        = "A"
  content     = var.origin_ip
  ttl         = 300
  proxied     = true
}

resource "vergecloud_dns_record" "www" {
  domain_name = vergecloud_domain.main.name
  name        = "www"
  type        = "CNAME"
  content     = var.domain_name
  ttl         = 300
  proxied     = true
}

# Step 3: Enable SSL certificate
resource "vergecloud_ssl_certificate" "main" {
  domain_name  = vergecloud_domain.main.name
  domain_names = [var.domain_name, "www.${var.domain_name}"]
  key_type     = "rsa"
}

# Step 4: Add basic security
resource "vergecloud_firewall_rule" "block_threats" {
  domain_name = vergecloud_domain.main.name
  name        = "Block High Threat Traffic"
  filter_expr = "(cf.threat_score gt 15)"
  action      = "block"
  is_enabled  = true
  priority    = 1
  note        = "Block traffic with high threat score"
}

# Outputs
output "domain_id" {
  description = "The domain ID"
  value       = vergecloud_domain.main.id
}

output "name_servers" {
  description = "Update your domain's name servers to these values"
  value       = vergecloud_domain.main.name_servers
}

output "ssl_certificate_active" {
  description = "Whether SSL certificate is active"
  value       = vergecloud_ssl_certificate.main.active
}

output "next_steps" {
  description = "Next steps to complete setup"
  value = [
    "1. Update your domain's name servers to: ${join(", ", vergecloud_domain.main.name_servers)}",
    "2. Wait for DNS propagation (up to 24 hours)",
    "3. Verify SSL certificate is active",
    "4. Test your website through VergeCloud"
  ]
}
