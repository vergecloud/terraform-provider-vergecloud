package transport_layer_proxies

import (
	"context"
	"fmt"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

var _ datasource.DataSource = &TransportLayerProxiesDataSource{}

func NewTransportLayerProxiesDataSource() datasource.DataSource {
	return &TransportLayerProxiesDataSource{}
}

type TransportLayerProxiesDataSource struct {
	client *client.Client
}

func (d *TransportLayerProxiesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_transport_layer_proxies"
}

func (d *TransportLayerProxiesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches a transport_layer_proxies data source.",
		Attributes: map[string]schema.Attribute{
			"app_name": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"description": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"domain": schema.StringAttribute{
				Required:    true,
				Description: "",
			},
			"ip": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"port": schema.Int64Attribute{
				Computed:    true,
				Description: "",
			},
			"proxy_protocol": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"balance_algorithm": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"servers": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"address": schema.StringAttribute{Computed: true},
						"port":    schema.Int64Attribute{Computed: true},
						"weight":  schema.Int64Attribute{Computed: true},
						"check":   schema.StringAttribute{Computed: true},
						"fall":    schema.Int64Attribute{Computed: true},
						"inter":   schema.Int64Attribute{Computed: true},
						"rise":    schema.Int64Attribute{Computed: true},
					},
				},

				Description: "",
			},
			"firewall_default_action": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"firewalls": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"access":      schema.StringAttribute{Computed: true},
						"name":        schema.StringAttribute{Computed: true},
						"description": schema.StringAttribute{Computed: true},
						"type":        schema.StringAttribute{Computed: true},
						"match":       schema.StringAttribute{Computed: true},
						"active":      schema.BoolAttribute{Computed: true},
					},
				},

				Description: "",
			},
			"id": schema.StringAttribute{
				Required:    true,
				Description: "",
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
		},
	}
}

func (d *TransportLayerProxiesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Invalid provider data for transport_layer_proxies: %s", err),
		)
		return
	}

	d.client = c
}

func (d *TransportLayerProxiesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config TransportLayerProxiesModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respBody, err := d.client.DoRequest(ctx, "GET", fmt.Sprintf("/transport-layer-proxies/%v/%v", url.PathEscape(config.Domain.ValueString()), url.PathEscape(config.Id.ValueString())), nil)
	if err != nil {
		resp.Diagnostics.AddError("Error reading transport_layer_proxies", err.Error())
		return
	}

	var result map[string]interface{}
	found, err := client.DecodeOne(respBody, true, &result)
	if err != nil {
		resp.Diagnostics.AddError("Error parsing response", err.Error())
		return
	}
	if !found {
		resp.Diagnostics.AddError("Not Found", "The API returned no transport_layer_proxies.")
		return
	}

	config.FromReadMap(result, false)

	tflog.Trace(ctx, "read transport_layer_proxies data source")
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
