# Complete VergeCloud Setup Example

This example demonstrates a comprehensive VergeCloud setup using Terraform, including:

- Domain management
- DNS record configuration
- SSL certificate provisioning
- Security rules (firewall, WAF)
- Performance optimization (page rules, rate limiting)
- Load balancing and health checks
- Log forwarding

## Prerequisites

1. **VergeCloud Account**: You need a VergeCloud account with API access
2. **API Token**: Generate an API token from your VergeCloud dashboard
3. **Terraform**: Install Terraform >= 1.0

## Setup

1. **Clone and Navigate**:
   ```bash
   cd examples/complete-setup
   ```

2. **Configure Environment Variables**:
   ```bash
   export VERGECLOUD_TOKEN="your-api-token"
   export VERGECLOUD_ENDPOINT="https://api.vergecloud.com"
   ```

3. **Customize Variables**:
   ```bash
   cp terraform.tfvars.example terraform.tfvars
   # Edit terraform.tfvars with your specific values
   ```

4. **Initialize Terraform**:
   ```bash
   terraform init
   ```

5. **Plan the Deployment**:
   ```bash
   terraform plan
   ```

6. **Apply the Configuration**:
   ```bash
   terraform apply
   ```

## Configuration

### Required Variables

- `domain_name`: Your domain name (e.g., "example.com")
- `origin_ip`: Your origin server IP address
- `api_ip`: Your API server IP address (if different from origin)

### Optional Variables

- `enable_waf`: Enable Web Application Firewall (default: true)
- `enable_rate_limiting`: Enable rate limiting rules (default: true)
- `enable_load_balancer`: Enable load balancer (default: false)
- `enable_health_checks`: Enable health checks (default: true)
- `enable_log_forwarding`: Enable log forwarding (default: false)
- `blocked_countries`: List of country codes to block (default: ["CN", "RU", "KP"])
- `api_rate_limit`: API rate limit in requests per minute (default: 1000)
- `login_rate_limit`: Login rate limit in attempts per minute (default: 5)

## What This Example Creates

### DNS Records
- Root domain (A record pointing to origin IP)
- www subdomain (CNAME to root domain)
- api subdomain (A record pointing to API IP)
- MX record for email

### Security
- Firewall rules to block traffic from specified countries
- Bot protection rules
- Threat score-based challenges
- WAF package activation

### Performance
- Page rules for static asset caching
- API response caching rules
- Rate limiting for API and login endpoints

### Monitoring
- Health checks for API endpoints
- Optional log forwarding

### SSL/TLS
- Universal SSL certificate provisioning

## Outputs

After successful deployment, you'll get:

- Domain ID and name servers
- SSL certificate ID
- DNS record IDs
- Firewall rule IDs
- Rate limit rule IDs

## Customization

You can customize this example by:

1. **Modifying Variables**: Edit `terraform.tfvars` to change default values
2. **Adding Resources**: Add more DNS records, firewall rules, or other resources
3. **Conditional Resources**: Use the enable_* variables to conditionally create resources
4. **Environment-Specific Configs**: Use different variable files for different environments

## Best Practices

1. **Use Environment Variables**: Store sensitive data like API tokens in environment variables
2. **Version Control**: Don't commit `terraform.tfvars` with sensitive data
3. **State Management**: Use remote state storage for production deployments
4. **Validation**: The example includes input validation for common mistakes
5. **Tagging**: Use consistent tagging for resource management

## Troubleshooting

### Common Issues

1. **Invalid Domain**: Ensure your domain is properly formatted and owned by your account
2. **IP Address Format**: Verify IP addresses are valid IPv4 addresses
3. **Rate Limits**: Check that rate limit values are within acceptable ranges
4. **Country Codes**: Use valid 2-letter ISO country codes

### Debugging

Enable Terraform debugging:
```bash
export TF_LOG=DEBUG
terraform apply
```

### Getting Help

- Check the [VergeCloud Provider Documentation](https://registry.terraform.io/providers/vergecloud/vergecloud/latest/docs)
- Review the [VergeCloud API Documentation](https://docs.vergecloud.com)
- Open an issue in the [provider repository](https://github.com/vergecloud/terraform-provider-vergecloud)

## Cleanup

To remove all created resources:

```bash
terraform destroy
```

**Warning**: This will delete all resources created by this configuration. Make sure you have backups of any important data.
