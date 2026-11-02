variable "vergecloud_endpoint" {
  description = "VergeCloud API base URL"
  type        = string
  default     = "https://api.vergecloud.com"
}

variable "vergecloud_api_key" {
  description = "VergeCloud API key"
  type        = string
  sensitive   = true
  default     = ""
}