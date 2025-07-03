// Package provider implements the VergeCloud Terraform provider.
package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

// NewWAFPackagesDataSource creates a new WAF packages data source.
func NewWAFPackagesDataSource() datasource.DataSource {
	return CreateGenericDataSource("waf_packages", "WAF packages data source for VergeCloud CDN")
}
