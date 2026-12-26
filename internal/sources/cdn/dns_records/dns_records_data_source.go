package dns_records

import (
	"context"
	"fmt"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

var _ datasource.DataSource = &DnsRecordsDataSource{}

func NewDnsRecordsDataSource() datasource.DataSource {
	return &DnsRecordsDataSource{}
}

type DnsRecordsDataSource struct {
	client *client.Client
}

func (d *DnsRecordsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_dns_records"
}

func (d *DnsRecordsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches a dns_records data source.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Required:    true,
				Description: "",
			},
			"name": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"ttl": schema.Int64Attribute{
				Computed:    true,
				Description: "",
			},
			"cloud": schema.BoolAttribute{
				Computed:    true,
				Description: "",
			},
			"upstream_https": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"ip_filter_mode": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"count":      schema.StringAttribute{Computed: true},
					"order":      schema.StringAttribute{Computed: true},
					"geo_filter": schema.StringAttribute{Computed: true},
				},

				Description: "",
			},
			"is_protected": schema.BoolAttribute{
				Computed:    true,
				Description: "Protected records cannot be modified or deleted by user.",
			},
			"usage": schema.StringAttribute{
				Computed:    true,
				Description: "JSON-encoded value (use jsonencode).",
			},
			"advanced_load_balancer_id": schema.StringAttribute{
				Computed:    true,
				Description: "Owner identifier of the Advanced Load Balancer that manages this record. Present when usage includes advanced-load-balancer.",
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"updated_at": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"a": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"ip":      schema.StringAttribute{Computed: true},
						"port":    schema.Int64Attribute{Computed: true},
						"weight":  schema.Int64Attribute{Computed: true},
						"country": schema.StringAttribute{Computed: true},
					},
				},

				Description: "Value of a `a` record; set exactly when type is \"a\".",
			},
			"aaaa": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"ip":      schema.StringAttribute{Computed: true},
						"port":    schema.Int64Attribute{Computed: true},
						"weight":  schema.Int64Attribute{Computed: true},
						"country": schema.StringAttribute{Computed: true},
					},
				},

				Description: "Value of a `aaaa` record; set exactly when type is \"aaaa\".",
			},
			"aname": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"location":    schema.StringAttribute{Computed: true},
					"host_header": schema.StringAttribute{Computed: true},
					"port":        schema.Int64Attribute{Computed: true},
				},

				Description: "Value of a `aname` record; set exactly when type is \"aname\".",
			},
			"caa": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"value": schema.StringAttribute{Computed: true},
					"tag":   schema.StringAttribute{Computed: true},
				},

				Description: "Value of a `caa` record; set exactly when type is \"caa\".",
			},
			"cname": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"host":        schema.StringAttribute{Computed: true},
					"host_header": schema.StringAttribute{Computed: true},
					"port":        schema.Int64Attribute{Computed: true},
				},

				Description: "Value of a `cname` record; set exactly when type is \"cname\".",
			},
			"dkim": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"text": schema.StringAttribute{Computed: true},
				},

				Description: "Value of a `dkim` record; set exactly when type is \"dkim\".",
			},
			"mx": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"host":     schema.StringAttribute{Computed: true},
					"priority": schema.Int64Attribute{Computed: true},
				},

				Description: "Value of a `mx` record; set exactly when type is \"mx\".",
			},
			"ns": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"host": schema.StringAttribute{Computed: true},
				},

				Description: "Value of a `ns` record; set exactly when type is \"ns\".",
			},
			"ptr": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"domain": schema.StringAttribute{Computed: true},
				},

				Description: "Value of a `ptr` record; set exactly when type is \"ptr\".",
			},
			"spf": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"text": schema.StringAttribute{Computed: true},
				},

				Description: "Value of a `spf` record; set exactly when type is \"spf\".",
			},
			"srv": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"target":   schema.StringAttribute{Computed: true},
					"port":     schema.Int64Attribute{Computed: true},
					"weight":   schema.Int64Attribute{Computed: true},
					"priority": schema.Int64Attribute{Computed: true},
				},

				Description: "Value of a `srv` record; set exactly when type is \"srv\".",
			},
			"tlsa": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"usage":         schema.StringAttribute{Computed: true},
					"selector":      schema.StringAttribute{Computed: true},
					"matching_type": schema.StringAttribute{Computed: true},
					"certificate":   schema.StringAttribute{Computed: true},
				},

				Description: "Value of a `tlsa` record; set exactly when type is \"tlsa\".",
			},
			"txt": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"text": schema.StringAttribute{Computed: true},
				},

				Description: "Value of a `txt` record; set exactly when type is \"txt\".",
			},
			"type": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"domain": schema.StringAttribute{
				Required:    true,
				Description: "Domain name",
			},
		},
	}
}

func (d *DnsRecordsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Invalid provider data for dns_records: %s", err),
		)
		return
	}

	d.client = c
}

func (d *DnsRecordsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config DnsRecordsModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respBody, err := d.client.DoRequest(ctx, "GET", fmt.Sprintf("/dns/%v/records/%v", url.PathEscape(config.Domain.ValueString()), url.PathEscape(config.Id.ValueString())), nil)
	if err != nil {
		resp.Diagnostics.AddError("Error reading dns_records", err.Error())
		return
	}

	var result map[string]interface{}
	found, err := client.DecodeOne(respBody, true, &result)
	if err != nil {
		resp.Diagnostics.AddError("Error parsing response", err.Error())
		return
	}
	if !found {
		resp.Diagnostics.AddError("Not Found", "The API returned no dns_records.")
		return
	}

	config.FromReadMap(result, false)

	tflog.Trace(ctx, "read dns_records data source")
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
