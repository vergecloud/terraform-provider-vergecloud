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
	Token    types.String `tfsdk:"token"`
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
		Attributes: map[string]schema.Attribute{
			"endpoint": schema.StringAttribute{
				MarkdownDescription: "VergeCloud API endpoint URL. Can also be set via the " +
					"`VERGECLOUD_ENDPOINT` environment variable.",
				Optional: true,
			},
			"token": schema.StringAttribute{
				MarkdownDescription: "VergeCloud API token for authentication. Can also be set via the " +
					"`VERGECLOUD_TOKEN` environment variable.",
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
	endpoint, token := p.getConfigurationValues(&data)

	// Validate required values are present
	if !p.validateRequiredValues(endpoint, token, resp) {
		return
	}

	// Create and configure client
	p.createAndConfigureClient(endpoint, token, resp)
}

// Resources returns the list of resources supported by this provider.
func (p *VergeCloudProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewDomainResource,
		NewDNSRecordResource,
		NewFirewallRuleResource,
		NewWAFPackageResource,
		NewWAFRuleResource,
		NewSSLCertificateResource,
		NewLoadBalancerResource,
		NewPageRuleResource,
		NewRateLimitRuleResource,
		NewHealthCheckResource,
		NewLogForwarderResource,
		NewDdosSettingsResource,
		NewDdosRuleResource,
		NewCustomPagesResource,
		NewCachePurgeResource,
		NewOrganizationResource,
		NewOrganizationMemberResource,
		// New user management resources
		NewUserResource,
		NewUserInvitationResource,
		NewMFAEnrollmentResource,
		// New billing resources
		NewSubscriptionResource,
	}
}

// DataSources returns the list of data sources supported by this provider.
func (p *VergeCloudProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewDomainDataSource,
		NewDomainsDataSource,
		NewDNSRecordsDataSource,
		NewFirewallRulesDataSource,
		NewWAFPackagesDataSource,
		NewSSLCertificatesDataSource,
		NewLoadBalancersDataSource,
		NewCountriesDataSource,
		NewFeaturesDataSource,
		NewFirewallSettingsDataSource,
		NewWAFSettingsDataSource,
		NewRateLimitSettingsDataSource,
		NewSSLSettingsDataSource,
		NewCacheSettingsDataSource,
		NewAccelerationSettingsDataSource,
		NewHealthCheckZonesDataSource,
		NewLoadBalancerRegionsDataSource,
		NewWAFPackageDetailsDataSource,
		NewAnalyticsTrafficDataSource,
		NewAnalyticsAttacksDataSource,
		// New analytics data sources
		NewAnalyticsErrorsDataSource,
		NewAnalyticsResponseTimeDataSource,
		NewAnalyticsVisitorsDataSource,
		// New billing data sources
		NewUsageTrackingDataSource,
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

	if data.Token.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("token"),
			"Unknown VergeCloud API Token",
			"The provider cannot create the VergeCloud API client as there is an unknown "+
				"configuration value for the VergeCloud API token. Either target apply the source "+
				"of the value first, set the value statically in the configuration, or use the "+
				"VERGECLOUD_TOKEN environment variable.",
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
) (endpoint, token string) {
	endpoint = data.Endpoint.ValueString()
	token = data.Token.ValueString()

	// Default values to environment variables, but override
	// with Terraform configuration value if set.
	if endpoint == "" {
		endpoint = os.Getenv("VERGECLOUD_ENDPOINT")
	}

	if token == "" {
		token = os.Getenv("VERGECLOUD_TOKEN")
	}

	return endpoint, token
}

// validateRequiredValues checks if required configuration values are present.
func (p *VergeCloudProvider) validateRequiredValues(
	endpoint, token string,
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

	if token == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("token"),
			"Missing VergeCloud API Token",
			"The provider requires a VergeCloud API token for authentication. "+
				"Set the token value in the configuration or use the VERGECLOUD_TOKEN environment variable. "+
				"If either is already set, ensure the value is not empty.",
		)
	}

	return !resp.Diagnostics.HasError()
}

// createAndConfigureClient creates the API client and makes it available to resources and data sources.
func (p *VergeCloudProvider) createAndConfigureClient(
	endpoint, token string,
	resp *provider.ConfigureResponse,
) {
	// Create a new VergeCloud client using the configuration values
	client, err := client.NewClient(endpoint, token)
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
