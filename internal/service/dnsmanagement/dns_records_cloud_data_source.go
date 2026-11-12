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

var _ datasource.DataSource = &dnsRecordsCloudDataSource{}

func DnsRecordsCloudDataSource() datasource.DataSource { return &dnsRecordsCloudDataSource{} }

type dnsRecordsCloudDataSource struct{ client *client.Client }
type DnsRecordsCloudDataSourceModel struct {
	DomainName types.String `tfsdk:"domain_name"`
	RecordID   types.String `tfsdk:"record_id"`
	Data       types.String `tfsdk:"data"`
}

func (d *dnsRecordsCloudDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_dns_records_cloud"
}
func (d *dnsRecordsCloudDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "Move DNS record to cloud", Attributes: map[string]schema.Attribute{
		"domain_name": schema.StringAttribute{Required: true, MarkdownDescription: "Domain name"},
		"record_id":   schema.StringAttribute{Required: true, MarkdownDescription: "DNS record ID"},
		"data":        schema.StringAttribute{Computed: true, MarkdownDescription: "Response data in JSON format"},
	}}
}
func (d *dnsRecordsCloudDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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
func (d *dnsRecordsCloudDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DnsRecordsCloudDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	result, _, err := d.client.SDK().DNSManagementAPI.DnsRecordsCloud(ctx, data.DomainName.ValueString(), data.RecordID.ValueString()).Execute()
	if err != nil {
		resp.Diagnostics.AddError("Error moving DNS record to cloud", fmt.Sprintf("Could not move DNS record to cloud: %s", err.Error()))
		return
	}
	jsonData, _ := json.Marshal(result)
	data.Data = types.StringValue(string(jsonData))
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
