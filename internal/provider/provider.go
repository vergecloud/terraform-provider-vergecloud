package provider

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/service/advancedlb"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/service/aggregated_reports"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/service/caching"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/service/custom_pages"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/service/customer_domain"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/service/ddos"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/service/delivery"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/service/dns"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/service/dnsmanagement"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/service/domain"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/service/health_check"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/service/loadbalancer"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/service/org_firewall"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/service/reports"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/service/security"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/service/traffic"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/service/transport_layer_proxy"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/service/waf"
)

// Ensure VergeCloudProvider satisfies various provider interfaces.
var _ provider.Provider = &VergeCloudProvider{}

// VergeCloudProvider defines the provider implementation.
type VergeCloudProvider struct {
	// version is set to the provider version on release, "dev" when the
	// provider is built and ran locally, and "test" when running acceptance
	// testing.
	version string
}

// VergeCloudProviderModel describes the provider data model.
type VergeCloudProviderModel struct {
	Endpoint types.String `tfsdk:"endpoint"`
	APIKey   types.String `tfsdk:"api_key"`
}

// Metadata sets the provider type name.
func (p *VergeCloudProvider) Metadata(
	_ context.Context,
	_ provider.MetadataRequest,
	resp *provider.MetadataResponse,
) {
	resp.TypeName = "vergecloud"
	resp.Version = p.version
}

// Schema defines the provider schema.
func (p *VergeCloudProvider) Schema(
	_ context.Context,
	_ provider.SchemaRequest,
	resp *provider.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "The VergeCloud provider manages VergeCloud CDN resources: " +
			"DNS records, page rules and cache settings. Domains are added outside Terraform " +
			"and exposed through read-only data sources.",
		Attributes: map[string]schema.Attribute{
			"endpoint": schema.StringAttribute{
				MarkdownDescription: "VergeCloud API base URL (scheme and host, without the `/cdn/v1` path). " +
					"Can also be set via the `VERGECLOUD_ENDPOINT` environment variable.",
				Optional: true,
			},
			"api_key": schema.StringAttribute{
				MarkdownDescription: "VergeCloud API key sent as the `X-API-Key` header. " +
					"Can also be set via the `VERGECLOUD_API_KEY` environment variable.",
				Optional:  true,
				Sensitive: true,
			},
		},
	}
}

// Configure configures the provider with API credentials and settings.
func (p *VergeCloudProvider) Configure(ctx context.Context, req provider.ConfigureRequest,
	resp *provider.ConfigureResponse,
) {
	var data VergeCloudProviderModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Validate configuration values
	if !p.validateConfigurationValues(&data, resp) {
		return
	}

	// Get configuration values with environment variable fallbacks
	endpoint, apiKey := p.getConfigurationValues(&data)

	// Validate required values are present
	if !p.validateRequiredValues(endpoint, apiKey, resp) {
		return
	}

	// Create and configure client
	p.createAndConfigureClient(endpoint, apiKey, resp)
}

// Resources returns the list of resources supported by this provider.
func (p *VergeCloudProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		// Health Check
		health_check.ActiveHealthCheckResource,
		// Advanced Load Balancing
		advancedlb.AdvancedLoadBalancerResource,
		advancedlb.PoolResource,
		// Caching
		caching.CachePurgeResource,
		caching.PurgeTagsResource,
		// DNS
		dns.DNSRecordResource,
		// Delivery
		delivery.PageRuleResource,
		delivery.CacheSettingsResource,
		// Load balancing
		loadbalancer.LoadBalancerResource,
		loadbalancer.LoadBalancerPoolResource,
		loadbalancer.LoadBalancerOriginResource,
		loadbalancer.LoadBalancerSettingsResource,
		// Security
		security.FirewallRuleResource,
		security.FirewallSettingsResource,
		// WAF
		waf.WafPackageResource,
		waf.WafRuleResource,
		waf.WafSettingsResource,
		// Traffic
		traffic.DdosRuleResource,
		traffic.DdosSettingsResource,
		traffic.HealthCheckResource,
		traffic.RateLimitRuleResource,
		traffic.RateLimitSettingsResource,
	}
}

// DataSources returns the list of data sources supported by this provider.
func (p *VergeCloudProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		// Aggregated Reports (Phase 3)
		aggregated_reports.ReportsAggregatedChartsDataSource,
		aggregated_reports.ReportsAggregatedDetailsDataSource,
		aggregated_reports.ReportsAggregatedFiltersDataSource,
		// Custom Pages (Phase 3)
		custom_pages.CustomPagesShowDataSource,
		custom_pages.CustomPagesFileShowDataSource,
		custom_pages.CustomPagesUpdateDataSource,
		custom_pages.CustomPagesFileDeleteDataSource,
		custom_pages.CustomPagesFileUpdateDataSource,
		// DDoS (Phase 3)
		ddos.DdosRulesIndexDataSource,
		ddos.DdosRulesShowDataSource,
		ddos.DdosSettingsIndexDataSource,
		ddos.DdosReprioritizeDataSource,
		ddos.DdosRulesDestroyDataSource,
		ddos.DdosRulesStoreDataSource,
		ddos.DdosRulesUpdateDataSource,
		ddos.DdosSettingsUpdateDataSource,
		// DNS Management (Phase 3)
		dnsmanagement.DnsRecordsIndexDataSource,
		dnsmanagement.DnsRecordsShowDataSource,
		dnsmanagement.DnsRecordsDestroyDataSource,
		dnsmanagement.DnsRecordsCloudDataSource,
		dnsmanagement.DnsRecordsStoreDataSource,
		dnsmanagement.DnsRecordsUpdateDataSource,
		dnsmanagement.DnsRecordsDnsSecShowDataSource,
		dnsmanagement.DnsRecordsDnsSecUpdateDataSource,
		dnsmanagement.DnsRecordsExportDataSource,
		dnsmanagement.DnsRecordsImportDataSource,
		// Domain (Phase 3)
		domain.DomainsIndexDataSource,
		domain.DomainsStoreDataSource,
		domain.DomainsCloneDataSource,
		domain.DomainsDestroyDataSource,
		domain.DomainsCnameSetupCheckDataSource,
		domain.DomainsCnameSetupDefaultDataSource,
		domain.DomainsCnameSetupResetDataSource,
		domain.DomainsCnameSetupSetDataSource,
		domain.DomainsGlueIpsShowDataSource,
		domain.DomainsNameserversCheckDataSource,
		domain.DomainsNameserversDefaultDataSource,
		domain.DomainsNameserversDeprecatedCheckDataSource,
		domain.RedirectShowDataSource,
		domain.RedirectUpdateDataSource,
		// Transport Layer Proxy (Phase 3)
		transport_layer_proxy.TransportLayerProxiesIndexDataSource,
		transport_layer_proxy.TransportLayerProxiesShowDataSource,
		transport_layer_proxy.TransportLayerProxiesDestroyDataSource,
		transport_layer_proxy.TransportLayerProxiesStoreDataSource,
		transport_layer_proxy.TransportLayerProxiesUpdateDataSource,
		// WAF Enhancement (Phase 3)
		waf.GlobalWafGlobalWafIndexDataSource,
		waf.GlobalWafGlobalWafShowPackageDataSource,
		waf.GlobalWafGlobalWafShowPackageRulesDataSource,
		waf.WafPackagesIndexDataSource,
		waf.WafPackagesShowDataSource,
		waf.WafPackagesDestroyDataSource,
		waf.WafPackagesStoreDataSource,
		waf.WafPackagesUpdateDataSource,
		waf.WafSettingsIndexDataSource,
		waf.WafSettingsUpdateDataSource,
		waf.WafPackageReprioritizeDataSource,
		waf.WafReprioritizeDataSource,
		waf.WafPackagesRulesetsResetDataSource,
		// Health Check
		health_check.ActiveHealthChecksDataSource,
		// Advanced Load Balancing
		advancedlb.AdvancedLoadBalancersDataSource,
		// Caching
		caching.PurgeTagsDataSource,
		// Customer Domains
		customer_domain.CustomerDomainsDataSource,
		// Domains (Phase 1/2)
		domain.DomainDataSourceFactory,
		domain.DomainsDataSourceFactory,
		// DNS
		dns.DNSRecordsDataSource,
		// Delivery
		delivery.PageRulesDataSource,
		delivery.CacheSettingsDataSource,
		// Load balancing
		loadbalancer.LoadBalancerDataSource,
		loadbalancer.LoadBalancersDataSource,
		loadbalancer.LoadBalancerPoolDataSource,
		loadbalancer.LoadBalancerPoolsDataSource,
		loadbalancer.LoadBalancerOriginDataSource,
		loadbalancer.LoadBalancerOriginsDataSource,
		loadbalancer.LoadBalancerSettingsDataSource,
		loadbalancer.LoadBalancerRegionsDataSource,
		// Organization Firewall
		org_firewall.OrgFirewallRulesDataSource,
		org_firewall.OrgFirewallSettingsDataSource,
		// Reports
		reports.AttackReportDataSource,
		reports.DnsReportDataSource,
		reports.ErrorLogDataSource,
		reports.ResponseTimeDataSource,
		reports.StatusCodeReportDataSource,
		reports.TrafficAnalyticsDataSource,
		reports.VisitorAnalyticsDataSource,
		// Security
		security.FirewallRuleDataSource,
		security.FirewallRulesDataSource,
		security.FirewallSettingsDataSource,
		security.FirewallTemplatesDataSource,
		// WAF (Phase 1/2)
		waf.WafPackageDataSource,
		waf.WafPackagesDataSource,
		waf.WafRulesDataSource,
		waf.WafSettingsDataSource,
		waf.WafPresetsDataSource,
		// Traffic
		traffic.DdosRulesDataSource,
		traffic.DdosSettingsDataSource,
		traffic.HealthCheckDataSource,
		traffic.HealthChecksDataSource,
		traffic.HealthCheckRegionsDataSource,
		traffic.HealthCheckZonesDataSource,
		traffic.RateLimitRulesDataSource,
		traffic.RateLimitSettingsDataSource,
	}
}

// validateConfigurationValues checks if configuration values are known.
func (p *VergeCloudProvider) validateConfigurationValues(
	data *VergeCloudProviderModel, resp *provider.ConfigureResponse,
) bool {
	if data.Endpoint.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("endpoint"),
			"Unknown VergeCloud API Endpoint",
			"The provider cannot create the VergeCloud API client as there is an unknown "+
				"configuration value for the VergeCloud API endpoint. Either target apply the source "+
				"of the value first, set the value statically in the configuration, or use the "+
				"VERGECLOUD_ENDPOINT environment variable.",
		)
	}

	if data.APIKey.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("api_key"),
			"Unknown VergeCloud API Key",
			"The provider cannot create the VergeCloud API client as there is an unknown "+
				"configuration value for the VergeCloud API key. Either target apply the source "+
				"of the value first, set the value statically in the configuration, or use the "+
				"VERGECLOUD_API_KEY environment variable.",
		)
	}

	return !resp.Diagnostics.HasError()
}

// New creates a new instance of the VergeCloud provider.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &VergeCloudProvider{
			version: version,
		}
	}
}

// getConfigurationValues extracts configuration values with environment variable fallbacks.
func (p *VergeCloudProvider) getConfigurationValues(
	data *VergeCloudProviderModel,
) (endpoint, apiKey string) {
	endpoint = data.Endpoint.ValueString()
	apiKey = data.APIKey.ValueString()

	// Default values to environment variables, but override
	// with Terraform configuration value if set.
	if endpoint == "" {
		endpoint = os.Getenv("VERGECLOUD_ENDPOINT")
	}

	if apiKey == "" {
		apiKey = os.Getenv("VERGECLOUD_API_KEY")
	}

	return endpoint, apiKey
}

// validateRequiredValues checks if required configuration values are present.
func (p *VergeCloudProvider) validateRequiredValues(
	endpoint, apiKey string,
	resp *provider.ConfigureResponse,
) bool {
	if endpoint == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("endpoint"),
			"Missing VergeCloud API Endpoint",
			"The provider requires a VergeCloud API endpoint URL. "+
				"Set the endpoint value in the configuration or use the VERGECLOUD_ENDPOINT environment variable. "+
				"If either is already set, ensure the value is not empty.",
		)
	}

	if apiKey == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("api_key"),
			"Missing VergeCloud API Key",
			"The provider requires a VergeCloud API key for authentication. "+
				"Set the api_key value in the configuration or use the VERGECLOUD_API_KEY environment variable. "+
				"If either is already set, ensure the value is not empty.",
		)
	}

	return !resp.Diagnostics.HasError()
}

// createAndConfigureClient creates the API client and makes it available to resources and data sources.
func (p *VergeCloudProvider) createAndConfigureClient(
	endpoint, apiKey string,
	resp *provider.ConfigureResponse,
) {
	// Create a new VergeCloud client using the configuration values
	client, err := client.NewClient(endpoint, apiKey)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Create VergeCloud API Client",
			"An unexpected error occurred when creating the VergeCloud API client. "+
				"If the error is not clear, please contact the provider developers.\n\n"+
				"VergeCloud Client Error: "+err.Error(),
		)

		return
	}

	// Make the VergeCloud client available during DataSource and Resource
	// type Configure methods.
	resp.DataSourceData = client
	resp.ResourceData = client
}
