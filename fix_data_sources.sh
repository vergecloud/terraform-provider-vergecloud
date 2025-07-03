#!/bin/bash

# List of data source files that need to be updated
files=(
    "data_source_firewall_settings.go"
    "data_source_health_check_zones.go"
    "data_source_load_balancer_regions.go"
    "data_source_load_balancers.go"
    "data_source_rate_limit_settings.go"
    "data_source_ssl_settings.go"
    "data_source_waf_package_details.go"
    "data_source_waf_packages.go"
    "data_source_waf_settings.go"
)

for file in "${files[@]}"; do
    echo "Processing $file..."
    
    # Extract the data source name from filename
    name=$(echo "$file" | sed 's/data_source_//g' | sed 's/.go//g' | sed 's/_/ /g' | sed 's/\b\w/\U&/g')
    
    # Extract the type name (first part before DataSource)
    type_name=$(echo "$file" | sed 's/data_source_//g' | sed 's/.go//g')
    
    echo "Data source name: $name"
    echo "Type name: $type_name"
done
