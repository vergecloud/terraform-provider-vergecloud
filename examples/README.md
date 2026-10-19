# VergeCloud Terraform Provider Examples

This directory contains examples demonstrating how to use the VergeCloud Terraform Provider for various use cases.

## 📁 Directory Structure

```
examples/
├── README.md                    # This file
├── data-sources/               # Examples using data sources
│   ├── vergecloud_domain/      # Single domain data source
│   ├── vergecloud_domains/     # Multiple domains data source
│   └── vergecloud_dns_records/ # DNS records data source
├── resources/                  # Examples creating resources
│   ├── vergecloud_domain/      # Domain management
│   ├── vergecloud_dns_record/  # DNS record management
│   └── vergecloud_firewall_rule/ # Firewall rules
├── guides/                     # Step-by-step guides
│   ├── getting-started/        # Basic setup guide
│   └── complete-setup/         # Comprehensive example
└── use-cases/                  # Real-world scenarios
    ├── static-website/         # Static website hosting
    ├── api-backend/           # API backend protection
    └── multi-environment/     # Multiple environments
```

## 🚀 Quick Start

### Prerequisites

1. **VergeCloud Account**: [Sign up](https://vergecloud.com) for a VergeCloud account
2. **API key**: Create an API key in your VergeCloud dashboard (used as `X-API-Key`)
3. **Terraform**: Install [Terraform](https://terraform.io/downloads) >= 1.0

### Basic Setup

1. **Set Environment Variables**:
   ```bash
   export VERGECLOUD_API_KEY="your-api-key"
   export VERGECLOUD_ENDPOINT="https://api.vergecloud.com"
   ```

2. **Choose an Example**:
   ```bash
   cd examples/guides/getting-started
   ```

3. **Initialize and Apply**:
   ```bash
   terraform init
   terraform plan
   terraform apply
   ```

## 📚 Examples by Category

### 🔍 Data Sources

Learn how to query existing VergeCloud resources:

- **[vergecloud_domain](data-sources/vergecloud_domain/)** - Get information about a specific domain
- **[vergecloud_domains](data-sources/vergecloud_domains/)** - List all domains in your account
- **[vergecloud_dns_records](data-sources/vergecloud_dns_records/)** - Query DNS records for a domain

### 🏗️ Resources

Examples for creating and managing VergeCloud resources:

- **[vergecloud_domain](resources/vergecloud_domain/)** - Create and manage domains
- **[vergecloud_dns_record](resources/vergecloud_dns_record/)** - Manage DNS records (A, CNAME, MX, TXT, etc.)
- **[vergecloud_firewall_rule](resources/vergecloud_firewall_rule/)** - Configure security rules

### 📖 Guides

Step-by-step tutorials for common scenarios:

- **[Getting Started](guides/getting-started/)** - Basic domain setup
- **[Complete Setup](complete-setup/)** - Comprehensive configuration with all features

### 🎯 Use Cases

Real-world scenarios and patterns:

- **Static Website** - Host a static website with CDN and SSL
- **API Backend** - Protect and accelerate API endpoints
- **Multi-Environment** - Manage development, staging, and production

## 🛠️ Common Patterns

### Authentication

All examples support multiple authentication methods:

```hcl
# Method 1: Environment Variables (Recommended)
provider "vergecloud" {
  # Uses VERGECLOUD_API_KEY and VERGECLOUD_ENDPOINT
}

# Method 2: Direct Configuration
provider "vergecloud" {
  api_key  = var.vergecloud_api_key
  endpoint = "https://api.vergecloud.com"
}
```

### Variable Management

Use `terraform.tfvars` for customization:

```hcl
# terraform.tfvars
domain_name = "yourdomain.com"
origin_ip   = "192.0.2.1"
environment = "production"
```

### Resource Dependencies

Examples show proper resource dependencies:

```hcl
# Domain must exist before DNS records
resource "vergecloud_domain" "example" {
  name = "example.com"
}

resource "vergecloud_dns_record" "www" {
  domain_name = vergecloud_domain.example.name
  # ... other configuration
}
```

## 🔧 Configuration Tips

### 1. Use Variables

Make your configurations reusable:

```hcl
variable "domain_name" {
  description = "Domain to manage"
  type        = string
}

variable "environment" {
  description = "Environment (dev/staging/prod)"
  type        = string
  default     = "dev"
}
```

### 2. Add Validation

Prevent common mistakes:

```hcl
variable "domain_name" {
  type = string
  validation {
    condition     = can(regex("^[a-zA-Z0-9][a-zA-Z0-9-]{0,61}[a-zA-Z0-9]\\.[a-zA-Z]{2,}$", var.domain_name))
    error_message = "Domain name must be valid."
  }
}
```

### 3. Use Outputs

Share information between configurations:

```hcl
output "domain_id" {
  description = "The domain ID"
  value       = vergecloud_domain.example.id
}
```

## 🚨 Best Practices

### Security

- ✅ Use environment variables for API keys
- ✅ Never commit sensitive data to version control
- ✅ Use Terraform state encryption
- ✅ Implement least-privilege access

### Layout

- ✅ Use consistent naming conventions
- ✅ Group related resources in modules
- ✅ Document your configurations
- ✅ Use version constraints for providers

### Testing

- ✅ Use `terraform plan` before applying
- ✅ Test in non-production environments first
- ✅ Validate configurations with `terraform validate`
- ✅ Use `terraform fmt` for consistent formatting

## 🆘 Troubleshooting

### Common Issues

1. **Authentication Errors**
   - Verify the API key is correct
   - Check environment variables are set
   - Ensure the key has required permissions

2. **Domain Not Found**
   - Verify domain spelling
   - Check domain ownership
   - Ensure domain is added to VergeCloud

3. **DNS Propagation**
   - Allow up to 24 hours for DNS changes
   - Use DNS checking tools to verify
   - Check name server configuration

### Getting Help

- 📖 [Provider Documentation](https://registry.terraform.io/providers/vergecloud/vergecloud)
- 🐛 [Report Issues](https://github.com/vergecloud/terraform-provider-vergecloud/issues)
- 💬 [Community Forum](https://community.vergecloud.com)
- 📧 [Support](mailto:support@vergecloud.com)

## 🤝 Contributing

Found an issue or want to add an example?

1. Fork the repository
2. Create a feature branch
3. Add your example with documentation
4. Submit a pull request

### Example Guidelines

- Include a README.md explaining the example
- Use clear variable names and descriptions
- Add validation where appropriate
- Include outputs for important values
- Test the example before submitting

## 📄 License

These examples are provided under the same license as the VergeCloud Terraform Provider. See [LICENSE](../LICENSE) for details.
