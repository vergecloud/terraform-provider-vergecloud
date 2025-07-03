# Getting Started with VergeCloud Terraform Provider

This guide walks you through setting up your first domain with VergeCloud using Terraform.

## Prerequisites

1. **VergeCloud Account**: Sign up at [VergeCloud](https://vergecloud.com)
2. **API Token**: Generate an API token from your VergeCloud dashboard
3. **Terraform**: Install Terraform >= 1.0
4. **Domain**: Have a domain ready to configure

## Step-by-Step Setup

### 1. Install Terraform

Download and install Terraform from [terraform.io](https://terraform.io/downloads).

### 2. Get Your API Token

1. Log in to your VergeCloud dashboard
2. Navigate to API settings
3. Generate a new API token
4. Save it securely

### 3. Set Environment Variables

```bash
export VERGECLOUD_TOKEN="your-api-token"
export VERGECLOUD_ENDPOINT="https://api.vergecloud.com"
```

### 4. Initialize Terraform

```bash
# Clone or create your Terraform configuration
terraform init
```

### 5. Customize Variables

Edit the variables in `main.tf` or create a `terraform.tfvars` file:

```hcl
domain_name = "yourdomain.com"
origin_ip   = "your.server.ip.address"
```

### 6. Plan and Apply

```bash
# Review what will be created
terraform plan

# Apply the configuration
terraform apply
```

### 7. Update Name Servers

After applying, Terraform will output the name servers. Update your domain's name servers at your domain registrar to point to these VergeCloud name servers.

## What This Creates

- **Domain**: Adds your domain to VergeCloud
- **DNS Records**: Creates A record for root domain and CNAME for www
- **SSL Certificate**: Provisions a universal SSL certificate
- **Security Rule**: Adds basic threat protection

## Next Steps

1. **Wait for DNS Propagation**: Can take up to 24 hours
2. **Verify SSL**: Check that SSL certificate is active
3. **Test Your Site**: Ensure your website loads through VergeCloud
4. **Add More Features**: Explore additional resources like WAF, rate limiting, etc.

## Common Issues

### Domain Not Found
- Ensure the domain is spelled correctly
- Verify you have permission to manage the domain

### SSL Certificate Pending
- SSL certificates can take a few minutes to provision
- Ensure DNS records are properly configured

### DNS Not Resolving
- Check that name servers are updated at your registrar
- Allow time for DNS propagation

## Additional Resources

- [VergeCloud Documentation](https://docs.vergecloud.com)
- [Terraform VergeCloud Provider Docs](https://registry.terraform.io/providers/vergecloud/vergecloud)
- [Complete Setup Example](../complete-setup/)

## Support

If you encounter issues:
1. Check the [troubleshooting guide](../../troubleshooting/)
2. Review the [provider documentation](https://registry.terraform.io/providers/vergecloud/vergecloud)
3. Open an issue on [GitHub](https://github.com/vergecloud/terraform-provider-vergecloud/issues)
