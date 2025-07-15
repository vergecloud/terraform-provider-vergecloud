---
page_title: "VergeCloud Provider"
subcategory: ""
description: |-
  The VergeCloud provider is used to interact with VergeCloud resources.
---

# VergeCloud Provider

The VergeCloud provider is used to interact with [VergeCloud](https://vergecloud.com) resources. The provider needs to be configured with the proper credentials before it can be used.

Use the navigation to the left to read about the available resources.

## Example Usage

```terraform
terraform {
  required_providers {
    vergecloud = {
      source  = "vergecloud/vergecloud"
      version = "~> 1.0"
    }
  }
}

# Configure the VergeCloud Provider
provider "vergecloud" {
  api_token = var.vergecloud_api_token
  base_url  = "https://api.vergecloud.com" # Optional, defaults to production API
}

# Create a domain
resource "vergecloud_domain" "example" {
  name = "example.com"
}

# Create a DNS record
resource "vergecloud_dns_record" "www" {
  domain_name = vergecloud_domain.example.name
  name        = "www"
  type        = "A"
  content     = "192.0.2.1"
  ttl         = 300
}
```

## Authentication

The VergeCloud provider offers multiple ways to provide credentials for authentication:

### API Token

The most common way to authenticate is using an API token:

```terraform
provider "vergecloud" {
  api_token = "your-api-token-here"
}
```

### Environment Variables

You can provide your credentials via environment variables:

```bash
export VERGECLOUD_API_TOKEN="your-api-token-here"
export VERGECLOUD_BASE_URL="https://api.vergecloud.com"  # Optional
```

```terraform
provider "vergecloud" {
  # Configuration will be taken from environment variables
}
```

### Configuration File

You can also use a configuration file (not recommended for production):

```terraform
provider "vergecloud" {
  config_file = "~/.vergecloud/config"
}
```

## Configuration Reference

The following arguments are supported in the `provider` block:

* `api_token` - (Optional) The VergeCloud API token. Can also be set via the `VERGECLOUD_API_TOKEN` environment variable.
* `base_url` - (Optional) The base URL for the VergeCloud API. Defaults to `https://api.vergecloud.com`. Can also be set via the `VERGECLOUD_BASE_URL` environment variable.
* `config_file` - (Optional) Path to a configuration file containing credentials.
* `timeout` - (Optional) Timeout for API requests in seconds. Defaults to 30.
* `retry_attempts` - (Optional) Number of retry attempts for failed requests. Defaults to 3.
* `retry_delay` - (Optional) Delay between retry attempts in seconds. Defaults to 1.

## Rate Limiting

The VergeCloud API has rate limits in place. The provider automatically handles rate limiting by:

- Implementing exponential backoff for rate-limited requests
- Respecting the `Retry-After` header when present
- Providing configurable retry attempts and delays

## Error Handling

The provider includes comprehensive error handling:

- **Validation Errors**: Input validation with helpful error messages
- **API Errors**: Structured error responses with troubleshooting guidance
- **Network Errors**: Automatic retry for transient network issues
- **Rate Limiting**: Automatic backoff and retry for rate-limited requests

## Support

For issues with the VergeCloud Terraform provider:

1. Check the [documentation](https://registry.terraform.io/providers/vergecloud/vergecloud/latest/docs)
2. Search existing [GitHub issues](https://github.com/vergecloud/terraform-provider-vergecloud/issues)
3. Create a new issue with detailed information about your problem

For VergeCloud platform issues, contact [VergeCloud Support](https://vergecloud.com/support).
