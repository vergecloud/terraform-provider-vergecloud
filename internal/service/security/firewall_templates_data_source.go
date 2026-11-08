package security

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/tfhelper"
)

var _ datasource.DataSource = &firewallTemplatesDataSource{}

// FirewallTemplatesDataSource lists the firewall rule templates provided by the API.
func FirewallTemplatesDataSource() datasource.DataSource {
	return &firewallTemplatesDataSource{}
}

type firewallTemplatesDataSource struct {
	client *client.Client
}

type firewallTemplatesModel struct {
	IDs   []types.String `tfsdk:"ids"`
	Items types.String   `tfsdk:"items"`
}

func (d *firewallTemplatesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_firewall_templates"
}

func (d *firewallTemplatesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "List firewall rule templates.",
		Attributes: map[string]schema.Attribute{
			"ids": schema.ListAttribute{ElementType: types.StringType, Computed: true},
			"items": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Templates as a JSON array.",
			},
		},
	}
}

func (d *firewallTemplatesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	apiClient, err := tfhelper.ClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected Data Source Configure Type", err.Error())
		return
	}

	d.client = apiClient
}

func (d *firewallTemplatesDataSource) Read(ctx context.Context, _ datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	result, httpResp, err := d.client.SDK().FirewallAPI.
		FirewallTemplatesIndex(d.client.AuthContext(ctx)).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to list firewall templates: %s", client.SDKError(err, httpResp)),
		)
		return
	}

	ids := make([]types.String, 0, len(result.GetData()))
	for _, template := range result.GetData() {
		ids = append(ids, types.StringValue(template.GetId()))
	}

	data := firewallTemplatesModel{
		IDs:   ids,
		Items: tfhelper.JSONStringOrNull(result.GetData()),
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
