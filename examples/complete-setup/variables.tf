variable "domain_name" {
  description = "The domain name to manage with VergeCloud"
  type        = string
  default     = "example.com"

  validation {
    condition     = can(regex("^[a-zA-Z0-9][a-zA-Z0-9-]{0,61}[a-zA-Z0-9]\\.[a-zA-Z]{2,}$", var.domain_name))
    error_message = "Domain name must be a valid domain format."
  }
}

variable "origin_ip" {
  description = "Origin server IP address"
  type        = string
  default     = "192.0.2.1"

  validation {
    condition     = can(cidrhost("${var.origin_ip}/32", 0))
    error_message = "Origin IP must be a valid IPv4 address."
  }
}

variable "api_ip" {
  description = "API server IP address"
  type        = string
  default     = "192.0.2.2"

  validation {
    condition     = can(cidrhost("${var.api_ip}/32", 0))
    error_message = "API IP must be a valid IPv4 address."
  }
}

variable "enable_waf" {
  description = "Enable Web Application Firewall"
  type        = bool
  default     = true
}

variable "enable_rate_limiting" {
  description = "Enable rate limiting rules"
  type        = bool
  default     = true
}

variable "enable_load_balancer" {
  description = "Enable load balancer"
  type        = bool
  default     = false
}

variable "enable_health_checks" {
  description = "Enable health checks"
  type        = bool
  default     = true
}

variable "enable_log_forwarding" {
  description = "Enable log forwarding"
  type        = bool
  default     = false
}

variable "blocked_countries" {
  description = "List of country codes to block"
  type        = list(string)
  default     = ["CN", "RU", "KP"]

  validation {
    condition     = alltrue([for country in var.blocked_countries : length(country) == 2])
    error_message = "Country codes must be 2-letter ISO country codes."
  }
}

variable "api_rate_limit" {
  description = "API rate limit (requests per minute)"
  type        = number
  default     = 1000

  validation {
    condition     = var.api_rate_limit > 0 && var.api_rate_limit <= 10000
    error_message = "API rate limit must be between 1 and 10000 requests per minute."
  }
}

variable "login_rate_limit" {
  description = "Login rate limit (attempts per minute)"
  type        = number
  default     = 5

  validation {
    condition     = var.login_rate_limit > 0 && var.login_rate_limit <= 100
    error_message = "Login rate limit must be between 1 and 100 attempts per minute."
  }
}

variable "ssl_certificate_type" {
  description = "Type of SSL certificate to provision"
  type        = string
  default     = "universal"

  validation {
    condition     = contains(["universal", "dedicated", "custom"], var.ssl_certificate_type)
    error_message = "SSL certificate type must be one of: universal, dedicated, custom."
  }
}

variable "dns_ttl" {
  description = "Default TTL for DNS records"
  type        = number
  default     = 300

  validation {
    condition     = var.dns_ttl >= 60 && var.dns_ttl <= 86400
    error_message = "DNS TTL must be between 60 and 86400 seconds."
  }
}

variable "proxy_dns_records" {
  description = "Whether to proxy DNS records through VergeCloud"
  type        = bool
  default     = true
}

variable "environment" {
  description = "Environment name (e.g., production, staging, development)"
  type        = string
  default     = "production"

  validation {
    condition     = contains(["production", "staging", "development", "test"], var.environment)
    error_message = "Environment must be one of: production, staging, development, test."
  }
}

variable "tags" {
  description = "Tags to apply to resources"
  type        = map(string)
  default = {
    "managed-by" = "terraform"
    "provider"   = "vergecloud"
  }
}
