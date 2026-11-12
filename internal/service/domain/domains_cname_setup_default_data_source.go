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

var _ datasource.DataSource = &domainsCnameSetupDefaultDataSource{}

func DomainsCnameSetupDefaultDataSource() datasource.DataSource {
	return &domainsCnameSetupDefaultDataSource{}
}

type domainsCnameSetupDefaultDataSource struct{ client *client.Client }
type DomainsCnameSetupDefaultDataSourceModel struct {
	DomainName types.String `tfsdk:"domain_name"`
	Data       types.String `tfsdk:"data"`
}

func (d *domainsCnameSetupDefaultDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_domains_cname_setup_default"
}
func (d *domainsCnameSetupDefaultDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "CNAME setup default for domain", Attributes: map[string]schema.Attribute{
		"domain_name": schema.StringAttribute{Required: true, MarkdownDescription: "Domain name"},
		"data":        schema.StringAttribute{Computed: true, MarkdownDescription: "Response data in JSON format"}}}
}
func (d *domainsCnameSetupDefaultDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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
func (d *domainsCnameSetupDefaultDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DomainsCnameSetupDefaultDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	result, _, err := d.client.SDK().DomainAPI.DomainsCnameSetupDefault(ctx, data.DomainName.ValueString()).Execute()
	if err != nil {
		resp.Diagnostics.AddError("Error with CNAME setup default", fmt.Sprintf("Could not perform CNAME setup default: %s", err.Error()))
		return
	}
	jsonData, _ := json.Marshal(result)
	data.Data = types.StringValue(string(jsonData))
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
