// Package provider implements the VergeCloud Terraform provider.
package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/models"
)

// FirewallSettingsDataSource provides access to firewall settings for a domain.
type FirewallSettingsDataSource struct {
	client *client.Client
}

// FirewallSettingsDataSourceModel describes the data source data model.
type FirewallSettingsDataSourceModel struct {
	DomainName            types.String `tfsdk:"domain_name"`
	SecurityLevel         types.String `tfsdk:"security_level"`
	ChallengePassage      types.Int64  `tfsdk:"challenge_passage"`
	BrowserIntegrityCheck types.Bool   `tfsdk:"browser_integrity_check"`
	HotlinkProtection     types.Bool   `tfsdk:"hotlink_protection"`
	EmailObfuscation      types.Bool   `tfsdk:"email_obfuscation"`
	ServerSideExcludes    types.Bool   `tfsdk:"server_side_excludes"`
}

// NewFirewallSettingsDataSource creates a new firewall settings data source.
func NewFirewallSettingsDataSource() datasource.DataSource {
	return &FirewallSettingsDataSource{}
}

// SetClient sets the client for the data source.
func (d *FirewallSettingsDataSource) SetClient(client *client.Client) {
	d.client = client
}

// Metadata sets the data source type name.
func (d *FirewallSettingsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_firewall_settings"
}

// Schema defines the schema for the firewall settings data source.
func (d *FirewallSettingsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Fetch firewall settings for a domain.",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				MarkdownDescription: "The domain name to fetch firewall settings for.",
				Required:            true,
			},
			"security_level": schema.StringAttribute{
				MarkdownDescription: "Security level (off, essentially_off, low, medium, high, under_attack).",
				Computed:            true,
			},
			"challenge_passage": schema.Int64Attribute{
				MarkdownDescription: "Challenge passage time in seconds.",
				Computed:            true,
			},
			"browser_integrity_check": schema.BoolAttribute{
				MarkdownDescription: "Whether browser integrity check is enabled.",
				Computed:            true,
			},
			"hotlink_protection": schema.BoolAttribute{
				MarkdownDescription: "Whether hotlink protection is enabled.",
				Computed:            true,
			},
			"email_obfuscation": schema.BoolAttribute{
				MarkdownDescription: "Whether email obfuscation is enabled.",
				Computed:            true,
			},
			"server_side_excludes": schema.BoolAttribute{
				MarkdownDescription: "Whether server side excludes are enabled.",
				Computed:            true,
			},
		},
	}
}

// Configure sets up the data source with the provider client.
func (d *FirewallSettingsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T", req.ProviderData),
		)
		return
	}

	d.client = client
}

// Read fetches firewall settings data.
func (d *FirewallSettingsDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data FirewallSettingsDataSourceModel

	// Read Terraform configuration data into the model
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Build the API path with domain parameter
	path := d.client.BuildPath(
		"/v1/firewall/{domain}/settings", map[string]string{
			"domain": data.DomainName.ValueString(),
		},
	)

	// Make API call to get firewall settings
	var apiResponse struct {
		Body models.FirewallSettings `json:"body"`
	}

	err := d.client.Get(ctx, path, &apiResponse)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read firewall settings, got error: %s", err),
		)
		return
	}

	// Map API response to data source model
	settings := apiResponse.Body
	data.SecurityLevel = types.StringValue(settings.SecurityLevel)
	data.ChallengePassage = types.Int64Value(int64(settings.ChallengePassage))
	data.BrowserIntegrityCheck = types.BoolValue(settings.BrowserIntegrityCheck)
	data.HotlinkProtection = types.BoolValue(settings.HotlinkProtection)
	data.EmailObfuscation = types.BoolValue(settings.EmailObfuscation)
	data.ServerSideExcludes = types.BoolValue(settings.ServerSideExcludes)

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
