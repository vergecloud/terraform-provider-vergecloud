# Changelog

All notable changes to the VergeCloud Terraform Provider will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Initial implementation of VergeCloud Terraform Provider
- Support for domain management
- DNS record management capabilities
- Firewall rule configuration
- WAF (Web Application Firewall) package and rule management
- SSL certificate management
- Load balancer configuration
- Page rule management
- Rate limiting rule configuration
- Health check monitoring
- Log forwarding configuration
- Comprehensive data sources for all resources
- Support for importing existing resources
- Proper error handling and logging
- Complete documentation generation

### Features
- **Domain Management**: Create, read, update, and delete domains
- **DNS Records**: Full CRUD operations for DNS records (A, AAAA, CNAME, MX, TXT, etc.)
- **Security**: Firewall rules and WAF configuration
- **Performance**: Load balancing and caching configuration
- **Monitoring**: Health checks and log forwarding
- **SSL/TLS**: Certificate management and SSL settings

### Technical Details
- Built with Terraform Plugin Framework v6.0
- Follows HashiCorp provider development best practices
- Comprehensive test coverage
- Automated CI/CD pipeline with GitHub Actions
- GPG-signed releases for security
- Cross-platform support (Linux, macOS, Windows, FreeBSD)

### Data Sources
- `vergecloud_domain` - Single domain information
- `vergecloud_domains` - List all domains
- `vergecloud_dns_records` - DNS records for a domain
- `vergecloud_firewall_rules` - Firewall rules for a domain
- `vergecloud_waf_packages` - Available WAF packages
- `vergecloud_waf_package_details` - Detailed WAF package information
- `vergecloud_ssl_certificates` - SSL certificates for a domain
- `vergecloud_load_balancers` - Load balancers for a domain
- `vergecloud_countries` - Available countries for geo-targeting
- `vergecloud_features` - Available platform features
- `vergecloud_firewall_settings` - Firewall configuration options
- `vergecloud_waf_settings` - WAF configuration options
- `vergecloud_rate_limit_settings` - Rate limiting options
- `vergecloud_ssl_settings` - SSL configuration options
- `vergecloud_cache_settings` - Cache configuration options
- `vergecloud_acceleration_settings` - Performance acceleration options
- `vergecloud_health_check_zones` - Available health check zones
- `vergecloud_load_balancer_regions` - Available load balancer regions

### Resources
- `vergecloud_domain` - Domain management
- `vergecloud_dns_record` - DNS record management
- `vergecloud_firewall_rule` - Firewall rule configuration
- `vergecloud_waf_package` - WAF package management
- `vergecloud_waf_rule` - WAF rule configuration
- `vergecloud_ssl_certificate` - SSL certificate management
- `vergecloud_load_balancer` - Load balancer configuration
- `vergecloud_page_rule` - Page rule management
- `vergecloud_rate_limit_rule` - Rate limiting configuration
- `vergecloud_health_check` - Health check monitoring
- `vergecloud_log_forwarder` - Log forwarding configuration

## [1.0.0] - TBD

### Added
- Initial stable release of VergeCloud Terraform Provider
- Full feature parity with VergeCloud API
- Production-ready implementation
- Comprehensive documentation
- Example configurations
- Migration guides

---

## Release Process

This project follows semantic versioning:
- **MAJOR** version for incompatible API changes
- **MINOR** version for backwards-compatible functionality additions
- **PATCH** version for backwards-compatible bug fixes

### Pre-release versions
- **alpha** - Early development versions with potential breaking changes
- **beta** - Feature-complete versions undergoing testing
- **rc** - Release candidates ready for production testing

### Release Notes
Each release includes:
- Summary of changes
- Breaking changes (if any)
- Migration instructions (if needed)
- Known issues
- Contributors acknowledgment

For detailed release information, see the [GitHub Releases](https://github.com/vergecloud/terraform-provider-vergecloud/releases) page.
