// Package provider implements the VergeCloud Terraform provider.
package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

// NewLoadBalancerRegionsDataSource creates a new load balancer regions data source.
func NewLoadBalancerRegionsDataSource() datasource.DataSource {
	return CreateGenericDataSource(
		"load_balancer_regions",
		"Load balancer regions data source for VergeCloud CDN",
	)
}
