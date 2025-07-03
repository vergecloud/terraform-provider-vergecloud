// Package provider implements the VergeCloud Terraform provider.
package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

// NewRateLimitSettingsDataSource creates a new rate limit settings data source.
func NewRateLimitSettingsDataSource() datasource.DataSource {
	return CreateGenericDataSource(
		"rate_limit_settings",
		"Rate limit settings data source for VergeCloud CDN",
	)
}
