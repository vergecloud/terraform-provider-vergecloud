package reports

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
)

var _ datasource.DataSource = &visitorAnalyticsDataSource{}

func VisitorAnalyticsDataSource() datasource.DataSource {
	return &visitorAnalyticsDataSource{}
}

type visitorAnalyticsDataSource struct {
	client *client.Client
}

type VisitorAnalyticsDataSourceModel struct {
	DomainName types.String `tfsdk:"domain_name"`
	HasData    types.Bool   `tfsdk:"has_data"`
}

func (d *visitorAnalyticsDataSource) Metadata(
	ctx context.Context,
	req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_visitor_analytics"
}

func (d *visitorAnalyticsDataSource) Schema(
	ctx context.Context,
	req datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Query visitor analytics for a domain",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain name",
			},
			"has_data": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Whether report has data available",
			},
		},
	}
}

func (d *visitorAnalyticsDataSource) Configure(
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

func (d *visitorAnalyticsDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data VisitorAnalyticsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	domain := data.DomainName.ValueString()

	result, _, err := d.client.SDK().
		ReportsAPI.
		ReportsVisitorsIndex(ctx, domain).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading visitor analytics",
			fmt.Sprintf("Could not read visitor analytics: %s", err.Error()),
		)
		return
	}

	hasData := result.Data != nil
	data.HasData = types.BoolValue(hasData)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
