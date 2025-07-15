# Basic DDoS protection configuration
resource "vergecloud_ddos_settings" "example" {
  domain_name     = "example.com"
  is_enabled      = true
  protection_mode = "protect"
  https_only      = false
  ttl             = 300
  captcha_service = "recaptcha"
}

# Advanced DDoS protection with custom captcha
resource "vergecloud_ddos_settings" "advanced" {
  domain_name     = "example.com"
  is_enabled      = true
  protection_mode = "protect"
  https_only      = true
  ttl             = 600
  captcha_service = "hcaptcha"
  site_key        = var.hcaptcha_site_key
  secret_key      = var.hcaptcha_secret_key
}

# DDoS protection with CORS configuration
resource "vergecloud_ddos_settings" "with_cors" {
  domain_name           = "api.example.com"
  is_enabled            = true
  protection_mode       = "protect"
  access_origin         = "https://app.example.com"
  access_methods        = ["GET", "POST", "PUT", "DELETE", "OPTIONS"]
  access_headers        = "Content-Type,Authorization,X-Requested-With"
  access_expose_headers = "X-Total-Count,X-Rate-Limit"
  access_credentials    = "true"
}
