// Package provider implements the VergeCloud Terraform provider.
package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

// NewCacheSettingsDataSource creates a new cache settings data source.
func NewCacheSettingsDataSource() datasource.DataSource {
	return CreateGenericDataSource(
		"cache_settings",
		"Cache settings data source for VergeCloud CDN",
	)
}
