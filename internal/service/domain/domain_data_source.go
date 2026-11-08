package domain

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/models"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/tfhelper"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &DomainDataSource{}

// DomainDataSourceFactory creates a domain data source.
func DomainDataSourceFactory() datasource.DataSource {
	return &DomainDataSource{}
}

// DomainDataSource defines the data source implementation.
type DomainDataSource struct {
	client *client.Client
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

	client, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			tfhelper.CreateClientTypeErrorMessage(req.ProviderData),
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

	var domain models.Domain

	path := d.client.BuildPath(
		"/cdn/v1/domains/{domain}", map[string]string{
			"domain": data.Name.ValueString(),
		},
	)

	err := d.client.Get(ctx, path, &domain)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read domain, got error: %s", err),
		)

		return
	}

	// Map response to data source model
	data.ID = types.StringValue(domain.ID)
	data.Name = types.StringValue(domain.Name)
	data.DomainType = types.StringValue(domain.DomainType)
	data.Status = types.StringValue(domain.Status)
	data.IsActive = types.BoolValue(domain.IsActive)

	if domain.CreatedAt.IsZero() {
		data.CreatedAt = types.StringNull()
	} else {
		data.CreatedAt = types.StringValue(domain.CreatedAt.Format("2006-01-02T15:04:05Z"))
	}

	if domain.UpdatedAt.IsZero() {
		data.UpdatedAt = types.StringNull()
	} else {
		data.UpdatedAt = types.StringValue(domain.UpdatedAt.Format("2006-01-02T15:04:05Z"))
	}

	// Convert name servers to list
	nameServers := make([]types.String, len(domain.NameServers))
	for i, ns := range domain.NameServers {
		nameServers[i] = types.StringValue(ns)
	}

	nameServersList, diags := types.ListValueFrom(ctx, types.StringType, nameServers)
	resp.Diagnostics.Append(diags...)

	if resp.Diagnostics.HasError() {
		return
	}

	data.NameServers = nameServersList

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// DomainsDataSourceFactory creates a domains list data source.
func DomainsDataSourceFactory() datasource.DataSource {
	return &DomainsDataSource{}
}

// DomainsDataSource defines the data source implementation for listing domains.
type DomainsDataSource struct {
	client *client.Client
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

	client, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			tfhelper.CreateClientTypeErrorMessage(req.ProviderData),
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
	var data DomainsDataSourceModel

	var domains []models.Domain

	err := d.client.Get(ctx, "/cdn/v1/domains", &domains)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read domains, got error: %s", err),
		)

		return
	}

	// Map response to data source model
	data.Domains = make([]DomainDataSourceModel, len(domains))
	for i, domain := range domains {
		domainModel := DomainDataSourceModel{
			ID:         types.StringValue(domain.ID),
			Name:       types.StringValue(domain.Name),
			DomainType: types.StringValue(domain.DomainType),
			Status:     types.StringValue(domain.Status),
			IsActive:   types.BoolValue(domain.IsActive),
		}

		if domain.CreatedAt.IsZero() {
			domainModel.CreatedAt = types.StringNull()
		} else {
			domainModel.CreatedAt = types.StringValue(domain.CreatedAt.Format("2006-01-02T15:04:05Z"))
		}

		if domain.UpdatedAt.IsZero() {
			domainModel.UpdatedAt = types.StringNull()
		} else {
			domainModel.UpdatedAt = types.StringValue(domain.UpdatedAt.Format("2006-01-02T15:04:05Z"))
		}

		// Convert name servers to list
		nameServers := make([]types.String, len(domain.NameServers))
		for j, ns := range domain.NameServers {
			nameServers[j] = types.StringValue(ns)
		}

		nameServersList, diags := types.ListValueFrom(ctx, types.StringType, nameServers)
		resp.Diagnostics.Append(diags...)

		if resp.Diagnostics.HasError() {
			return
		}

		domainModel.NameServers = nameServersList

		data.Domains[i] = domainModel
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
