# Example: Using vergecloud_analytics_attacks data source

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

# Get attack analytics for the last 24 hours
data "vergecloud_analytics_attacks" "last_24h" {
  domain_name = "example.com"
  from        = "2024-01-01T00:00:00Z"
  to          = "2024-01-01T23:59:59Z"
}

# Get attack analytics for the last week
data "vergecloud_analytics_attacks" "last_week" {
  domain_name = "example.com"
  from        = "2024-01-01T00:00:00Z"
  to          = "2024-01-07T23:59:59Z"
}

# Output attack statistics
output "total_attacks" {
  value = data.vergecloud_analytics_attacks.last_24h.statistics.total_attacks
}

output "top_attacks_time" {
  value = data.vergecloud_analytics_attacks.last_24h.statistics.top_attacks
}

# Output attack details for security analysis
output "attack_details" {
  value = data.vergecloud_analytics_attacks.last_24h.details
}

# Output chart data for monitoring dashboards
output "attack_charts" {
  value = data.vergecloud_analytics_attacks.last_week.charts
}
