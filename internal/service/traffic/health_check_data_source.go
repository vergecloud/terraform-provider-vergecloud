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

var _ datasource.DataSource = &healthCheckDataSource{}

// HealthCheckDataSource reads a single active health check.
func HealthCheckDataSource() datasource.DataSource {
	return &healthCheckDataSource{}
}

type healthCheckDataSource struct {
	client *client.Client
}

func (d *healthCheckDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_health_check"
}

func (d *healthCheckDataSource) Schema(_ context.Context, _ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Read a VergeCloud active health check.",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain the health check belongs to.",
			},
			"id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Health check identifier.",
			},
			"name":        schema.StringAttribute{Computed: true},
			"description": schema.StringAttribute{Computed: true},
			"origin":      schema.StringAttribute{Computed: true},
			"origin_type": schema.StringAttribute{Computed: true},
			"upstreams":   schema.ListAttribute{ElementType: types.StringType, Computed: true},
			"interval":    schema.Int64Attribute{Computed: true},
			"threshold":   schema.Int64Attribute{Computed: true},
			"type":        schema.StringAttribute{Computed: true},
			"status":      schema.BoolAttribute{Computed: true},
			"retries":     schema.Int64Attribute{Computed: true},
			"zones": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Health check zones (JSON).",
			},
			"request_config": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Request configuration (JSON).",
			},
		},
	}
}

func (d *healthCheckDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	apiClient, err := tfhelper.ClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected Data Source Configure Type", err.Error())
		return
	}

	d.client = apiClient
}

func (d *healthCheckDataSource) Read(ctx context.Context, req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data healthCheckModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := d.client.SDK().ActiveHealthCheckAPI.
		ActiveHealthCheckShow(
			d.client.AuthContext(ctx),
			data.DomainName.ValueString(),
			data.ID.ValueString(),
		).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read health check: %s", client.SDKError(err, httpResp)),
		)
		return
	}

	check := result.GetData()
	flattenHealthCheck(&check, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
