// Package provider implements the VergeCloud Terraform provider.
package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

// NewFirewallSettingsDataSource creates a new firewall settings data source.
func NewFirewallSettingsDataSource() datasource.DataSource {
	return CreateGenericDataSource(
		"firewall_settings",
		"Firewall settings data source for VergeCloud CDN",
	)
}
