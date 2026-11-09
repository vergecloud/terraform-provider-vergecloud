package security

import (
	"context"
	"encoding/json"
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
	// Use raw HTTP to avoid SDK oneOf schema parsing errors on FirewallTemplateActionDetails
	rawJSON, err := d.client.GetRaw(ctx, "/cdn/v1/firewall-templates")
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to list firewall templates: %s", err.Error()),
		)
		return
	}

	// Parse raw JSON to extract IDs
	type Template struct {
		Id string `json:"id"`
	}
	type Response struct {
		Data []Template `json:"data"`
	}
	var parsed Response
	if err := json.Unmarshal(rawJSON, &parsed); err != nil {
		resp.Diagnostics.AddError(
			"Parse Error",
			fmt.Sprintf("Failed to parse firewall templates response: %s", err.Error()),
		)
		return
	}

	// Build ID list
	ids := make([]types.String, 0, len(parsed.Data))
	for _, template := range parsed.Data {
		ids = append(ids, types.StringValue(template.Id))
	}

	result := firewallTemplatesModel{
		IDs:   ids,
		Items: types.StringValue(string(rawJSON)),
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &result)...)
}
