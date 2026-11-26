package custom

import (
	"context"
	"fmt"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

var _ datasource.DataSource = &CustomPagesDataSource{}

func NewCustomPagesDataSource() datasource.DataSource {
	return &CustomPagesDataSource{}
}

type CustomPagesDataSource struct {
	client *client.Client
}

func (d *CustomPagesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_custom_pages"
}

func (d *CustomPagesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches a custom_pages data source.",
		Attributes: map[string]schema.Attribute{
			"under_construction": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"status_code": schema.Int64Attribute{
						Computed: true,
					},
					"type": schema.StringAttribute{
						Computed: true,
					},
					"url": schema.StringAttribute{
						Computed: true,
					},
					"file": schema.StringAttribute{
						Computed: true,
					},
				},
				Description: "",
			},
			"firewall_error": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"status_code": schema.Int64Attribute{
						Computed: true,
					},
					"type": schema.StringAttribute{
						Computed: true,
					},
					"url": schema.StringAttribute{
						Computed: true,
					},
					"file": schema.StringAttribute{
						Computed: true,
					},
				},
				Description: "",
			},
			"waf_protection": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"status_code": schema.Int64Attribute{
						Computed: true,
					},
					"type": schema.StringAttribute{
						Computed: true,
					},
					"url": schema.StringAttribute{
						Computed: true,
					},
					"file": schema.StringAttribute{
						Computed: true,
					},
				},
				Description: "",
			},
			"rate_limit_exceeded": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"status_code": schema.Int64Attribute{
						Computed: true,
					},
					"type": schema.StringAttribute{
						Computed: true,
					},
					"url": schema.StringAttribute{
						Computed: true,
					},
					"file": schema.StringAttribute{
						Computed: true,
					},
				},
				Description: "",
			},
			"secure_link_expired": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"status_code": schema.Int64Attribute{
						Computed: true,
					},
					"type": schema.StringAttribute{
						Computed: true,
					},
					"url": schema.StringAttribute{
						Computed: true,
					},
					"file": schema.StringAttribute{
						Computed: true,
					},
				},
				Description: "",
			},
			"secure_link_invalid": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"status_code": schema.Int64Attribute{
						Computed: true,
					},
					"type": schema.StringAttribute{
						Computed: true,
					},
					"url": schema.StringAttribute{
						Computed: true,
					},
					"file": schema.StringAttribute{
						Computed: true,
					},
				},
				Description: "",
			},
			"error_500": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"status_code": schema.Int64Attribute{
						Computed: true,
					},
					"type": schema.StringAttribute{
						Computed: true,
					},
					"url": schema.StringAttribute{
						Computed: true,
					},
					"file": schema.StringAttribute{
						Computed: true,
					},
				},
				Description: "",
			},
			"ddos_js": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"status_code": schema.Int64Attribute{
						Computed: true,
					},
					"type": schema.StringAttribute{
						Computed: true,
					},
					"url": schema.StringAttribute{
						Computed: true,
					},
					"file": schema.StringAttribute{
						Computed: true,
					},
				},
				Description: "",
			},
			"ddos_captcha": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"status_code": schema.Int64Attribute{
						Computed: true,
					},
					"type": schema.StringAttribute{
						Computed: true,
					},
					"url": schema.StringAttribute{
						Computed: true,
					},
					"file": schema.StringAttribute{
						Computed: true,
					},
				},
				Description: "",
			},
			"domain": schema.StringAttribute{
				Required:    true,
				Description: "Domain name",
			},
		},
	}
}

func (d *CustomPagesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Invalid provider data for custom_pages: %s", err),
		)
		return
	}

	d.client = c
}

func (d *CustomPagesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config CustomPagesModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respBody, err := d.client.DoRequest(ctx, "GET", fmt.Sprintf("/custom-pages/%v", url.PathEscape(config.Domain.ValueString())), nil)
	if err != nil {
		resp.Diagnostics.AddError("Error reading custom_pages", err.Error())
		return
	}

	var result client.CustomPages
	found, err := client.DecodeOne(respBody, true, &result)
	if err != nil {
		resp.Diagnostics.AddError("Error parsing response", err.Error())
		return
	}
	if !found {
		resp.Diagnostics.AddError("Not Found", "The API returned no custom_pages.")
		return
	}

	config.FromClientModel(&result)

	tflog.Trace(ctx, "read custom_pages data source")
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
