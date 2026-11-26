package domains

import (
	"context"
	"fmt"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

var _ datasource.DataSource = &DomainsDataSource{}

func NewDomainsDataSource() datasource.DataSource {
	return &DomainsDataSource{}
}

type DomainsDataSource struct {
	client *client.Client
}

func (d *DomainsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_domains"
}

func (d *DomainsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches a domains data source.",
		Attributes: map[string]schema.Attribute{
			"domain": schema.StringAttribute{
				Required:    true,
				Description: "Name of the domain",
			},
			"domain_type": schema.StringAttribute{
				Computed:    true,
				Description: "If you want to register a subdomain, you can use cname setup by sending partial type",
			},
			"import_dns_records": schema.BoolAttribute{
				Computed:    true,
				Description: "If set to true, Automatically creates A records for the root (@) and www, and attempts to detect and add a wildcard (*) record based on DNS resolution.",
			},
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"account_id": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"name": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"custom_ns_limit": schema.Int64Attribute{
				Computed:    true,
				Description: "Maximum number of custom nameservers this domain may store. Defaults to 2. An administrator can raise it; customers cannot change this value. The nameserver list must hold at least 2 entries and at most this limit. ",
			},
			"cname_target": schema.StringAttribute{
				Computed:    true,
				Description: "Current record for CNAME Setup of the domain",
			},
			"custom_cname": schema.StringAttribute{
				Computed:    true,
				Description: "Domain's custom record for CNAME Setup",
			},
			"type": schema.StringAttribute{
				Computed:    true,
				Description: "Partial domain is using CNAME Setup and full domain is using NS Setup",
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"dns_cloud": schema.BoolAttribute{
				Computed:    true,
				Description: "",
			},
			"fingerprint_status": schema.BoolAttribute{
				Computed:    true,
				Description: "",
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"updated_at": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
		},
	}
}

func (d *DomainsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Invalid provider data for domains: %s", err),
		)
		return
	}

	d.client = c
}

func (d *DomainsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config DomainsModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respBody, err := d.client.DoRequest(ctx, "GET", fmt.Sprintf("/domains/%v", url.PathEscape(config.Domain.ValueString())), nil)
	if err != nil {
		resp.Diagnostics.AddError("Error reading domains", err.Error())
		return
	}

	var result map[string]interface{}
	found, err := client.DecodeOne(respBody, true, &result)
	if err != nil {
		resp.Diagnostics.AddError("Error parsing response", err.Error())
		return
	}
	if !found {
		resp.Diagnostics.AddError("Not Found", "The API returned no domains.")
		return
	}

	config.FromReadMap(result, false)

	tflog.Trace(ctx, "read domains data source")
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
