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

func (p *VergeCloudProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "vergecloud"
	resp.Version = p.version
}

func (p *VergeCloudProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"endpoint": schema.StringAttribute{
				MarkdownDescription: "VergeCloud API endpoint URL. Can also be set via the `VERGECLOUD_ENDPOINT` environment variable.",
				Optional:            true,
			},
			"token": schema.StringAttribute{
				MarkdownDescription: "VergeCloud API token for authentication. Can also be set via the `VERGECLOUD_TOKEN` environment variable.",
				Optional:            true,
				Sensitive:           true,
			},
		},
	}
}

func (p *VergeCloudProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var data VergeCloudProviderModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Configuration values are now available.
	endpoint := data.Endpoint.ValueString()
	token := data.Token.ValueString()

	// If practitioner provided a configuration value for any of the
	// attributes, it must be a known value.

	if data.Endpoint.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("endpoint"),
			"Unknown VergeCloud API Endpoint",
			"The provider cannot create the VergeCloud API client as there is an unknown configuration value for the VergeCloud API endpoint. "+
				"Either target apply the source of the value first, set the value statically in the configuration, or use the VERGECLOUD_ENDPOINT environment variable.",
		)
	}

	if data.Token.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("token"),
			"Unknown VergeCloud API Token",
			"The provider cannot create the VergeCloud API client as there is an unknown configuration value for the VergeCloud API token. "+
				"Either target apply the source of the value first, set the value statically in the configuration, or use the VERGECLOUD_TOKEN environment variable.",
		)
	}

	if resp.Diagnostics.HasError() {
		return
	}

	// Default values to environment variables, but override
	// with Terraform configuration value if set.

	if endpoint == "" {
		endpoint = os.Getenv("VERGECLOUD_ENDPOINT")
	}

	if token == "" {
		token = os.Getenv("VERGECLOUD_TOKEN")
	}

	// If any of the expected configurations are missing, return
	// errors with provider-specific guidance.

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

	if resp.Diagnostics.HasError() {
		return
	}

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

func (p *VergeCloudProvider) Resources(ctx context.Context) []func() resource.Resource {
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
	}
}

func (p *VergeCloudProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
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
	}
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &VergeCloudProvider{
			version: version,
		}
	}
}
