// Package provider implements the VergeCloud Terraform provider.
package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/models"
)

// DNSRecordsDataSource provides access to DNS records for a domain.
type DNSRecordsDataSource struct {
	client *client.Client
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

	client, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T", req.ProviderData),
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

	// Build the API path with domain parameter
	path := d.client.BuildPath(
		"/v1/dns/{domain}/records", map[string]string{
			"domain": data.DomainName.ValueString(),
		},
	)

	// Make API call to get DNS records
	var apiResponse struct {
		Body []models.DNSRecord `json:"body"`
	}

	err := d.client.Get(ctx, path, &apiResponse)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read DNS records, got error: %s", err),
		)
		return
	}

	// Map API response to data source model
	records := make([]DNSRecordModel, len(apiResponse.Body))
	for i, record := range apiResponse.Body {
		records[i] = DNSRecordModel{
			ID:       types.StringValue(record.ID),
			Name:     types.StringValue(record.Name),
			Type:     types.StringValue(record.Type),
			Content:  types.StringValue(record.Content),
			TTL:      types.Int64Value(int64(record.TTL)),
			Priority: types.Int64Value(int64(record.Priority)),
			Proxied:  types.BoolValue(record.Proxied),
		}
	}

	data.Records = records

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
