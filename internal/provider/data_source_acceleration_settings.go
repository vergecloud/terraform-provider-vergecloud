// Package provider implements the VergeCloud Terraform provider.
package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

// NewAccelerationSettingsDataSource creates a new acceleration settings data source.
func NewAccelerationSettingsDataSource() datasource.DataSource {
	return CreateGenericDataSource(
		"acceleration_settings",
		"Acceleration settings data source for VergeCloud CDN",
	)
}
