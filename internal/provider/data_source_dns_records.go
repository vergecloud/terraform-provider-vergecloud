// Package provider implements the VergeCloud Terraform provider.
package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/vergecloud-go"
	"github.com/vergecloud/vergecloud-go/models/components"
	"github.com/vergecloud/vergecloud-go/models/operations"
)

// DNSRecordsDataSource provides access to DNS records for a domain.
type DNSRecordsDataSource struct {
	client *vergecloud.VergeCloud
}

// DNSRecordsDataSourceModel describes the data source data model.
type DNSRecordsDataSourceModel struct {
	DomainName types.String     `tfsdk:"domain_name"`
	Records    []DNSRecordModel `tfsdk:"records"`
}

// DNSRecordModel describes a DNS record in the data source.
type DNSRecordModel struct {
	ID       types.String `tfsdk:"id"`
	Name     types.String `tfsdk:"name"`
	Type     types.String `tfsdk:"type"`
	Content  types.String `tfsdk:"content"`
	TTL      types.Int64  `tfsdk:"ttl"`
	Priority types.Int64  `tfsdk:"priority"`
	Proxied  types.Bool   `tfsdk:"proxied"`
}

// NewDNSRecordsDataSource creates a new DNS records data source.
func NewDNSRecordsDataSource() datasource.DataSource {
	return &DNSRecordsDataSource{}
}

// Metadata sets the data source type name.
func (d *DNSRecordsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_dns_records"
}

// Schema defines the schema for the DNS records data source.
func (d *DNSRecordsDataSource) Schema(
	_ context.Context,
	_ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Fetch DNS records for a domain.",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				MarkdownDescription: "The domain name to fetch DNS records for.",
				Required:            true,
			},
			"records": schema.ListNestedAttribute{
				MarkdownDescription: "List of DNS records.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							MarkdownDescription: "The ID of the DNS record.",
							Computed:            true,
						},
						"name": schema.StringAttribute{
							MarkdownDescription: "The name of the DNS record.",
							Computed:            true,
						},
						"type": schema.StringAttribute{
							MarkdownDescription: "The type of the DNS record.",
							Computed:            true,
						},
						"content": schema.StringAttribute{
							MarkdownDescription: "The content of the DNS record.",
							Computed:            true,
						},
						"ttl": schema.Int64Attribute{
							MarkdownDescription: "The TTL of the DNS record.",
							Computed:            true,
						},
					},
				},
			},
		},
	}
}

// Configure sets up the data source with the provider client.
func (d *DNSRecordsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*vergecloud.VergeCloud)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *vergecloud.VergeCloud, got: %T", req.ProviderData),
		)

		return
	}

	d.client = client
}

// Read fetches DNS records data.
func (d *DNSRecordsDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data DNSRecordsDataSourceModel

	// Read Terraform configuration data into the model
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if d.client == nil {
		resp.Diagnostics.AddError(
			"Client Not Configured",
			"The VergeCloud client is not configured. Please configure the provider before running this data source.",
		)
		return
	}

	domain := data.DomainName.ValueString()
	if domain == "" {
		resp.Diagnostics.AddError(
			"Missing Domain Name",
			"The domain_name argument must be provided.",
		)
		return
	}

	perPage := 100
	page := 1
	var allRecords []DNSRecordModel

	for {
		request := operations.GetDNSRecordsRequest{
			Domain:  domain,
			Page:    vergecloud.Pointer(page),
			PerPage: vergecloud.Pointer(perPage),
		}

		apiResp, err := d.client.DNS.GetRecords(ctx, request)
		if err != nil {
			resp.Diagnostics.AddError(
				"Client Error",
				fmt.Sprintf("Unable to read DNS records: %v", err),
			)
			return
		}

		if apiResp == nil || apiResp.HumaResponseListDNSRecordResponseBody == nil {
			resp.Diagnostics.AddError(
				"Client Error",
				"Unable to read DNS records: empty response payload.",
			)
			return
		}

		apiRecords := apiResp.HumaResponseListDNSRecordResponseBody.GetData()
		if len(apiRecords) == 0 && page == 1 {
			allRecords = nil
			break
		}

		mapped, mapDiags := mapDNSRecordResponses(apiRecords)
		resp.Diagnostics.Append(mapDiags...)
		if resp.Diagnostics.HasError() {
			return
		}

		allRecords = append(allRecords, mapped...)

		if len(apiRecords) < perPage {
			break
		}

		page++
	}

	data.Records = allRecords

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func mapDNSRecordResponses(apiRecords []components.DNSRecordResponse) ([]DNSRecordModel, diag.Diagnostics) {
	records := make([]DNSRecordModel, 0, len(apiRecords))
	var diags diag.Diagnostics

	for _, record := range apiRecords {
		model := DNSRecordModel{}

		if id := record.GetID(); id != nil {
			model.ID = types.StringValue(*id)
		} else {
			model.ID = types.StringNull()
		}

		if name := record.GetName(); name != nil {
			model.Name = types.StringValue(*name)
		} else {
			model.Name = types.StringNull()
		}

		var recordType string
		if typ := record.GetType(); typ != nil {
			recordType = strings.ToUpper(*typ)
			model.Type = types.StringValue(recordType)
		} else {
			model.Type = types.StringNull()
			diags.AddError(
				"Missing DNS Record Type",
				"DNS record type is missing from the VergeCloud API response.",
			)
			continue
		}

		if ttl := record.GetTTL(); ttl != nil {
			model.TTL = types.Int64Value(int64(*ttl))
		} else {
			model.TTL = types.Int64Null()
		}

		model.Proxied = types.BoolValue(record.GetCloud())

		kind, err := normalizeDNSRecordKind(recordType)
		if err != nil {
			diags.AddError("Unsupported DNS Record Type", err.Error())
			continue
		}

		content, priority, contentDiags := extractDNSRecordContent(kind, record.GetValue())
		diags.Append(contentDiags...)
		if contentDiags.HasError() {
			continue
		}

		model.Content = types.StringValue(content)

		if priority != nil {
			model.Priority = types.Int64Value(*priority)
		} else {
			model.Priority = types.Int64Value(0)
		}

		records = append(records, model)
	}

	return records, diags
}
