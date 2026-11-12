package reports

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
)

var _ datasource.DataSource = &dnsReportDataSource{}

func DnsReportDataSource() datasource.DataSource {
	return &dnsReportDataSource{}
}

type dnsReportDataSource struct {
	client *client.Client
}

type DnsReportDataSourceModel struct {
	DomainName types.String `tfsdk:"domain_name"`
	HasData    types.Bool   `tfsdk:"has_data"`
}

func (d *dnsReportDataSource) Metadata(
	ctx context.Context,
	req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_dns_report"
}

func (d *dnsReportDataSource) Schema(
	ctx context.Context,
	req datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Query DNS report for a domain",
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

func (d *dnsReportDataSource) Configure(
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

func (d *dnsReportDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data DnsReportDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	domain := data.DomainName.ValueString()

	result, _, err := d.client.SDK().
		ReportsAPI.
		ReportsDnsRequests(ctx, domain).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading DNS report",
			fmt.Sprintf("Could not read DNS report: %s", err.Error()),
		)
		return
	}

	hasData := result.Data != nil
	data.HasData = types.BoolValue(hasData)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
