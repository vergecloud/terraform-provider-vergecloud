package org_firewall

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
)

var _ datasource.DataSource = &orgFirewallRulesDataSource{}

func OrgFirewallRulesDataSource() datasource.DataSource {
	return &orgFirewallRulesDataSource{}
}

type orgFirewallRulesDataSource struct {
	client *client.Client
}

type OrgFirewallRulesDataSourceModel struct {
	Items []OrgFirewallRuleItem `tfsdk:"items"`
}

type OrgFirewallRuleItem struct {
	ID            types.String `tfsdk:"id"`
	Name          types.String `tfsdk:"name"`
	FilterExpr    types.String `tfsdk:"filter_expr"`
	Action        types.String `tfsdk:"action"`
	Priority      types.Int32  `tfsdk:"priority"`
	IsEnabled     types.Bool   `tfsdk:"is_enabled"`
	Note          types.String `tfsdk:"note"`
	ActionDetails types.String `tfsdk:"action_details"`
}

func (d *orgFirewallRulesDataSource) Metadata(
	ctx context.Context,
	req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_org_firewall_rules"
}

func (d *orgFirewallRulesDataSource) Schema(
	ctx context.Context,
	req datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Query organization-level firewall rules",
		Attributes: map[string]schema.Attribute{
			"items": schema.ListNestedAttribute{
				Computed:            true,
				MarkdownDescription: "List of organization firewall rules",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Rule ID",
						},
						"name": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Rule name",
						},
						"filter_expr": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Wireshark-like filter expression",
						},
						"action": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Rule action",
						},
						"priority": schema.Int32Attribute{
							Computed:            true,
							MarkdownDescription: "Rule priority",
						},
						"is_enabled": schema.BoolAttribute{
							Computed:            true,
							MarkdownDescription: "Whether rule is enabled",
						},
						"note": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Rule note",
						},
						"action_details": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Action details as JSON string",
						},
					},
				},
			},
		},
	}
}

func (d *orgFirewallRulesDataSource) Configure(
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

func (d *orgFirewallRulesDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data OrgFirewallRulesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, _, err := d.client.SDK().
		OrganizationLevelFirewallAPI.
		AccountFirewallRulesIndex(ctx).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading organization firewall rules",
			fmt.Sprintf("Could not read organization firewall rules: %s", err.Error()),
		)
		return
	}

	items := make([]OrgFirewallRuleItem, 0)
	if result.Data != nil {
		for _, item := range result.Data {
			rule := OrgFirewallRuleItem{}
			if item.Id != nil {
				rule.ID = types.StringValue(*item.Id)
			}
			if item.Name != nil {
				rule.Name = types.StringValue(*item.Name)
			}
			if item.FilterExpr != nil {
				rule.FilterExpr = types.StringValue(*item.FilterExpr)
			}
			if item.Action != nil {
				rule.Action = types.StringValue(*item.Action)
			}
			if item.Priority != nil {
				rule.Priority = types.Int32Value(*item.Priority)
			}
			if item.IsEnabled != nil {
				rule.IsEnabled = types.BoolValue(*item.IsEnabled)
			}
			if item.Note != nil {
				rule.Note = types.StringValue(*item.Note)
			}
			if item.ActionDetails != nil {
				jsonBytes, err := json.Marshal(item.ActionDetails)
				if err == nil {
					rule.ActionDetails = types.StringValue(string(jsonBytes))
				}
			}
			items = append(items, rule)
		}
	}
	data.Items = items

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
