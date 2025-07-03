// Package provider implements the VergeCloud Terraform provider.
package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

// NewFirewallRulesDataSource creates a new firewall rules data source.
func NewFirewallRulesDataSource() datasource.DataSource {
	return CreateGenericDataSource(
		"firewall_rules",
		"Firewall rules data source for VergeCloud CDN",
	)
}
