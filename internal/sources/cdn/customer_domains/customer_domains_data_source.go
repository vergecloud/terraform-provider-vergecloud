package customer_domains

import (
	"context"
	"fmt"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

var _ datasource.DataSource = &CustomerDomainsDataSource{}

func NewCustomerDomainsDataSource() datasource.DataSource {
	return &CustomerDomainsDataSource{}
}

type CustomerDomainsDataSource struct {
	client *client.Client
}

func (d *CustomerDomainsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_customer_domains"
}

func (d *CustomerDomainsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches a customer_domains data source.",
		Attributes: map[string]schema.Attribute{
			"domain": schema.StringAttribute{
				Required:    true,
				Description: "Customer-owned domain name to register it should be a partial domain(e.g. `app.tenant.example`).",
			},
			"upstream": schema.StringAttribute{
				Computed:    true,
				Description: "Optional upstream host the customer's CNAME will target. When omitted, defaults to the provider apex. When supplied, must be either the provider apex or `<record>.<provider>` where `<record>` is a cloud-compatible DNS record (A / AAAA / CNAME / ANAME) that already exists in the provider zone. ",
			},
			"protocol": schema.StringAttribute{
				Computed:    true,
				Description: "Optional edge-to-origin protocol. When omitted, inherits the provider domain's load balancing protocol. ",
			},
			"ssl": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"ssl_status":           schema.BoolAttribute{Computed: true},
					"fingerprint_status":   schema.BoolAttribute{Computed: true},
					"hsts_status":          schema.BoolAttribute{Computed: true},
					"hsts_subdomain":       schema.BoolAttribute{Computed: true},
					"hsts_preload":         schema.BoolAttribute{Computed: true},
					"https_redirect":       schema.BoolAttribute{Computed: true},
					"replace_http":         schema.BoolAttribute{Computed: true},
					"quic_status":          schema.BoolAttribute{Computed: true},
					"tls_version":          schema.StringAttribute{Computed: true},
					"hsts_max_age":         schema.StringAttribute{Computed: true},
					"certificate_key_type": schema.StringAttribute{Computed: true},
				},

				Description: "",
			},
			"id": schema.StringAttribute{
				Required:    true,
				Description: "",
			},
			"name": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"certificate_status": schema.StringAttribute{
				Computed:    true,
				Description: "Derived SSL certificate lifecycle status for the customer domain. `valid` when an active edge certificate exists; `pending` when the domain is active and a managed edge order is in progress; `failed` when the domain is active with no active certificate and no in-progress edge order; `unprocessed` when the domain is not active and no active certificate exists. ",
			},
			"certificate_expiry_date": schema.StringAttribute{
				Computed:    true,
				Description: "Expiry date of the active edge certificate. Present only when `certificate_status` is `valid`; otherwise `null`. ",
			},
			"type": schema.StringAttribute{
				Computed:    true,
				Description: "Always `partial` for customer domains (they use CNAME setup).",
			},
			"cname_target": schema.StringAttribute{
				Computed:    true,
				Description: "The hostname customers must add as a CNAME record on `domain` for the domain to become active. Resolves to the configured upstream (provider apex or one of its records). ",
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"updated_at": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
		},
	}
}

func (d *CustomerDomainsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Invalid provider data for customer_domains: %s", err),
		)
		return
	}

	d.client = c
}

func (d *CustomerDomainsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config CustomerDomainsModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respBody, err := d.client.DoRequest(ctx, "GET", fmt.Sprintf("/customer-domains/%v/%v", url.PathEscape(config.Domain.ValueString()), url.PathEscape(config.Id.ValueString())), nil)
	if err != nil {
		resp.Diagnostics.AddError("Error reading customer_domains", err.Error())
		return
	}

	var result map[string]interface{}
	found, err := client.DecodeOne(respBody, true, &result)
	if err != nil {
		resp.Diagnostics.AddError("Error parsing response", err.Error())
		return
	}
	if !found {
		resp.Diagnostics.AddError("Not Found", "The API returned no customer_domains.")
		return
	}

	config.FromReadMap(result, false)

	tflog.Trace(ctx, "read customer_domains data source")
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
