// Package provider implements the VergeCloud Terraform provider.
package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

// NewFeaturesDataSource creates a new features data source.
func NewFeaturesDataSource() datasource.DataSource {
	return CreateGenericDataSource("features", "Features data source for VergeCloud CDN")
}
