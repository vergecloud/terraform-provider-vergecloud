// Package provider implements the VergeCloud Terraform provider.
package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

// NewSSLCertificatesDataSource creates a new SSL certificates data source.
func NewSSLCertificatesDataSource() datasource.DataSource {
	return CreateGenericDataSource(
		"ssl_certificates",
		"SSL certificates data source for VergeCloud CDN",
	)
}
