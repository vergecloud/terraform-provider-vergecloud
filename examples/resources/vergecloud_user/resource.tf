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

# Create a new user
resource "vergecloud_user" "example" {
  name      = "John Doe"
  email     = "john.doe@example.com"
  language  = "en"
  time_zone = "America/New_York"
  theme     = "dark"
}

# Create a user invitation
resource "vergecloud_user_invitation" "example" {
  email                 = "jane.doe@example.com"
  role                  = "admin"
  send_invitation_email = true
}

# Configure MFA for a user
resource "vergecloud_mfa_enrollment" "example" {
  user_id = vergecloud_user.example.id
  type    = "totp"
  enabled = true
}

# Create a subscription
resource "vergecloud_subscription" "example" {
  plan_id              = "plan-premium"
  cancel_at_period_end = false
}

# Output user information
output "user_id" {
  description = "The ID of the created user"
  value       = vergecloud_user.example.id
}

output "user_email" {
  description = "The email of the created user"
  value       = vergecloud_user.example.email
}

output "subscription_id" {
  description = "The ID of the created subscription"
  value       = vergecloud_subscription.example.id
}

output "subscription_status" {
  description = "The status of the subscription"
  value       = vergecloud_subscription.example.status
}
