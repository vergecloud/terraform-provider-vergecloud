variable "vergecloud_endpoint" {
  description = "VergeCloud API base URL (scheme + host, without /cdn/v1)"
  type        = string
  default     = "https://api.vergecloud.com"
}

variable "vergecloud_api_key" {
  description = "VergeCloud API key. Leave empty to read VERGECLOUD_API_KEY from the environment."
  type        = string
  sensitive   = true
  default     = ""
}

variable "domain_name" {
  description = "Domain already added to your VergeCloud account"
  type        = string
  default     = "sajad.run.place"
}

variable "record_ip" {
  description = "IPv4 address used for the A record on the smoke subdomain"
  type        = string
  default     = "192.0.2.10" # TEST-NET-1, documentation range
}

variable "manage_cache_settings" {
  description = "When true, PATCH the live cache settings for the whole domain"
  type        = bool
  default     = false
}

variable "manage_load_balancer_settings" {
  description = "When true, manage load balancer global settings"
  type        = bool
  default     = false
}

variable "manage_firewall_settings" {
  description = "When true, manage firewall global settings"
  type        = bool
  default     = false
}

variable "manage_waf_settings" {
  description = "When true, manage WAF global settings"
  type        = bool
  default     = false
}

variable "manage_rate_limit_settings" {
  description = "When true, manage rate limit global settings"
  type        = bool
  default     = false
}

variable "manage_ddos_settings" {
  description = "When true, manage DDoS protection global settings"
  type        = bool
  default     = false
}

# --- Data source query toggles (for dev/testing) ---

variable "query_dns_records" {
  description = "When true, query DNS records data source (may have schema issues on some API versions)"
  type        = bool
  default     = false
}

variable "query_lb_regions" {
  description = "When true, query load balancer regions (may timeout on dev endpoint)"
  type        = bool
  default     = false
}

variable "query_firewall_templates" {
  description = "When true, query firewall templates (may have schema ambiguity on some API versions)"
  type        = bool
  default     = false
}

variable "query_waf_presets" {
  description = "When true, query WAF presets (may timeout on dev endpoint)"
  type        = bool
  default     = false
}

variable "query_health_check_zones" {
  description = "When true, query health check zones (endpoint does not exist on dev)"
  type        = bool
  default     = false
}

variable "query_domain" {
  description = "When true, query domain lookup (may timeout on dev endpoint)"
  type        = bool
  default     = false
}
