#!/bin/bash

# Script to add provider configuration to data source examples that are missing it
set -e

PROVIDER_CONFIG='# Example: Using vergecloud data source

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

'

# List of files that need provider configuration
FILES=(
  "examples/data-sources/vergecloud_dns_records/data-source.tf"
  "examples/data-sources/vergecloud_domain/data-source.tf"
  "examples/data-sources/vergecloud_waf_packages/data-source.tf"
  "examples/data-sources/vergecloud_analytics_traffic/data-source.tf"
  "examples/data-sources/vergecloud_domains/data-source.tf"
  "examples/data-sources/vergecloud_firewall_rules/data-source.tf"
  "examples/data-sources/vergecloud_ssl_certificates/data-source.tf"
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

echo "Provider configurations added to data source examples"
