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

var _ datasource.DataSource = &dnsRecordsDestroyDataSource{}

func DnsRecordsDestroyDataSource() datasource.DataSource { return &dnsRecordsDestroyDataSource{} }

type dnsRecordsDestroyDataSource struct{ client *client.Client }
type DnsRecordsDestroyDataSourceModel struct {
	DomainName types.String `tfsdk:"domain_name"`
	RecordID   types.String `tfsdk:"record_id"`
	Data       types.String `tfsdk:"data"`
}

func (d *dnsRecordsDestroyDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_dns_records_destroy"
}
func (d *dnsRecordsDestroyDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "Read DNS record destruction status", Attributes: map[string]schema.Attribute{
		"domain_name": schema.StringAttribute{Required: true, MarkdownDescription: "Domain name"},
		"record_id":   schema.StringAttribute{Required: true, MarkdownDescription: "DNS record ID"},
		"data":        schema.StringAttribute{Computed: true, MarkdownDescription: "Destruction status in JSON format"},
	}}
}
func (d *dnsRecordsDestroyDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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
func (d *dnsRecordsDestroyDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DnsRecordsDestroyDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	result, _, err := d.client.SDK().DNSManagementAPI.DnsRecordsDestroy(ctx, data.DomainName.ValueString(), data.RecordID.ValueString()).Execute()
	if err != nil {
		resp.Diagnostics.AddError("Error reading DNS record destruction status", fmt.Sprintf("Could not read DNS record destruction status: %s", err.Error()))
		return
	}
	jsonData, _ := json.Marshal(result)
	data.Data = types.StringValue(string(jsonData))
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
