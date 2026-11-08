# VergeCloud Terraform Provider Examples

Examples for the VergeCloud Terraform provider.

## Structure

```
examples/
├── provider/                  # Provider configuration
├── resources/                 # Resource examples
│   ├── vergecloud_dns_record/
│   ├── vergecloud_page_rule/
│   └── vergecloud_cache_settings/
└── data-sources/              # Data source examples
    ├── vergecloud_domain/
    ├── vergecloud_domains/
    ├── vergecloud_dns_records/
    ├── vergecloud_page_rules/
    └── vergecloud_cache_settings/
```

## Usage

Set your credentials, then run `terraform init && terraform apply` in any example directory.

```bash
export VERGECLOUD_API_KEY="your-api-key"
export VERGECLOUD_ENDPOINT="https://api.vergecloud.com"
```

Domains are added outside Terraform, so the provider exposes read-only domain data sources only.
