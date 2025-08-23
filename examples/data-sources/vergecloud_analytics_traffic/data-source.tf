# Example: Using vergecloud data source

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


# Get traffic analytics for the last 7 days
data "vergecloud_analytics_traffic" "last_week" {
  domain_name = "example.com"
  from        = "2024-01-01T00:00:00Z"
  to          = "2024-01-07T23:59:59Z"
}

# Get traffic analytics for the current month
data "vergecloud_analytics_traffic" "current_month" {
  domain_name = "example.com"
  from        = "2024-01-01T00:00:00Z"
  to          = "2024-01-31T23:59:59Z"
}

# Output traffic statistics
output "total_bytes" {
  value = data.vergecloud_analytics_traffic.last_week.statistics.total_bytes
}

output "total_hits" {
  value = data.vergecloud_analytics_traffic.last_week.statistics.total_hits
}

output "cache_ratio" {
  value = data.vergecloud_analytics_traffic.last_week.statistics.cache_ratio
}

# Output chart data for visualization
output "traffic_charts" {
  value = data.vergecloud_analytics_traffic.last_week.charts
}
