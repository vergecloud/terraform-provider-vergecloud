#!/usr/bin/env bash
set -euo pipefail

# Import existing VergeCloud resources into the minimal example's Terraform state.
# Usage:
#   ./import.sh <domain> [record_id]
#
# Examples:
#   ./import.sh example.com
#   ./import.sh example.com rec_1234567890
#
# This script assumes the resource addresses in examples/minimal/main.tf are:
#   - vergecloud_domain.this
#   - vergecloud_dns_record.www

if [[ ${1:-} == "" ]]; then
  echo "Usage: $0 <domain> [record_id]"
  exit 1
fi

DOMAIN="$1"
RECORD_ID="${2:-}"

echo "Importing domain: $DOMAIN"
terraform import vergecloud_domain.this "$DOMAIN"

if [[ -n "$RECORD_ID" ]]; then
  echo "Importing DNS record: $DOMAIN:$RECORD_ID"
  terraform import vergecloud_dns_record.www "$DOMAIN:$RECORD_ID"
else
  echo "No record_id provided. Skipping DNS record import."
  echo "Hint: To discover record IDs, add this data source to main.tf and run 'terraform plan':"
  echo ""
  echo "data \"vergecloud_dns_records\" \"all\" {"
  echo "  domain_name = \"$DOMAIN\""
  echo "}"
  echo "output \"dns_record_ids\" {"
  echo "  value = [for r in data.vergecloud_dns_records.all.records : r.id]"
  echo "}"
fi

echo "Done."