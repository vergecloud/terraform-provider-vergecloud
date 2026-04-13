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


# Basic custom pages configuration
resource "vergecloud_custom_pages" "example" {
  domain_name = "example.com"

  # Custom 500 error page
  error_500 = {
    type        = "url"
    url         = "https://example.com/errors/500.html"
    status_code = 500
  }

  # Custom firewall error page
  firewall_error = {
    type        = "url"
    url         = "https://example.com/errors/blocked.html"
    status_code = 403
  }

  # Custom rate limit exceeded page
  rate_limit_exceeded = {
    type        = "url"
    url         = "https://example.com/errors/rate-limit.html"
    status_code = 429
  }
}

# Comprehensive custom pages configuration
resource "vergecloud_custom_pages" "comprehensive" {
  domain_name = "example.com"

  # DDoS protection pages
  ddos_captcha = {
    type        = "url"
    url         = "https://example.com/security/captcha.html"
    status_code = 200
  }

  ddos_js = {
    type        = "url"
    url         = "https://example.com/security/js-challenge.html"
    status_code = 200
  }

  # Error pages
  error_500 = {
    type        = "url"
    url         = "https://example.com/errors/500.html"
    status_code = 500
  }

  firewall_error = {
    type        = "url"
    url         = "https://example.com/errors/blocked.html"
    status_code = 403
  }

  # Rate limiting page
  rate_limit_exceeded = {
    type        = "url"
    url         = "https://example.com/errors/rate-limit.html"
    status_code = 429
  }

  # Secure link pages
  secure_link_expired = {
    type        = "url"
    url         = "https://example.com/errors/link-expired.html"
    status_code = 410
  }

  secure_link_invalid = {
    type        = "url"
    url         = "https://example.com/errors/link-invalid.html"
    status_code = 403
  }

  # Maintenance page
  under_construction = {
    type        = "url"
    url         = "https://example.com/maintenance.html"
    status_code = 503
  }

  # WAF protection page
  waf_protection = {
    type        = "url"
    url         = "https://example.com/security/waf-blocked.html"
    status_code = 403
  }
}
