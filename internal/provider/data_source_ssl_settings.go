// Package provider implements the VergeCloud Terraform provider.
package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

// NewSSLSettingsDataSource creates a new SSL settings data source.
func NewSSLSettingsDataSource() datasource.DataSource {
	return CreateGenericDataSource("ssl_settings", "SSL settings data source for VergeCloud CDN")
}
