package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/vergecloud-go"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &DomainDataSource{}

// NewDomainDataSource creates a new domain data source.
func NewDomainDataSource() datasource.DataSource {
	return &DomainDataSource{}
}

// DomainDataSource defines the data source implementation.
type DomainDataSource struct {
	client *vergecloud.VergeCloud
}

// DomainDataSourceModel describes the data source data model.
type DomainDataSourceModel struct {
	NameServers types.List   `tfsdk:"name_servers"`
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	DomainType  types.String `tfsdk:"domain_type"`
	Status      types.String `tfsdk:"status"`
	CreatedAt   types.String `tfsdk:"created_at"`
	UpdatedAt   types.String `tfsdk:"updated_at"`
	IsActive    types.Bool   `tfsdk:"is_active"`
}

// Metadata sets the data source type name.
func (d *DomainDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_domain"
}

// Schema defines the schema for the domain data source.
func (d *DomainDataSource) Schema(
	_ context.Context,
	_ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Domain data source for VergeCloud CDN",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Domain identifier",
				Computed:            true,
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Domain name",
				Required:            true,
			},
			"domain_type": schema.StringAttribute{
				MarkdownDescription: "Type of domain",
				Computed:            true,
			},
			"status": schema.StringAttribute{
				MarkdownDescription: "Domain status",
				Computed:            true,
			},
			"is_active": schema.BoolAttribute{
				MarkdownDescription: "Whether the domain is active",
				Computed:            true,
			},
			"name_servers": schema.ListAttribute{
				MarkdownDescription: "Name servers for the domain",
				Computed:            true,
				ElementType:         types.StringType,
			},
			"created_at": schema.StringAttribute{
				MarkdownDescription: "Domain creation timestamp",
				Computed:            true,
			},
			"updated_at": schema.StringAttribute{
				MarkdownDescription: "Domain last update timestamp",
				Computed:            true,
			},
		},
	}
}

// Configure sets up the data source with the provider client.
func (d *DomainDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*vergecloud.VergeCloud)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf(
				"Expected *vergecloud.VergeCloud, got: %T. Please report this issue to the provider developers.",
				req.ProviderData,
			),
		)
		return
	}

	d.client = client
}

func (d *DomainDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data DomainDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if d.client == nil {
		resp.Diagnostics.AddError(
			"Client Not Configured",
			"The VergeCloud client is not configured. Please configure the provider before applying.",
		)
		return
	}

	name := data.Name.ValueString()
	if name == "" {
		resp.Diagnostics.AddError(
			"Missing Domain Name",
			"A domain name must be provided to query a VergeCloud domain.",
		)
		return
	}

	apiResp, err := d.client.Domains.Get(
		ctx,
		name,
	)
	if err != nil {
		if isDomainNotFound(err) {
			resp.Diagnostics.AddError(
				"Domain Not Found",
				fmt.Sprintf("Domain %q was not found.", name),
			)
			return
		}

		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read domain %q: %v", name, err),
		)
		return
	}
	if apiResp == nil || apiResp.HumaResponseDomainBody == nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read domain %q: empty response payload.", name),
		)
		return
	}

	domain := apiResp.HumaResponseDomainBody.Data

	// Map response to data source model using SDK domain fields
	data.ID = types.StringValue(domain.GetID())
	data.Name = types.StringValue(domain.GetName())
	data.DomainType = types.StringValue(domain.GetType())
	data.Status = types.StringValue(domain.GetStatus())
	data.IsActive = types.BoolValue(strings.EqualFold(domain.GetStatus(), "active"))

	if list, diags := types.ListValueFrom(ctx, types.StringType, domain.GetNsKeys()); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	} else {
		data.NameServers = list
	}

	data.CreatedAt = timestampToString(domain.GetCreatedAt())
	data.UpdatedAt = timestampToString(domain.GetUpdatedAt())

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// NewDomainsDataSource creates a new domains list data source.
func NewDomainsDataSource() datasource.DataSource {
	return &DomainsDataSource{}
}

// DomainsDataSource defines the data source implementation for listing domains.
type DomainsDataSource struct {
	client *vergecloud.VergeCloud
}

// DomainsDataSourceModel describes the data source data model.
type DomainsDataSourceModel struct {
	Domains []DomainDataSourceModel `tfsdk:"domains"`
}

// Metadata sets the data source type name.
func (d *DomainsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_domains"
}

// Schema defines the schema for the domains data source.
func (d *DomainsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Domains list data source for VergeCloud CDN",

		Attributes: map[string]schema.Attribute{
			"domains": schema.ListNestedAttribute{
				MarkdownDescription: "List of domains",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							MarkdownDescription: "Domain identifier",
							Computed:            true,
						},
						"name": schema.StringAttribute{
							MarkdownDescription: "Domain name",
							Computed:            true,
						},
						"domain_type": schema.StringAttribute{
							MarkdownDescription: "Type of domain",
							Computed:            true,
						},
						"status": schema.StringAttribute{
							MarkdownDescription: "Domain status",
							Computed:            true,
						},
						"is_active": schema.BoolAttribute{
							MarkdownDescription: "Whether the domain is active",
							Computed:            true,
						},
						"name_servers": schema.ListAttribute{
							MarkdownDescription: "Name servers for the domain",
							Computed:            true,
							ElementType:         types.StringType,
						},
						"created_at": schema.StringAttribute{
							MarkdownDescription: "Domain creation timestamp",
							Computed:            true,
						},
						"updated_at": schema.StringAttribute{
							MarkdownDescription: "Domain last update timestamp",
							Computed:            true,
						},
					},
				},
			},
		},
	}
}

// Configure sets up the data source with the provider client.
func (d *DomainsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*vergecloud.VergeCloud)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf(
				"Expected *vergecloud.VergeCloud, got: %T. Please report this issue to the provider developers.",
				req.ProviderData,
			),
		)
		return
	}

	d.client = client
}

// Read.
func (d *DomainsDataSource) Read(
	ctx context.Context,
	_ datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	// Pending SDK migration: listing domains via data source is not yet supported.
	resp.Diagnostics.AddError(
		"Domains Data Source Pending SDK Migration",
		"Listing all domains is not yet supported by the vergecloud-go SDK integration in this provider. If you need this data source, please open an issue requesting migration of 'domains_data_source'. Meanwhile, you can query specific domains using the 'vergecloud_domain' data source.",
	)
}

// Note: timestampToString and isDomainNotFound helpers are defined in domain_resource.go
// and reused here since we are in the same package.
