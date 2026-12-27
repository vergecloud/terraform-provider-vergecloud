package active_health_check

import (
	"context"
	"fmt"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

var _ datasource.DataSource = &ActiveHealthCheckDataSource{}

func NewActiveHealthCheckDataSource() datasource.DataSource {
	return &ActiveHealthCheckDataSource{}
}

type ActiveHealthCheckDataSource struct {
	client *client.Client
}

func (d *ActiveHealthCheckDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_active_health_check"
}

func (d *ActiveHealthCheckDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches a active_health_check data source.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Required:    true,
				Description: "",
			},
			"name": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"description": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"origin": schema.StringAttribute{
				Computed:    true,
				Description: "can be IP/Host when type is `upstream`, otherwise it must be a valid record ID",
			},
			"origin_type": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"upstreams": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,

				Description: "",
			},
			"interval": schema.Int64Attribute{
				Computed:    true,
				Description: "In milliseconds",
			},
			"threshold": schema.Int64Attribute{
				Computed:    true,
				Description: "",
			},
			"type": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"status": schema.BoolAttribute{
				Computed:    true,
				Description: "The health-check is off or on",
			},
			"retries": schema.Int64Attribute{
				Computed:    true,
				Description: "Number of immediate retries in case of a timeout",
			},
			"zones": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id":               schema.StringAttribute{Computed: true},
						"name":             schema.StringAttribute{Computed: true},
						"monitoring_level": schema.StringAttribute{Computed: true},
					},
				},

				Description: "",
			},
			"monitoring_updated_at": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"request_config": schema.StringAttribute{
				Computed:    true,
				Description: "JSON-encoded value (use jsonencode).",
			},
			"domain": schema.StringAttribute{
				Required:    true,
				Description: "Domain name",
			},
		},
	}
}

func (d *ActiveHealthCheckDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Invalid provider data for active_health_check: %s", err),
		)
		return
	}

	d.client = c
}

func (d *ActiveHealthCheckDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config ActiveHealthCheckModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respBody, err := d.client.DoRequest(ctx, "GET", fmt.Sprintf("/health-checks/%v/%v", url.PathEscape(config.Domain.ValueString()), url.PathEscape(config.Id.ValueString())), nil)
	if err != nil {
		resp.Diagnostics.AddError("Error reading active_health_check", err.Error())
		return
	}

	var result map[string]interface{}
	found, err := client.DecodeOne(respBody, true, &result)
	if err != nil {
		resp.Diagnostics.AddError("Error parsing response", err.Error())
		return
	}
	if !found {
		resp.Diagnostics.AddError("Not Found", "The API returned no active_health_check.")
		return
	}

	config.FromReadMap(result, false)

	tflog.Trace(ctx, "read active_health_check data source")
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
