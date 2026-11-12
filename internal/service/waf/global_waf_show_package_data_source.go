package waf

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
)

var _ datasource.DataSource = &globalWafGlobalWafShowPackageDataSource{}

func GlobalWafGlobalWafShowPackageDataSource() datasource.DataSource {
	return &globalWafGlobalWafShowPackageDataSource{}
}

type globalWafGlobalWafShowPackageDataSource struct{ client *client.Client }
type GlobalWafGlobalWafShowPackageDataSourceModel struct {
	PackageID types.String `tfsdk:"package_id"`
	Data      types.String `tfsdk:"data"`
}

func (d *globalWafGlobalWafShowPackageDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_global_waf_show_package"
}
func (d *globalWafGlobalWafShowPackageDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "Global WAF show-package", Attributes: map[string]schema.Attribute{
		"package_id": schema.StringAttribute{Required: true, MarkdownDescription: "WAF package ID"},
		"data":       schema.StringAttribute{Computed: true, MarkdownDescription: "Data in JSON format"},
	}}
}
func (d *globalWafGlobalWafShowPackageDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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
func (d *globalWafGlobalWafShowPackageDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data GlobalWafGlobalWafShowPackageDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	result, _, err := d.client.SDK().WAFAPI.GlobalWafShowPackage(ctx, data.PackageID.ValueString()).Execute()
	if err != nil {
		resp.Diagnostics.AddError("Error reading global WAF", fmt.Sprintf("Could not read global WAF: %s", err.Error()))
		return
	}
	jsonData, _ := json.Marshal(result)
	data.Data = types.StringValue(string(jsonData))
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
