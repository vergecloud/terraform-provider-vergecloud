# Example: Creating various types of DNS records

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

variable "domain_name" {
  description = "Domain name for DNS records"
  type        = string
  default     = "example.com"
}

variable "origin_ip" {
  description = "Origin server IP address"
  type        = string
  default     = "192.0.2.1"
}

# Root domain A record
resource "vergecloud_dns_record" "root" {
  domain_name = var.domain_name
  name        = "@"
  type        = "A"
  content     = var.origin_ip
  ttl         = 300
  proxied     = true
}

# WWW CNAME record
resource "vergecloud_dns_record" "www" {
  domain_name = var.domain_name
  name        = "www"
  type        = "CNAME"
  content     = var.domain_name
  ttl         = 300
  proxied     = true
}

# API subdomain
resource "vergecloud_dns_record" "api" {
  domain_name = var.domain_name
  name        = "api"
  type        = "A"
  content     = "192.0.2.2"
  ttl         = 300
  proxied     = true
}

# Mail MX record
resource "vergecloud_dns_record" "mail" {
  domain_name = var.domain_name
  name        = "@"
  type        = "MX"
  content     = "mail.${var.domain_name}"
  priority    = 10
  ttl         = 3600
  proxied     = false
}

# TXT record for domain verification
resource "vergecloud_dns_record" "verification" {
  domain_name = var.domain_name
  name        = "@"
  type        = "TXT"
  content     = "v=spf1 include:_spf.google.com ~all"
  ttl         = 3600
  proxied     = false
}

# AAAA record for IPv6
resource "vergecloud_dns_record" "ipv6" {
  domain_name = var.domain_name
  name        = "@"
  type        = "AAAA"
  content     = "2001:db8::1"
  ttl         = 300
  proxied     = true
}

# Output record IDs
output "dns_record_ids" {
  description = "Created DNS record IDs"
  value = {
    root         = vergecloud_dns_record.root.id
    www          = vergecloud_dns_record.www.id
    api          = vergecloud_dns_record.api.id
    mail         = vergecloud_dns_record.mail.id
    verification = vergecloud_dns_record.verification.id
    ipv6         = vergecloud_dns_record.ipv6.id
  }
}
