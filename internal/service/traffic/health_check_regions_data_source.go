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

var _ datasource.DataSource = &healthCheckRegionsDataSource{}

// HealthCheckRegionsDataSource lists the health check regions available for a domain.
func HealthCheckRegionsDataSource() datasource.DataSource {
	return &healthCheckRegionsDataSource{}
}

type healthCheckRegionsDataSource struct {
	client *client.Client
}

type healthCheckRegionsModel struct {
	DomainName types.String   `tfsdk:"domain_name"`
	IDs        []types.String `tfsdk:"ids"`
	Items      types.String   `tfsdk:"items"`
}

func (d *healthCheckRegionsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_health_check_regions"
}

func (d *healthCheckRegionsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "List health check regions available for a VergeCloud domain.",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain to list regions for.",
			},
			"ids": schema.ListAttribute{
				ElementType:         types.StringType,
				Computed:            true,
				MarkdownDescription: "Health check region IDs.",
			},
			"items": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Regions as a JSON array.",
			},
		},
	}
}

func (d *healthCheckRegionsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	apiClient, err := tfhelper.ClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected Data Source Configure Type", err.Error())
		return
	}

	d.client = apiClient
}

func (d *healthCheckRegionsDataSource) Read(ctx context.Context, req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data healthCheckRegionsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := d.client.SDK().ActiveHealthCheckAPI.
		HealthChecksRegionsIndex(d.client.AuthContext(ctx), data.DomainName.ValueString()).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to list health check regions: %s", client.SDKError(err, httpResp)),
		)
		return
	}

	ids := make([]types.String, 0, len(result.GetData()))
	for _, region := range result.GetData() {
		if region.Id != nil {
			ids = append(ids, types.StringValue(*region.Id))
		}
	}

	data.IDs = ids
	data.Items = tfhelper.JSONStringOrNull(result.GetData())
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
