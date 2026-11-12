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

var _ datasource.DataSource = &globalWafGlobalWafShowPackageRulesDataSource{}

func GlobalWafGlobalWafShowPackageRulesDataSource() datasource.DataSource {
	return &globalWafGlobalWafShowPackageRulesDataSource{}
}

type globalWafGlobalWafShowPackageRulesDataSource struct{ client *client.Client }
type GlobalWafGlobalWafShowPackageRulesDataSourceModel struct {
	PackageID types.String `tfsdk:"package_id"`
	Data      types.String `tfsdk:"data"`
}

func (d *globalWafGlobalWafShowPackageRulesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_global_waf_show_package_rules"
}
func (d *globalWafGlobalWafShowPackageRulesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "Global WAF show-package-rules", Attributes: map[string]schema.Attribute{
		"package_id": schema.StringAttribute{Required: true, MarkdownDescription: "WAF package ID"},
		"data":       schema.StringAttribute{Computed: true, MarkdownDescription: "Data in JSON format"},
	}}
}
func (d *globalWafGlobalWafShowPackageRulesDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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
func (d *globalWafGlobalWafShowPackageRulesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data GlobalWafGlobalWafShowPackageRulesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	result, _, err := d.client.SDK().WAFAPI.GlobalWafShowPackageRules(ctx, data.PackageID.ValueString()).Execute()
	if err != nil {
		resp.Diagnostics.AddError("Error reading global WAF", fmt.Sprintf("Could not read global WAF: %s", err.Error()))
		return
	}
	jsonData, _ := json.Marshal(result)
	data.Data = types.StringValue(string(jsonData))
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
