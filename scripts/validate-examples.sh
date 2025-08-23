#!/bin/bash

# Script to validate Terraform examples with local provider
set -e

echo "Building provider..."
make build

echo "Setting up development overrides..."
mkdir -p dev-overrides
cp terraform-provider-vergecloud dev-overrides/

echo "Validating example Terraform configurations..."

# Create a temporary .terraformrc with absolute path
DEV_OVERRIDES_PATH="$(pwd)/dev-overrides"
cat > examples/.terraformrc.tmp << EOF
provider_installation {
  dev_overrides {
    "vergecloud/vergecloud" = "$DEV_OVERRIDES_PATH"
  }

  # For all other providers, install them directly from their origin provider
  # registries as normal. If you omit this, Terraform will _only_ use
  # the dev_overrides block, and so no other providers will be available.
  direct {}
}
EOF

# Set Terraform CLI config file to use local provider
export TF_CLI_CONFIG_FILE="$(pwd)/examples/.terraformrc.tmp"

# Find all example directories
if [ -d "examples" ]; then
  find examples -name "*.tf" -exec dirname {} \; | sort -u | while read -r dir; do
    echo "Validating $dir"
    cd "$dir"

    # Clean any existing state
    rm -rf .terraform .terraform.lock.hcl

    # When using development overrides, we can skip init and just validate
    # The provider binary will be loaded directly from the override path
    echo "Validating Terraform configuration syntax..."
    terraform validate

    cd - > /dev/null
  done
else
  echo "No examples directory found"
fi

echo "All examples validated successfully!"
