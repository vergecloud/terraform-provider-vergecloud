package customer_domain

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
)

var _ datasource.DataSource = &customerDomainsDataSource{}

func CustomerDomainsDataSource() datasource.DataSource {
	return &customerDomainsDataSource{}
}

type customerDomainsDataSource struct {
	client *client.Client
}

type CustomerDomainsDataSourceModel struct {
	ProviderDomain types.String         `tfsdk:"provider_domain"`
	Items          []CustomerDomainItem `tfsdk:"items"`
}

type CustomerDomainItem struct {
	ID                    types.String `tfsdk:"id"`
	Name                  types.String `tfsdk:"name"`
	Domain                types.String `tfsdk:"domain"`
	Status                types.String `tfsdk:"status"`
	CertificateStatus     types.String `tfsdk:"certificate_status"`
	CertificateExpiryDate types.String `tfsdk:"certificate_expiry_date"`
	Type                  types.String `tfsdk:"type"`
	CnameTarget           types.String `tfsdk:"cname_target"`
	Upstream              types.String `tfsdk:"upstream"`
	Protocol              types.String `tfsdk:"protocol"`
	CreatedAt             types.String `tfsdk:"created_at"`
	UpdatedAt             types.String `tfsdk:"updated_at"`
}

func (d *customerDomainsDataSource) Metadata(
	ctx context.Context,
	req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_customer_domains"
}

func (d *customerDomainsDataSource) Schema(
	ctx context.Context,
	req datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Query customer domains (CNAME aliases) for a provider domain",
		Attributes: map[string]schema.Attribute{
			"provider_domain": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Provider domain name",
			},
			"items": schema.ListNestedAttribute{
				Computed:            true,
				MarkdownDescription: "List of customer domains",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Customer domain ID",
						},
						"name": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Customer domain name (CNAME)",
						},
						"domain": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Provider domain name",
						},
						"status": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Customer domain status",
						},
						"certificate_status": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "SSL certificate status",
						},
						"certificate_expiry_date": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Certificate expiry date",
						},
						"type": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Domain type",
						},
						"cname_target": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "CNAME target hostname",
						},
						"upstream": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Upstream hostname",
						},
						"protocol": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Edge-to-origin protocol",
						},
						"created_at": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Creation timestamp",
						},
						"updated_at": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Last update timestamp",
						},
					},
				},
			},
		},
	}
}

func (d *customerDomainsDataSource) Configure(
	ctx context.Context,
	req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected datasource configuration type",
			fmt.Sprintf(
				"Expected *client.Client, got: %T. Please report this issue to the provider developers.",
				req.ProviderData,
			),
		)
		return
	}

	d.client = client
}

func (d *customerDomainsDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data CustomerDomainsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	domain := data.ProviderDomain.ValueString()

	result, _, err := d.client.SDK().
		CustomerDomainAPI.
		CustomerDomainsIndex(ctx, domain).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading customer domains",
			fmt.Sprintf("Could not read customer domains: %s", err.Error()),
		)
		return
	}

	items := make([]CustomerDomainItem, 0)
	if result.Data != nil {
		for _, item := range result.Data {
			cd := CustomerDomainItem{}
			if item.Id != nil {
				cd.ID = types.StringValue(*item.Id)
			}
			if item.Name != nil {
				cd.Name = types.StringValue(*item.Name)
			}
			if item.Domain != nil {
				cd.Domain = types.StringValue(*item.Domain)
			}
			if item.Status != nil {
				cd.Status = types.StringValue(*item.Status)
			}
			if item.CertificateStatus != nil {
				cd.CertificateStatus = types.StringValue(*item.CertificateStatus)
			}
			if item.CertificateExpiryDate.IsSet() {
				expiryDate := item.CertificateExpiryDate.Get().String()
				cd.CertificateExpiryDate = types.StringValue(expiryDate)
			}
			if item.Type != nil {
				cd.Type = types.StringValue(*item.Type)
			}
			if item.CnameTarget.IsSet() {
				cd.CnameTarget = types.StringValue(*item.CnameTarget.Get())
			}
			if item.Upstream.IsSet() {
				cd.Upstream = types.StringValue(*item.Upstream.Get())
			}
			if item.Protocol != nil {
				cd.Protocol = types.StringValue(*item.Protocol)
			}
			if item.CreatedAt != nil {
				cd.CreatedAt = types.StringValue(item.CreatedAt.String())
			}
			if item.UpdatedAt != nil {
				cd.UpdatedAt = types.StringValue(item.UpdatedAt.String())
			}
			items = append(items, cd)
		}
	}
	data.Items = items

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
