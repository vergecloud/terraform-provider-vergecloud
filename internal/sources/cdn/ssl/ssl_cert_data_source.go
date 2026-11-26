package ssl

import (
	"context"
	"fmt"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

var _ datasource.DataSource = &SslCertDataSource{}

func NewSslCertDataSource() datasource.DataSource {
	return &SslCertDataSource{}
}

type SslCertDataSource struct {
	client *client.Client
}

func (d *SslCertDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ssl_cert"
}

func (d *SslCertDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches a ssl_cert data source.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Required:    true,
				Description: "",
			},
			"type": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"active": schema.BoolAttribute{
				Computed:    true,
				Description: "",
			},
			"key_type": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"domain_names": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "",
			},
			"issuer": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"is_revoked": schema.BoolAttribute{
				Computed:    true,
				Description: "",
			},
			"expiry_date": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"updated_at": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"certificate": schema.StringAttribute{
				Computed:    true,
				Description: "The certificate in base64-encoded",
			},
			"private_key": schema.StringAttribute{
				Computed:    true,
				Description: "The private key in base64-encoded",
			},
			"domain": schema.StringAttribute{
				Required:    true,
				Description: "Domain name",
			},
		},
	}
}

func (d *SslCertDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Invalid provider data for ssl_cert: %s", err),
		)
		return
	}

	d.client = c
}

func (d *SslCertDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config SslCertModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respBody, err := d.client.DoRequest(ctx, "GET", fmt.Sprintf("/ssl/%v/certificates/%v", url.PathEscape(config.Domain.ValueString()), url.PathEscape(config.Id.ValueString())), nil)
	if err != nil {
		resp.Diagnostics.AddError("Error reading ssl_cert", err.Error())
		return
	}

	var result client.SslCertGet200ResponseAllOfData
	found, err := client.DecodeOne(respBody, true, &result)
	if err != nil {
		resp.Diagnostics.AddError("Error parsing response", err.Error())
		return
	}
	if !found {
		resp.Diagnostics.AddError("Not Found", "The API returned no ssl_cert.")
		return
	}

	config.FromClientModel(&result)

	tflog.Trace(ctx, "read ssl_cert data source")
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
