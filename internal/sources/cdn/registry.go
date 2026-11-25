// Package cdn exposes the Terraform resources and data sources
// generated from this source's OpenAPI spec. It does not define a provider;
// internal/provider/provider.go (hand-maintained) imports Resources() and
// DataSources() from every source package and merges them.
package cdn

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/acceleration"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/account_firewall_rules"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/active_health_check"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/advanced_load_balancers"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/caching"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/custom"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/customer_domains"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/ddos"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/dns_records"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/domains"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/firewall"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/global_waf"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/image_resize"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/list"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/load_balancer"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/log_forwarders"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/page_rules"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/rate_limit"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/response_transforms"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/ssl"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/transport_layer_proxies"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/waf"
)

// Resources returns every resource generated for this source.
func Resources() []func() resource.Resource {
	return []func() resource.Resource{
		acceleration.NewAccelerationResource,
		account_firewall_rules.NewAccountFirewallRulesResource,
		active_health_check.NewActiveHealthCheckResource,
		advanced_load_balancers.NewAdvancedLoadBalancersResource,
		caching.NewCachingResource,
		custom.NewCustomPagesResource,
		customer_domains.NewCustomerDomainsResource,
		ddos.NewDdosRulesResource,
		ddos.NewDdosSettingsResource,
		dns_records.NewDnsRecordsResource,
		domains.NewDomainsResource,
		domains.NewDomainsHostHeaderWhitelistsResource,
		firewall.NewFirewallRulesResource,
		firewall.NewFirewallSettingsResource,
		list.NewListsResource,
		list.NewListsItemsResource,
		load_balancer.NewLoadBalancersResource,
		load_balancer.NewLoadBalancersPoolsResource,
		load_balancer.NewLoadBalancersPoolsOriginsResource,
		log_forwarders.NewLogForwardersResource,
		page_rules.NewPageRulesResource,
		rate_limit.NewRateLimitingRulesResource,
		rate_limit.NewRateLimitingSettingsResource,
		response_transforms.NewResponseTransformsResource,
		ssl.NewSslResource,
		ssl.NewSslCertResource,
		transport_layer_proxies.NewTransportLayerProxiesResource,
		waf.NewWafPackagesResource,
		waf.NewWafRulesResource,
		waf.NewWafSettingsResource,
	}
}

// DataSources returns every data source generated for this source.
func DataSources() []func() datasource.DataSource {
	return []func() datasource.DataSource{
		acceleration.NewAccelerationDataSource,
		account_firewall_rules.NewAccountFirewallRulesDataSource,
		active_health_check.NewActiveHealthCheckDataSource,
		advanced_load_balancers.NewAdvancedLoadBalancersDataSource,
		caching.NewCachingDataSource,
		custom.NewCustomPagesDataSource,
		custom.NewCustomPagesFileDataSource,
		customer_domains.NewCustomerDomainsDataSource,
		ddos.NewDdosRulesDataSource,
		ddos.NewDdosSettingsDataSource,
		dns_records.NewDnsRecordsDataSource,
		domains.NewDomainsDataSource,
		firewall.NewFirewallRulesDataSource,
		firewall.NewFirewallSettingsDataSource,
		firewall.NewFirewallTemplatesDataSource,
		global_waf.NewGlobalWafDataSource,
		image_resize.NewImageResizeDataSource,
		list.NewListsDataSource,
		load_balancer.NewLoadBalancersDataSource,
		load_balancer.NewLoadBalancersPoolsDataSource,
		load_balancer.NewLoadBalancersPoolsOriginsDataSource,
		log_forwarders.NewLogForwardersDataSource,
		page_rules.NewPageRulesDataSource,
		rate_limit.NewRateLimitingRulesDataSource,
		rate_limit.NewRateLimitingSettingsDataSource,
		response_transforms.NewResponseTransformsDataSource,
		ssl.NewSslDataSource,
		ssl.NewSslCertDataSource,
		transport_layer_proxies.NewTransportLayerProxiesDataSource,
		waf.NewWafPackagesDataSource,
		waf.NewWafRulesDataSource,
		waf.NewWafSettingsDataSource,
	}
}
