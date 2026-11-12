package ddos

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
)

var _ datasource.DataSource = &ddosSettingsIndexDataSource{}

func DdosSettingsIndexDataSource() datasource.DataSource {
	return &ddosSettingsIndexDataSource{}
}

type ddosSettingsIndexDataSource struct {
	client *client.Client
}

type DdosSettingsIndexDataSourceModel struct {
	DomainName types.String `tfsdk:"domain_name"`
	Data       types.String `tfsdk:"data"`
}

func (d *ddosSettingsIndexDataSource) Metadata(
	ctx context.Context,
	req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_ddos_settings_index"
}

func (d *ddosSettingsIndexDataSource) Schema(
	ctx context.Context,
	req datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Get DDoS settings for a domain",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain name",
			},
			"data": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "DDoS settings data in JSON format",
			},
		},
	}
}

func (d *ddosSettingsIndexDataSource) Configure(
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

func (d *ddosSettingsIndexDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data DdosSettingsIndexDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	domain := data.DomainName.ValueString()

	result, _, err := d.client.SDK().
		DDoSAPI.
		DdosSettingsIndex(ctx, domain).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading DDoS settings",
			fmt.Sprintf("Could not read DDoS settings: %s", err.Error()),
		)
		return
	}

	jsonData, _ := json.Marshal(result)
	data.Data = types.StringValue(string(jsonData))

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
