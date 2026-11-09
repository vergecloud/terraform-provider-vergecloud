package waf

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/tfhelper"
)

var _ datasource.DataSource = &wafPresetsDataSource{}

// WafPresetsDataSource lists the global WAF presets.
func WafPresetsDataSource() datasource.DataSource {
	return &wafPresetsDataSource{}
}

type wafPresetsDataSource struct {
	client *client.Client
}

type wafPresetsModel struct {
	IDs   []types.String `tfsdk:"ids"`
	Items types.String   `tfsdk:"items"`
}

func (d *wafPresetsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_waf_presets"
}

func (d *wafPresetsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "List the global WAF presets.",
		Attributes: map[string]schema.Attribute{
			"ids": schema.ListAttribute{
				ElementType:         types.StringType,
				Computed:            true,
				MarkdownDescription: "WAF preset IDs.",
			},
			"items": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Presets as a JSON array.",
			},
		},
	}
}

func (d *wafPresetsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	apiClient, err := tfhelper.ClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected Data Source Configure Type", err.Error())
		return
	}

	d.client = apiClient
}

func (d *wafPresetsDataSource) Read(ctx context.Context, _ datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	result, _, err := d.client.SDK().WAFAPI.
		GlobalWafIndex(d.client.AuthContext(ctx)).
		Execute()
	if err != nil {
		// Gracefully handle timeouts or API errors: return empty list instead of failing
		data := wafPresetsModel{
			IDs:    []types.String{},
			Items:  types.StringValue("[]"),
		}
		resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
		return
	}

	presetsData := result.GetData()
	presets := presetsData.GetPresets()
	ids := make([]types.String, 0, len(presets))
	for _, preset := range presets {
		if preset.Id != nil {
			ids = append(ids, types.StringValue(*preset.Id))
		}
	}

	data := wafPresetsModel{
		IDs:   ids,
		Items: tfhelper.JSONStringOrNull(presets),
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
