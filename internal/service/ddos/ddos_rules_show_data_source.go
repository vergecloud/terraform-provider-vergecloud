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

var _ datasource.DataSource = &ddosRulesShowDataSource{}

func DdosRulesShowDataSource() datasource.DataSource {
	return &ddosRulesShowDataSource{}
}

type ddosRulesShowDataSource struct {
	client *client.Client
}

type DdosRulesShowDataSourceModel struct {
	DomainName types.String `tfsdk:"domain_name"`
	RuleID     types.String `tfsdk:"rule_id"`
	Data       types.String `tfsdk:"data"`
}

func (d *ddosRulesShowDataSource) Metadata(
	ctx context.Context,
	req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_ddos_rules_show"
}

func (d *ddosRulesShowDataSource) Schema(
	ctx context.Context,
	req datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Get specific DDoS rule for a domain",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain name",
			},
			"rule_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "DDoS rule ID",
			},
			"data": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "DDoS rule data in JSON format",
			},
		},
	}
}

func (d *ddosRulesShowDataSource) Configure(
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

func (d *ddosRulesShowDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data DdosRulesShowDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	domain := data.DomainName.ValueString()
	ruleID := data.RuleID.ValueString()

	result, _, err := d.client.SDK().
		DDoSAPI.
		DdosRulesShow(ctx, domain, ruleID).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading DDoS rule",
			fmt.Sprintf("Could not read DDoS rule: %s", err.Error()),
		)
		return
	}

	jsonData, _ := json.Marshal(result)
	data.Data = types.StringValue(string(jsonData))

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
