package response_transforms

import (
	"context"
	"fmt"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

var _ datasource.DataSource = &ResponseTransformsDataSource{}

func NewResponseTransformsDataSource() datasource.DataSource {
	return &ResponseTransformsDataSource{}
}

type ResponseTransformsDataSource struct {
	client *client.Client
}

func (d *ResponseTransformsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_response_transforms"
}

func (d *ResponseTransformsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches a response_transforms data source.",
		Attributes: map[string]schema.Attribute{
			"seq": schema.Int64Attribute{
				Computed:    true,
				Description: "Priority of the preset within the domain; higher values are applied first",
			},
			"name": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"description": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"transforms": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"condition": schema.StringAttribute{Computed: true},
						"actions": schema.ListNestedAttribute{Computed: true, NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"type":  schema.StringAttribute{Computed: true},
								"mode":  schema.StringAttribute{Computed: true},
								"key":   schema.StringAttribute{Computed: true},
								"value": schema.StringAttribute{Computed: true},
							},
						},
						},
					},
				},

				Description: "",
			},
			"id": schema.StringAttribute{
				Required:    true,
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
			"domain": schema.StringAttribute{
				Required:    true,
				Description: "Domain name",
			},
		},
	}
}

func (d *ResponseTransformsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Invalid provider data for response_transforms: %s", err),
		)
		return
	}

	d.client = c
}

func (d *ResponseTransformsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config ResponseTransformsModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respBody, err := d.client.DoRequest(ctx, "GET", fmt.Sprintf("/response-transforms/%v/%v", url.PathEscape(config.Domain.ValueString()), url.PathEscape(config.Id.ValueString())), nil)
	if err != nil {
		resp.Diagnostics.AddError("Error reading response_transforms", err.Error())
		return
	}

	var result map[string]interface{}
	found, err := client.DecodeOne(respBody, true, &result)
	if err != nil {
		resp.Diagnostics.AddError("Error parsing response", err.Error())
		return
	}
	if !found {
		resp.Diagnostics.AddError("Not Found", "The API returned no response_transforms.")
		return
	}

	config.FromReadMap(result, false)

	tflog.Trace(ctx, "read response_transforms data source")
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
