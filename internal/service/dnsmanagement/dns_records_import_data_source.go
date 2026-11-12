package dnsmanagement

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
)

var _ datasource.DataSource = &dnsRecordsImportDataSource{}

func DnsRecordsImportDataSource() datasource.DataSource { return &dnsRecordsImportDataSource{} }

type dnsRecordsImportDataSource struct{ client *client.Client }
type DnsRecordsImportDataSourceModel struct {
	DomainName types.String `tfsdk:"domain_name"`
	Data       types.String `tfsdk:"data"`
}

func (d *dnsRecordsImportDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_dns_records_import"
}
func (d *dnsRecordsImportDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "Read DNS records import status", Attributes: map[string]schema.Attribute{
		"domain_name": schema.StringAttribute{Required: true, MarkdownDescription: "Domain name"},
		"data":        schema.StringAttribute{Computed: true, MarkdownDescription: "Import status in JSON format"},
	}}
}
func (d *dnsRecordsImportDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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
func (d *dnsRecordsImportDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DnsRecordsImportDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	result, _, err := d.client.SDK().DNSManagementAPI.DnsRecordsImport(ctx, data.DomainName.ValueString()).Execute()
	if err != nil {
		resp.Diagnostics.AddError("Error reading DNS records import status", fmt.Sprintf("Could not read DNS records import status: %s", err.Error()))
		return
	}
	jsonData, _ := json.Marshal(result)
	data.Data = types.StringValue(string(jsonData))
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
