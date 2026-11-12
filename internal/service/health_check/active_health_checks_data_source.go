package health_check

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
)

var _ datasource.DataSource = &activeHealthChecksDataSource{}

func ActiveHealthChecksDataSource() datasource.DataSource {
	return &activeHealthChecksDataSource{}
}

type activeHealthChecksDataSource struct {
	client *client.Client
}

type ActiveHealthChecksDataSourceModel struct {
	DomainName types.String      `tfsdk:"domain_name"`
	Items      []HealthCheckItem `tfsdk:"items"`
}

type HealthCheckItem struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	Origin      types.String `tfsdk:"origin"`
	OriginType  types.String `tfsdk:"origin_type"`
	Interval    types.Int32  `tfsdk:"interval"`
	Threshold   types.Int32  `tfsdk:"threshold"`
	Type        types.String `tfsdk:"type"`
	Status      types.Bool   `tfsdk:"status"`
	Retries     types.Int32  `tfsdk:"retries"`
}

func (d *activeHealthChecksDataSource) Metadata(
	ctx context.Context,
	req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_active_health_checks"
}

func (d *activeHealthChecksDataSource) Schema(
	ctx context.Context,
	req datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Query active health checks for a domain",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain name",
			},
			"items": schema.ListNestedAttribute{
				Computed:            true,
				MarkdownDescription: "List of health checks",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Health check ID",
						},
						"name": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Health check name",
						},
						"description": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Health check description",
						},
						"origin": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Origin IP, hostname, or record ID",
						},
						"origin_type": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Origin type",
						},
						"interval": schema.Int32Attribute{
							Computed:            true,
							MarkdownDescription: "Check interval in milliseconds",
						},
						"threshold": schema.Int32Attribute{
							Computed:            true,
							MarkdownDescription: "Failure threshold",
						},
						"type": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Health check type",
						},
						"status": schema.BoolAttribute{
							Computed:            true,
							MarkdownDescription: "Health check enabled",
						},
						"retries": schema.Int32Attribute{
							Computed:            true,
							MarkdownDescription: "Number of retries",
						},
					},
				},
			},
		},
	}
}

func (d *activeHealthChecksDataSource) Configure(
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

func (d *activeHealthChecksDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data ActiveHealthChecksDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	domain := data.DomainName.ValueString()

	result, _, err := d.client.SDK().
		ActiveHealthCheckAPI.
		ActiveHealthCheckIndex(ctx, domain).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading health checks",
			fmt.Sprintf("Could not read health checks: %s", err.Error()),
		)
		return
	}

	// Map response
	data.Items = []HealthCheckItem{}
	if result.Data != nil {
		for _, hc := range result.Data {
			item := HealthCheckItem{
				ID: types.StringNull(),
			}

			if hc.Id != nil {
				item.ID = types.StringValue(*hc.Id)
			}
			if hc.Name != nil {
				item.Name = types.StringValue(*hc.Name)
			}
			if hc.Description != nil {
				item.Description = types.StringValue(*hc.Description)
			}
			if hc.Origin != nil {
				item.Origin = types.StringValue(*hc.Origin)
			}
			if hc.OriginType != nil {
				item.OriginType = types.StringValue(*hc.OriginType)
			}
			if hc.Interval != nil {
				item.Interval = types.Int32Value(*hc.Interval)
			}
			if hc.Threshold != nil {
				item.Threshold = types.Int32Value(*hc.Threshold)
			}
			if hc.Type != nil {
				item.Type = types.StringValue(*hc.Type)
			}
			if hc.Status != nil {
				item.Status = types.BoolValue(*hc.Status)
			}
			if hc.Retries != nil {
				item.Retries = types.Int32Value(*hc.Retries)
			}

			data.Items = append(data.Items, item)
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
