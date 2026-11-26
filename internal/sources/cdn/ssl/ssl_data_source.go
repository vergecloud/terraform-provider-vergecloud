package ssl

import (
	"context"
	"fmt"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

var _ datasource.DataSource = &SslDataSource{}

func NewSslDataSource() datasource.DataSource {
	return &SslDataSource{}
}

type SslDataSource struct {
	client *client.Client
}

func (d *SslDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ssl"
}

func (d *SslDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches a ssl data source.",
		Attributes: map[string]schema.Attribute{
			"fingerprint_status": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether Domain is using fingerprint or not",
			},
			"ssl_status": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether Domain is using ssl module or not",
			},
			"certificate_mode": schema.StringAttribute{
				Computed:    true,
				Description: "Indicates certificate is managed by verge, or its up to the user",
			},
			"tls_version": schema.StringAttribute{
				Computed:    true,
				Description: "Minimum version of TLS. Empty ('') means default.",
			},
			"hsts_status": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether HSTS is enabled",
			},
			"quic_status": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether QUIC is enabled",
			},
			"verify_sni": schema.BoolAttribute{
				Computed:    true,
				Description: "When true, verify that the TLS SNI matches the requested hostname",
			},
			"hsts_max_age": schema.StringAttribute{
				Computed:    true,
				Description: "HSTS max age directive",
			},
			"hsts_subdomain": schema.BoolAttribute{
				Computed:    true,
				Description: "",
			},
			"hsts_preload": schema.BoolAttribute{
				Computed:    true,
				Description: "",
			},
			"https_redirect": schema.BoolAttribute{
				Computed:    true,
				Description: "",
			},
			"replace_http": schema.BoolAttribute{
				Computed:    true,
				Description: "Replace HTTP with HTTPs in HTML and JS sources",
			},
			"certificate_key_type": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"certificates": schema.StringAttribute{
				Computed:    true,
				Description: "JSON-encoded value (use jsonencode).",
			},
			"orders": schema.StringAttribute{
				Computed:    true,
				Description: "JSON-encoded value (use jsonencode).",
			},
			"certificate": schema.StringAttribute{
				Computed:    true,
				Description: "a user uploaded certificate's uuid or `managed`",
			},
			"domain": schema.StringAttribute{
				Required:    true,
				Description: "Domain name",
			},
		},
	}
}

func (d *SslDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Invalid provider data for ssl: %s", err),
		)
		return
	}

	d.client = c
}

func (d *SslDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config SslModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respBody, err := d.client.DoRequest(ctx, "GET", fmt.Sprintf("/ssl/%v", url.PathEscape(config.Domain.ValueString())), nil)
	if err != nil {
		resp.Diagnostics.AddError("Error reading ssl", err.Error())
		return
	}

	var result map[string]interface{}
	found, err := client.DecodeOne(respBody, true, &result)
	if err != nil {
		resp.Diagnostics.AddError("Error parsing response", err.Error())
		return
	}
	if !found {
		resp.Diagnostics.AddError("Not Found", "The API returned no ssl.")
		return
	}

	config.FromReadMap(result, false)

	tflog.Trace(ctx, "read ssl data source")
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
