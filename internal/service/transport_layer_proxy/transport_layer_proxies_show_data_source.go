package transport_layer_proxy

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
)

var _ datasource.DataSource = &transportLayerProxiesShowDataSource{}

func TransportLayerProxiesShowDataSource() datasource.DataSource {
	return &transportLayerProxiesShowDataSource{}
}

type transportLayerProxiesShowDataSource struct{ client *client.Client }
type TransportLayerProxiesShowDataSourceModel struct {
	DomainName            types.String `tfsdk:"domain_name"`
	TransportLayerProxyID types.String `tfsdk:"transport_layer_proxy_id"`
	Data                  types.String `tfsdk:"data"`
}

func (d *transportLayerProxiesShowDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_transport_layer_proxies_show"
}
func (d *transportLayerProxiesShowDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "Transport layer proxy show", Attributes: map[string]schema.Attribute{
		"domain_name":              schema.StringAttribute{Required: true, MarkdownDescription: "Domain name"},
		"transport_layer_proxy_id": schema.StringAttribute{Required: true, MarkdownDescription: "Transport layer proxy ID"},
		"data":                     schema.StringAttribute{Computed: true, MarkdownDescription: "Data in JSON format"},
	}}
}
func (d *transportLayerProxiesShowDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected datasource configuration type", fmt.Sprintf("Expected *client.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData))
		return
	}
	d.client = client
}
func (d *transportLayerProxiesShowDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data TransportLayerProxiesShowDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	result, _, err := d.client.SDK().TransportLayerProxyAPI.TransportLayerProxiesShow(ctx, data.DomainName.ValueString(), data.TransportLayerProxyID.ValueString()).Execute()
	if err != nil {
		resp.Diagnostics.AddError("Error reading transport layer proxy", fmt.Sprintf("Could not read transport layer proxy: %s", err.Error()))
		return
	}
	jsonData, _ := json.Marshal(result)
	data.Data = types.StringValue(string(jsonData))
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
