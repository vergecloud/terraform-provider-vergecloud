// Package provider implements the VergeCloud Terraform provider.
package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

// NewHealthCheckZonesDataSource creates a new health check zones data source.
func NewHealthCheckZonesDataSource() datasource.DataSource {
	return CreateGenericDataSource(
		"health_check_zones",
		"Health check zones data source for VergeCloud CDN",
	)
}
