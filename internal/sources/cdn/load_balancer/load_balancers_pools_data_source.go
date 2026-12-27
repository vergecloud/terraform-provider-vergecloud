package load_balancer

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

var _ datasource.DataSource = &LoadBalancersPoolsDataSource{}

func NewLoadBalancersPoolsDataSource() datasource.DataSource {
	return &LoadBalancersPoolsDataSource{}
}

type LoadBalancersPoolsDataSource struct {
	client *client.Client
}

func (d *LoadBalancersPoolsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_load_balancers_pools"
}

func (d *LoadBalancersPoolsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches a load_balancers_pools data source.",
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
			"status": schema.BoolAttribute{
				Computed:    true,
				Description: "",
			},
			"priority": schema.Int64Attribute{
				Computed:    true,
				Description: "Zero means the default pool",
			},
			"method": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"grpc_status": schema.BoolAttribute{
				Computed:    true,
				Description: "When set to true, incoming gRPC requests are forwarded using the gRPC protocol.",
			},
			"keepalive": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"next_upstream_tcp": schema.StringAttribute{
				Computed:    true,
				Description: "Try another server when the first one failed if on",
			},
			"next_upstream_tcp_codes": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"head":    schema.ListAttribute{Computed: true, ElementType: types.Int64Type},
					"get":     schema.ListAttribute{Computed: true, ElementType: types.Int64Type},
					"post":    schema.ListAttribute{Computed: true, ElementType: types.Int64Type},
					"put":     schema.ListAttribute{Computed: true, ElementType: types.Int64Type},
					"delete":  schema.ListAttribute{Computed: true, ElementType: types.Int64Type},
					"options": schema.ListAttribute{Computed: true, ElementType: types.Int64Type},
					"patch":   schema.ListAttribute{Computed: true, ElementType: types.Int64Type},
				},

				Description: "",
			},
			"regions": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,

				Description: "",
			},
			"origins": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id":          schema.StringAttribute{Computed: true},
						"name":        schema.StringAttribute{Computed: true},
						"status":      schema.BoolAttribute{Computed: true},
						"address":     schema.StringAttribute{Computed: true},
						"port":        schema.Int64Attribute{Computed: true},
						"weight":      schema.Int64Attribute{Computed: true},
						"protocol":    schema.StringAttribute{Computed: true},
						"host_header": schema.StringAttribute{Computed: true},
					},
				},

				Description: "",
			},
			"monitoring_status": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"updated_at": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"domain": schema.StringAttribute{
				Required:    true,
				Description: "Domain name",
			},
			"load_balancer_id": schema.StringAttribute{
				Required:    true,
				Description: "ID of the load balancer",
			},
		},
	}
}

func (d *LoadBalancersPoolsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Invalid provider data for load_balancers_pools: %s", err),
		)
		return
	}

	d.client = c
}

func (d *LoadBalancersPoolsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config LoadBalancersPoolsModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respBody, err := d.client.DoRequest(ctx, "GET", fmt.Sprintf("/load-balancers/%v/%v/pools/%v", url.PathEscape(config.Domain.ValueString()), url.PathEscape(config.LoadBalancerId.ValueString()), url.PathEscape(config.Id.ValueString())), nil)
	if err != nil {
		resp.Diagnostics.AddError("Error reading load_balancers_pools", err.Error())
		return
	}

	var result map[string]interface{}
	found, err := client.DecodeOne(respBody, true, &result)
	if err != nil {
		resp.Diagnostics.AddError("Error parsing response", err.Error())
		return
	}
	if !found {
		resp.Diagnostics.AddError("Not Found", "The API returned no load_balancers_pools.")
		return
	}

	config.FromReadMap(result, false)

	tflog.Trace(ctx, "read load_balancers_pools data source")
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
