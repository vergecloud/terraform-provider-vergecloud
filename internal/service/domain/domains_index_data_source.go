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

var _ datasource.DataSource = &domainsIndexDataSource{}

func DomainsIndexDataSource() datasource.DataSource { return &domainsIndexDataSource{} }

type domainsIndexDataSource struct{ client *client.Client }
type DomainsIndexDataSourceModel struct {
	Data types.String `tfsdk:"data"`
}

func (d *domainsIndexDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_domains_index"
}
func (d *domainsIndexDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "Get list of domains", Attributes: map[string]schema.Attribute{"data": schema.StringAttribute{Computed: true, MarkdownDescription: "Domains data in JSON format"}}}
}
func (d *domainsIndexDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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
func (d *domainsIndexDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DomainsIndexDataSourceModel
	result, _, err := d.client.SDK().DomainAPI.DomainsIndex(ctx).Execute()
	if err != nil {
		resp.Diagnostics.AddError("Error reading domains", fmt.Sprintf("Could not read domains: %s", err.Error()))
		return
	}
	jsonData, _ := json.Marshal(result)
	data.Data = types.StringValue(string(jsonData))
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
