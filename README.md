# Terraform Provider for VergeCloud

[![Release](https://img.shields.io/github/v/release/vergecloud/terraform-provider-vergecloud)](https://github.com/vergecloud/terraform-provider-vergecloud/releases)
[![Registry](https://img.shields.io/badge/registry-terraform-blue)](https://registry.terraform.io/providers/vergecloud/vergecloud)
[![License](https://img.shields.io/badge/license-MPL--2.0-blue)](LICENSE)
[![Go Report Card](https://goreportcard.com/badge/github.com/vergecloud/terraform-provider-vergecloud)](https://goreportcard.com/report/github.com/vergecloud/terraform-provider-vergecloud)

The official Terraform provider for [VergeCloud](https://vergecloud.com), a comprehensive edge computing and CDN platform. This provider allows you to manage your VergeCloud infrastructure using Infrastructure as Code (IaC) principles.

## 🚀 Features

The VergeCloud Terraform provider supports managing the following resources:

### 📦 Resources
- **🌐 Domains** - Manage CDN domains and domain settings
- **🔗 DNS Records** - Full DNS management (A, AAAA, CNAME, MX, TXT, etc.)
- **🛡️ Firewall Rules** - Configure security rules and access controls
- **🔒 WAF Packages** - Manage Web Application Firewall packages
- **⚡ WAF Rules** - Configure custom WAF rules
- **🔐 SSL Certificates** - Automated SSL/TLS certificate management
- **⚖️ Load Balancers** - Configure load balancing and failover
- **📄 Page Rules** - Set up caching and performance rules
- **🚦 Rate Limit Rules** - Configure rate limiting and DDoS protection
- **💓 Health Checks** - Set up health monitoring and alerts
- **📊 Log Forwarders** - Configure log forwarding and analytics

### 📋 Data Sources
- **🌐 Domain/Domains** - Retrieve domain information
- **🔗 DNS Records** - Query DNS records
- **🛡️ Firewall Rules** - List security rules
- **🔒 WAF Packages** - Query WAF configurations
- **🔐 SSL Certificates** - List SSL certificates
- **⚖️ Load Balancers** - Query load balancer configurations
- **🌍 Countries** - Get available countries for geo-filtering
- **⚙️ Features** - Get available platform features
- **🔧 Settings** - Query various configuration settings
- **🏥 Health Check Zones** - Get available monitoring zones
- **🌎 Load Balancer Regions** - Get available regions

## 📋 Requirements

- [Terraform](https://www.terraform.io/downloads.html) >= 1.0
- [Go](https://golang.org/doc/install) >= 1.21 (for development)
- VergeCloud account with API access

## 📦 Installation

### From Terraform Registry (Recommended)

The VergeCloud provider is available on the [Terraform Registry](https://registry.terraform.io/providers/vergecloud/vergecloud).

```hcl
terraform {
  required_version = ">= 1.0"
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

```bash
# Clone the repository
git clone https://github.com/vergecloud/terraform-provider-vergecloud.git
cd terraform-provider-vergecloud

# Build and install
go install
```

## 🔧 Configuration

### Authentication

The provider requires a VergeCloud API token for authentication. You can obtain an API token from your [VergeCloud Dashboard](https://dashboard.vergecloud.com).

#### Option 1: Environment Variables (Recommended)
```bash
export VERGECLOUD_TOKEN="your-api-token"
export VERGECLOUD_ENDPOINT="https://api.vergecloud.com"
```

#### Option 2: Provider Configuration
```hcl
provider "vergecloud" {
  token    = var.vergecloud_token  # Use variables for sensitive data
  endpoint = "https://api.vergecloud.com"
}
```

#### Option 3: Terraform Variables
```hcl
# variables.tf
variable "vergecloud_token" {
  description = "VergeCloud API token"
  type        = string
  sensitive   = true
}

# terraform.tfvars (don't commit this file)
vergecloud_token = "your-api-token"
```

## 🚀 Quick Start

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
