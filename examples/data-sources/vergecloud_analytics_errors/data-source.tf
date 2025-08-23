terraform {
  required_providers {
    vergecloud = {
      source = "vergecloud/vergecloud"
    }
  }
}

provider "vergecloud" {
  # Configuration options
}

# Get error analytics for a domain
data "vergecloud_analytics_errors" "example" {
  domain_name = "example.com"
  from        = "2023-01-01T00:00:00Z"
  to          = "2023-01-31T23:59:59Z"
}

# Get response time analytics
data "vergecloud_analytics_response_time" "example" {
  domain_name = "example.com"
  from        = "2023-01-01T00:00:00Z"
  to          = "2023-01-31T23:59:59Z"
}

# Get visitor analytics
data "vergecloud_analytics_visitors" "example" {
  domain_name = "example.com"
  from        = "2023-01-01T00:00:00Z"
  to          = "2023-01-31T23:59:59Z"
}

# Get usage tracking data
data "vergecloud_usage_tracking" "example" {
  period = "current"
}

# Output analytics data
output "total_errors" {
  description = "Total number of errors in the period"
  value       = data.vergecloud_analytics_errors.example.statistics.total_errors
}

output "top_error_code" {
  description = "Most common error status code"
  value       = data.vergecloud_analytics_errors.example.statistics.top_error
}

output "average_response_time" {
  description = "Average response time in milliseconds"
  value       = data.vergecloud_analytics_response_time.example.statistics.overall_average
}

output "total_visitors" {
  description = "Total unique visitors"
  value       = data.vergecloud_analytics_visitors.example.statistics.total_unique_visitors
}

output "top_countries" {
  description = "Top countries by visitor count"
  value       = data.vergecloud_analytics_visitors.example.top_countries
}

output "current_usage" {
  description = "Current usage metrics"
  value       = data.vergecloud_usage_tracking.example.usage
}

output "usage_limits" {
  description = "Usage limits for current plan"
  value       = data.vergecloud_usage_tracking.example.limits
}
