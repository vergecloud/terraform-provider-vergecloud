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

var _ datasource.DataSource = &wafPackagesDestroyDataSource{}

func WafPackagesDestroyDataSource() datasource.DataSource { return &wafPackagesDestroyDataSource{} }

type wafPackagesDestroyDataSource struct{ client *client.Client }
type WafPackagesDestroyDataSourceModel struct {
	DomainName types.String `tfsdk:"domain_name"`
	PackageID  types.String `tfsdk:"package_id"`
	Data       types.String `tfsdk:"data"`
}

func (d *wafPackagesDestroyDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_waf_packages_destroy"
}
func (d *wafPackagesDestroyDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "WAF packages destroy", Attributes: map[string]schema.Attribute{
		"domain_name": schema.StringAttribute{Required: true, MarkdownDescription: "Domain name"},
		"package_id":  schema.StringAttribute{Required: true, MarkdownDescription: "WAF package ID"},
		"data":        schema.StringAttribute{Computed: true, MarkdownDescription: "Data in JSON format"},
	}}
}
func (d *wafPackagesDestroyDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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
func (d *wafPackagesDestroyDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data WafPackagesDestroyDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	result, _, err := d.client.SDK().WAFAPI.WafPackagesDestroy(ctx, data.DomainName.ValueString(), data.PackageID.ValueString()).Execute()
	if err != nil {
		resp.Diagnostics.AddError("Error reading WAF packages", fmt.Sprintf("Could not read WAF packages: %s", err.Error()))
		return
	}
	jsonData, _ := json.Marshal(result)
	data.Data = types.StringValue(string(jsonData))
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
