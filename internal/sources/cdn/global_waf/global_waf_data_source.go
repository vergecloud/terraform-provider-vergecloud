package global_waf

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

var _ datasource.DataSource = &GlobalWafDataSource{}

func NewGlobalWafDataSource() datasource.DataSource {
	return &GlobalWafDataSource{}
}

type GlobalWafDataSource struct {
	client *client.Client
}

func (d *GlobalWafDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_global_waf"
}

func (d *GlobalWafDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches a global_waf data source.",
		Attributes: map[string]schema.Attribute{
			"presets": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Computed: true,
						},
						"name": schema.StringAttribute{
							Computed: true,
						},
						"description": schema.StringAttribute{
							Computed: true,
						},
						"packages": schema.StringAttribute{
							Computed: true,
						},
					},
				},
				Description: "",
			},
			"packages": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Computed: true,
						},
						"name": schema.StringAttribute{
							Computed: true,
						},
						"provider": schema.StringAttribute{
							Computed: true,
						},
						"params_schema": schema.StringAttribute{
							Computed: true,
						},
						"disabled_rules": schema.ListAttribute{
							Computed:    true,
							ElementType: types.StringType,
						},
						"disabled_rulesets": schema.ListAttribute{
							Computed:    true,
							ElementType: types.StringType,
						},
					},
				},
				Description: "",
			},
		},
	}
}

func (d *GlobalWafDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Invalid provider data for global_waf: %s", err),
		)
		return
	}

	d.client = c
}

func (d *GlobalWafDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config GlobalWafModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respBody, err := d.client.DoRequest(ctx, "GET", "/waf", nil)
	if err != nil {
		resp.Diagnostics.AddError("Error reading global_waf", err.Error())
		return
	}

	var result client.WafPresets
	found, err := client.DecodeOne(respBody, true, &result)
	if err != nil {
		resp.Diagnostics.AddError("Error parsing response", err.Error())
		return
	}
	if !found {
		resp.Diagnostics.AddError("Not Found", "The API returned no global_waf.")
		return
	}

	config.FromClientModel(&result)

	tflog.Trace(ctx, "read global_waf data source")
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
