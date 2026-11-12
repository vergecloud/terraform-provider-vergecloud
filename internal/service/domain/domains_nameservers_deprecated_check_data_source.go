package domain

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
)

var _ datasource.DataSource = &domainsNameserversDeprecatedCheckDataSource{}

func DomainsNameserversDeprecatedCheckDataSource() datasource.DataSource {
	return &domainsNameserversDeprecatedCheckDataSource{}
}

type domainsNameserversDeprecatedCheckDataSource struct{ client *client.Client }
type DomainsNameserversDeprecatedCheckDataSourceModel struct {
	DomainName types.String `tfsdk:"domain_name"`
	Data       types.String `tfsdk:"data"`
}

func (d *domainsNameserversDeprecatedCheckDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_domains_nameservers_deprecated_check"
}
func (d *domainsNameserversDeprecatedCheckDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "Check deprecated nameservers", Attributes: map[string]schema.Attribute{
		"domain_name": schema.StringAttribute{Required: true, MarkdownDescription: "Domain name"},
		"data":        schema.StringAttribute{Computed: true, MarkdownDescription: "Deprecated check data in JSON format"}}}
}
func (d *domainsNameserversDeprecatedCheckDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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
func (d *domainsNameserversDeprecatedCheckDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DomainsNameserversDeprecatedCheckDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	result, _, err := d.client.SDK().DomainAPI.DomainsNameserversDeprecatedCheck(ctx, data.DomainName.ValueString()).Execute()
	if err != nil {
		resp.Diagnostics.AddError("Error checking deprecated nameservers", fmt.Sprintf("Could not check deprecated nameservers: %s", err.Error()))
		return
	}
	jsonData, _ := json.Marshal(result)
	data.Data = types.StringValue(string(jsonData))
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
