package advanced_load_balancers

import (
	"context"
	"fmt"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

var _ datasource.DataSource = &AdvancedLoadBalancersDataSource{}

func NewAdvancedLoadBalancersDataSource() datasource.DataSource {
	return &AdvancedLoadBalancersDataSource{}
}

type AdvancedLoadBalancersDataSource struct {
	client *client.Client
}

func (d *AdvancedLoadBalancersDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_advanced_load_balancers"
}

func (d *AdvancedLoadBalancersDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches a advanced_load_balancers data source.",
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"description": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"steering_mode": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"answer_mode": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"record_type": schema.StringAttribute{
				Computed:    true,
				Description: "The single DNS family for every managed record and origin.",
			},
			"records": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id":   schema.StringAttribute{Computed: true},
						"name": schema.StringAttribute{Computed: true},
						"ttl":  schema.Int64Attribute{Computed: true},
					},
				},

				Description: "",
			},
			"pools": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id":          schema.StringAttribute{Computed: true},
						"name":        schema.StringAttribute{Computed: true},
						"description": schema.StringAttribute{Computed: true},
						"priority":    schema.Int64Attribute{Computed: true},
						"weight":      schema.Int64Attribute{Computed: true},
						"threshold":   schema.Int64Attribute{Computed: true},
						"is_fallback": schema.BoolAttribute{Computed: true},
						"origins": schema.ListNestedAttribute{Computed: true, NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"id":                schema.StringAttribute{Computed: true},
								"address":           schema.StringAttribute{Computed: true},
								"port":              schema.Int64Attribute{Computed: true},
								"configured_weight": schema.Int64Attribute{Computed: true},
							},
						},
						},
					},
				},

				Description: "",
			},
			"id": schema.StringAttribute{
				Required:    true,
				Description: "",
			},
			"fallback_pool_id": schema.StringAttribute{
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
		},
	}
}

func (d *AdvancedLoadBalancersDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Invalid provider data for advanced_load_balancers: %s", err),
		)
		return
	}

	d.client = c
}

func (d *AdvancedLoadBalancersDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config AdvancedLoadBalancersModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respBody, err := d.client.DoRequest(ctx, "GET", fmt.Sprintf("/advanced-load-balancers/%v/%v", url.PathEscape(config.Domain.ValueString()), url.PathEscape(config.Id.ValueString())), nil)
	if err != nil {
		resp.Diagnostics.AddError("Error reading advanced_load_balancers", err.Error())
		return
	}

	var result map[string]interface{}
	found, err := client.DecodeOne(respBody, true, &result)
	if err != nil {
		resp.Diagnostics.AddError("Error parsing response", err.Error())
		return
	}
	if !found {
		resp.Diagnostics.AddError("Not Found", "The API returned no advanced_load_balancers.")
		return
	}

	config.FromReadMap(result, false)

	tflog.Trace(ctx, "read advanced_load_balancers data source")
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
