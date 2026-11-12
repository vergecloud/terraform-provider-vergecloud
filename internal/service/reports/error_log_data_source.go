package reports

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
)

var _ datasource.DataSource = &errorLogDataSource{}

func ErrorLogDataSource() datasource.DataSource {
	return &errorLogDataSource{}
}

type errorLogDataSource struct {
	client *client.Client
}

type ErrorLogDataSourceModel struct {
	DomainName types.String `tfsdk:"domain_name"`
	DataJson   types.String `tfsdk:"data_json"`
}

func (d *errorLogDataSource) Metadata(
	ctx context.Context,
	req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_error_log"
}

func (d *errorLogDataSource) Schema(
	ctx context.Context,
	req datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Query error log for a domain",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain name",
			},
			"data_json": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Error log data as JSON string",
			},
		},
	}
}

func (d *errorLogDataSource) Configure(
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

func (d *errorLogDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data ErrorLogDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	domain := data.DomainName.ValueString()

	result, _, err := d.client.SDK().
		ReportsAPI.
		ReportsErrorLogs(ctx, domain).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading error log",
			fmt.Sprintf("Could not read error log: %s", err.Error()),
		)
		return
	}

	if result.Data != nil {
		jsonBytes, err := json.Marshal(result.Data)
		if err != nil {
			resp.Diagnostics.AddError(
				"Error marshaling error log data",
				fmt.Sprintf("Could not marshal error log data: %s", err.Error()),
			)
			return
		}
		data.DataJson = types.StringValue(string(jsonBytes))
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
