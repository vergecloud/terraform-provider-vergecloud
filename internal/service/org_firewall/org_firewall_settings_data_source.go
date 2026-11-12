package org_firewall

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
)

var _ datasource.DataSource = &orgFirewallSettingsDataSource{}

func OrgFirewallSettingsDataSource() datasource.DataSource {
	return &orgFirewallSettingsDataSource{}
}

type orgFirewallSettingsDataSource struct {
	client *client.Client
}

type OrgFirewallSettingsDataSourceModel struct {
	ValidDomains []OrgFirewallValidDomain `tfsdk:"valid_domains"`
}

type OrgFirewallValidDomain struct {
	ID   types.String `tfsdk:"id"`
	Name types.String `tfsdk:"name"`
}

func (d *orgFirewallSettingsDataSource) Metadata(
	ctx context.Context,
	req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_org_firewall_settings"
}

func (d *orgFirewallSettingsDataSource) Schema(
	ctx context.Context,
	req datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Query organization-level firewall settings and valid domains",
		Attributes: map[string]schema.Attribute{
			"valid_domains": schema.ListNestedAttribute{
				Computed:            true,
				MarkdownDescription: "List of domains eligible for organization-level firewall rules",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Domain ID",
						},
						"name": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Domain name",
						},
					},
				},
			},
		},
	}
}

func (d *orgFirewallSettingsDataSource) Configure(
	ctx context.Context,
	req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected datasource configuration type",
			fmt.Sprintf(
				"Expected *client.Client, got: %T. Please report this issue to the provider developers.",
				req.ProviderData,
			),
		)
		return
	}

	d.client = client
}

func (d *orgFirewallSettingsDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data OrgFirewallSettingsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, _, err := d.client.SDK().
		OrganizationLevelFirewallAPI.
		AccountFirewallRulesValidDomains(ctx).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading organization firewall settings",
			fmt.Sprintf("Could not read organization firewall settings: %s", err.Error()),
		)
		return
	}

	validDomains := make([]OrgFirewallValidDomain, 0)
	if result.Data != nil {
		for _, domain := range result.Data {
			d := OrgFirewallValidDomain{}
			if domain.Id != nil {
				d.ID = types.StringValue(*domain.Id)
			}
			if domain.Name != nil {
				d.Name = types.StringValue(*domain.Name)
			}
			validDomains = append(validDomains, d)
		}
	}
	data.ValidDomains = validDomains

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
