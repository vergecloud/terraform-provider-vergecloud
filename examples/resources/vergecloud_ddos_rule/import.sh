#!/bin/bash

# Import DDoS rule for a domain
# Format: domain_name:ddos_rule_id
terraform import vergecloud_ddos_rule.example "example.com:ddos-rule-123"
