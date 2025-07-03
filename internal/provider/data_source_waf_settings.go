// Package provider implements the VergeCloud Terraform provider.
package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

// NewWAFSettingsDataSource creates a new WAF settings data source.
func NewWAFSettingsDataSource() datasource.DataSource {
	return CreateGenericDataSource("waf_settings", "WAF settings data source for VergeCloud CDN")
}
