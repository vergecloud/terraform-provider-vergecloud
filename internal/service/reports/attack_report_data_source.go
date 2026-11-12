package reports

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
)

var _ datasource.DataSource = &attackReportDataSource{}

func AttackReportDataSource() datasource.DataSource {
	return &attackReportDataSource{}
}

type attackReportDataSource struct {
	client *client.Client
}

type AttackReportDataSourceModel struct {
	DomainName types.String  `tfsdk:"domain_name"`
	Items      []AttackItem  `tfsdk:"items"`
}

type AttackItem struct {
	AttackerIP      types.String `tfsdk:"attacker_ip"`
	AttackerCountry types.String `tfsdk:"attacker_country"`
	Method          types.String `tfsdk:"method"`
	Uri             types.String `tfsdk:"uri"`
	Timestamp       types.String `tfsdk:"timestamp"`
}

func (d *attackReportDataSource) Metadata(
	ctx context.Context,
	req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_attack_report"
}

func (d *attackReportDataSource) Schema(
	ctx context.Context,
	req datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Query attack report for a domain",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain name",
			},
			"items": schema.ListNestedAttribute{
				Computed:            true,
				MarkdownDescription: "List of attack report items",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"attacker_ip": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Attacker IP address",
						},
						"attacker_country": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Attacker country",
						},
						"method": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "HTTP method",
						},
						"uri": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Request URI",
						},
						"timestamp": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Attack timestamp",
						},
					},
				},
			},
		},
	}
}

func (d *attackReportDataSource) Configure(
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

func (d *attackReportDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data AttackReportDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	domain := data.DomainName.ValueString()

	result, _, err := d.client.SDK().
		ReportsAPI.
		ReportsAttacksIndex(ctx, domain).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading attack report",
			fmt.Sprintf("Could not read attack report: %s", err.Error()),
		)
		return
	}

	items := make([]AttackItem, 0)
	if result.Data != nil {
		for _, item := range result.Data {
			attack := AttackItem{}
			if item.AttackerIp != nil {
				attack.AttackerIP = types.StringValue(*item.AttackerIp)
			}
			if item.AttackerCountry != nil {
				attack.AttackerCountry = types.StringValue(*item.AttackerCountry)
			}
			if item.Method != nil {
				attack.Method = types.StringValue(*item.Method)
			}
			if item.Uri != nil {
				attack.Uri = types.StringValue(*item.Uri)
			}
			if item.Timestamp != nil {
				attack.Timestamp = types.StringValue(item.Timestamp.String())
			}
			items = append(items, attack)
		}
	}
	data.Items = items

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
