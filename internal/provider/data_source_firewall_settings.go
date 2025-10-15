// Package provider implements the VergeCloud Terraform provider.
package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	vergecloud "github.com/vergecloud/vergecloud-go"
)

// FirewallSettingsDataSource provides access to firewall settings for a domain.
type FirewallSettingsDataSource struct {
	// vergecloud-go SDK client; operations will be migrated to use SDK services.
	client *vergecloud.VergeCloud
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

// Note: legacy SetClient removed. Provider will pass *vergecloud.VergeCloud via Configure.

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

	sdk, ok := req.ProviderData.(*vergecloud.VergeCloud)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *vergecloud.VergeCloud SDK client, got: %T", req.ProviderData),
		)
		return
	}
	d.client = sdk
}

// Read fetches firewall settings data.
func (d *FirewallSettingsDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	// Until the vergecloud-go SDK endpoint for Firewall Settings is finalized, read is not yet implemented.
	resp.Diagnostics.AddError(
		"Firewall Settings Read Pending SDK Migration",
		"This data source is temporarily disabled while migrating to the vergecloud-go SDK. "+
			"Once the SDK endpoints are available, it will be updated to perform actual API calls via the SDK.",
	)
}
