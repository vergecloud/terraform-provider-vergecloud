// Package provider implements the VergeCloud Terraform provider.
package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

// NewLoadBalancersDataSource creates a new load balancers data source.
func NewLoadBalancersDataSource() datasource.DataSource {
	return CreateGenericDataSource(
		"load_balancers",
		"Load balancers data source for VergeCloud CDN",
	)
}
