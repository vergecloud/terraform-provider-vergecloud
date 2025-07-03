# Terraform Provider for VergeCloud

This is a Terraform provider for managing VergeCloud CDN resources.

## Features

The VergeCloud Terraform provider supports managing the following resources:

### Resources
- **Domains** - Manage CDN domains
- **DNS Records** - Manage DNS records for domains
- **Firewall Rules** - Configure firewall rules
- **WAF Packages** - Manage Web Application Firewall packages
- **WAF Rules** - Configure WAF rules
- **SSL Certificates** - Issue and manage SSL certificates
- **Load Balancers** - Configure load balancers
- **Page Rules** - Set up page rules for caching and performance
- **Rate Limit Rules** - Configure rate limiting
- **Health Checks** - Set up health monitoring
- **Log Forwarders** - Configure log forwarding

### Data Sources
- **Domain** - Get information about a specific domain
- **Domains** - List all domains
- **DNS Records** - List DNS records for a domain
- **Firewall Rules** - List firewall rules for a domain
- **WAF Packages** - List WAF packages for a domain
- **SSL Certificates** - List SSL certificates for a domain
- **Load Balancers** - List load balancers for a domain
- **Countries** - Get list of countries for geo-filtering
- **Features** - Get available features for a domain
- **Settings** - Get various settings (firewall, WAF, rate limit, SSL, cache, acceleration)
- **Health Check Zones** - Get available health check zones
- **Load Balancer Regions** - Get available load balancer regions
- **WAF Package Details** - Get detailed information about WAF packages

## Requirements

- [Terraform](https://www.terraform.io/downloads.html) >= 1.0
- [Go](https://golang.org/doc/install) >= 1.21 (for development)

## Installation

### From Terraform Registry (Recommended)

The VergeCloud provider is available on the [Terraform Registry](https://registry.terraform.io/providers/vergecloud/vergecloud).

```hcl
terraform {
  required_providers {
    vergecloud = {
      source  = "vergecloud/vergecloud"
      version = "~> 1.0"
    }
  }
}
```

### Manual Installation (Development)

For development or testing purposes, you can install the provider manually:

## Building the Provider

1. Clone the repository
2. Enter the repository directory
3. Build the provider using the Go `install` command:

```shell
go install
```

## Using the Provider

### Authentication

The provider requires a VergeCloud API token for authentication. You can provide this in several ways:

1. **Environment variable** (recommended):
   ```shell
   export VERGECLOUD_TOKEN="your-api-token"
   export VERGECLOUD_ENDPOINT="https://api.vergecloud.com"
   ```

2. **Provider configuration**:
   ```hcl
   provider "vergecloud" {
     token    = "your-api-token"
     endpoint = "https://api.vergecloud.com"
   }
   ```

### Example Usage

```hcl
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

# Create a domain
resource "vergecloud_domain" "example" {
  name        = "example.com"
  domain_type = "full"
}

# Create a DNS record
resource "vergecloud_dns_record" "www" {
  domain_name = vergecloud_domain.example.name
  name        = "www"
  type        = "A"
  content     = "192.0.2.1"
  ttl         = 300
  proxied     = true
}

# Get domain information
data "vergecloud_domain" "example" {
  name = "example.com"
}
```

## Development

### Prerequisites

- [Go](https://golang.org/doc/install) 1.21+
- [Terraform](https://www.terraform.io/downloads.html) 1.0+

### Building

```shell
make build
```

### Testing

```shell
# Run unit tests
make test

# Run acceptance tests
make testacc
```

### Installing Locally

```shell
make install
```

This will build and install the provider in your local Terraform plugins directory.

### Development Setup

```shell
make dev-setup
```

### Code Formatting and Linting

```shell
# Format code
make fmt

# Run linter
make lint

# Run all checks
make check
```

### Generating Documentation

```shell
make docs
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests for your changes
5. Run the test suite
6. Submit a pull request

## License

This project is licensed under the Mozilla Public License 2.0 - see the [LICENSE](LICENSE) file for details.

## Support

For support and questions, please refer to the VergeCloud documentation or contact VergeCloud support.
