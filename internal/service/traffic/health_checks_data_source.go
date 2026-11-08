package traffic

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/tfhelper"
)

var _ datasource.DataSource = &healthChecksDataSource{}

// HealthChecksDataSource lists active health checks for a domain.
func HealthChecksDataSource() datasource.DataSource {
	return &healthChecksDataSource{}
}

type healthChecksDataSource struct {
	client *client.Client
}

type healthChecksModel struct {
	DomainName types.String   `tfsdk:"domain_name"`
	IDs        []types.String `tfsdk:"ids"`
	Items      types.String   `tfsdk:"items"`
}

func (d *healthChecksDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_health_checks"
}

func (d *healthChecksDataSource) Schema(_ context.Context, _ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "List active health checks for a VergeCloud domain.",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain to list health checks for.",
			},
			"ids": schema.ListAttribute{
				ElementType:         types.StringType,
				Computed:            true,
				MarkdownDescription: "Health check IDs.",
			},
			"items": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Health checks as a JSON array.",
			},
		},
	}
}

func (d *healthChecksDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	apiClient, err := tfhelper.ClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected Data Source Configure Type", err.Error())
		return
	}

	d.client = apiClient
}

func (d *healthChecksDataSource) Read(ctx context.Context, req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data healthChecksModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := d.client.SDK().ActiveHealthCheckAPI.
		ActiveHealthCheckIndex(d.client.AuthContext(ctx), data.DomainName.ValueString()).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to list health checks: %s", client.SDKError(err, httpResp)),
		)
		return
	}

	ids := make([]types.String, 0, len(result.GetData()))
	for _, check := range result.GetData() {
		if check.Id != nil {
			ids = append(ids, types.StringValue(*check.Id))
		}
	}

	data.IDs = ids
	data.Items = tfhelper.JSONStringOrNull(result.GetData())
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
