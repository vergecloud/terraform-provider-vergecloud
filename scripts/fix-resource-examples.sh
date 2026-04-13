#!/bin/bash

# Script to add provider configuration to resource examples that are missing it
set -e

PROVIDER_CONFIG='terraform {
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

'

# List of files that need provider configuration
FILES=(
  "examples/resources/vergecloud_custom_pages/resource.tf"
  "examples/resources/vergecloud_domain/resource.tf"
  "examples/resources/vergecloud_waf_package/resource.tf"
  "examples/resources/vergecloud_ddos_settings/resource.tf"
  "examples/resources/vergecloud_waf_rule/resource.tf"
  "examples/resources/vergecloud_page_rule/resource.tf"
  "examples/resources/vergecloud_dns_record/resource.tf"
  "examples/resources/vergecloud_organization/resource.tf"
  "examples/resources/vergecloud_organization_member/resource.tf"
  "examples/resources/vergecloud_ddos_rule/resource.tf"
  "examples/resources/vergecloud_firewall_rule/resource.tf"
  "examples/resources/vergecloud_load_balancer/resource.tf"
  "examples/resources/vergecloud_ssl_certificate/resource.tf"
)

for file in "${FILES[@]}"; do
  if [ -f "$file" ]; then
    echo "Adding provider configuration to $file"
    # Create a temporary file with provider config + original content
    {
      echo "$PROVIDER_CONFIG"
      cat "$file"
    } > "$file.tmp"
    mv "$file.tmp" "$file"
  fi
done

echo "Provider configurations added to resource examples"
