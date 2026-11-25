package domains

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

var _ datasource.DataSource = &DomainsHostHeaderWhitelistsDataSource{}

func NewDomainsHostHeaderWhitelistsDataSource() datasource.DataSource {
	return &DomainsHostHeaderWhitelistsDataSource{}
}

type DomainsHostHeaderWhitelistsDataSource struct {
	client *client.Client
}

func (d *DomainsHostHeaderWhitelistsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_domains_host_header_whitelists"
}

func (d *DomainsHostHeaderWhitelistsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches a domains_host_header_whitelists data source.",
		Attributes: map[string]schema.Attribute{
			"target_account": schema.StringAttribute{
				Computed:    true,
				Description: "Target CDN organization to allow using this domain as `Host`. Must differ from this domain's owner organization and must be a valid organization identifier. Ignored (with `422` on `domain`) if the domain is globally whitelisted.",
			},
			"globally_whitelisted": schema.BoolAttribute{
				Computed:    true,
				Description: "If true, the domain is on the global allowlist; any organization may use it as HTTP `Host`, and per-organization whitelists are not applied for access checks.",
			},
			"domain": schema.StringAttribute{
				Computed:    true,
				Description: "Domain name",
			},
		},
	}
}

func (d *DomainsHostHeaderWhitelistsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Invalid provider data for domains_host_header_whitelists: %s", err),
		)
		return
	}

	d.client = c
}

func (d *DomainsHostHeaderWhitelistsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	resp.Diagnostics.AddError("Not Supported", "Read is not supported for domains_host_header_whitelists")
}
