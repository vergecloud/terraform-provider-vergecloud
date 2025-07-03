// Package provider implements the VergeCloud Terraform provider.
package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

// NewCountriesDataSource creates a new countries data source.
func NewCountriesDataSource() datasource.DataSource {
	return CreateGenericDataSource("countries", "Countries data source for VergeCloud CDN")
}
