// Package provider implements the VergeCloud Terraform provider.
package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/models"
)

// FirewallRulesDataSource provides access to firewall rules for a domain.
type FirewallRulesDataSource struct {
	client *client.Client
}

// FirewallRulesDataSourceModel describes the data source data model.
type FirewallRulesDataSourceModel struct {
	DomainName types.String        `tfsdk:"domain_name"`
	Rules      []FirewallRuleModel `tfsdk:"rules"`
}

// FirewallRuleModel describes a firewall rule in the data source.
type FirewallRuleModel struct {
	ID            types.String `tfsdk:"id"`
	Name          types.String `tfsdk:"name"`
	FilterExpr    types.String `tfsdk:"filter_expr"`
	Action        types.String `tfsdk:"action"`
	ActionDetails types.Map    `tfsdk:"action_details"`
	Note          types.String `tfsdk:"note"`
	Priority      types.Int64  `tfsdk:"priority"`
	IsEnabled     types.Bool   `tfsdk:"is_enabled"`
}

// NewFirewallRulesDataSource creates a new firewall rules data source.
func NewFirewallRulesDataSource() datasource.DataSource {
	return &FirewallRulesDataSource{}
}

// Metadata sets the data source type name.
func (d *FirewallRulesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_firewall_rules"
}

// Schema defines the schema for the firewall rules data source.
func (d *FirewallRulesDataSource) Schema(
	_ context.Context,
	_ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Fetch firewall rules for a domain.",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				MarkdownDescription: "The domain name to fetch firewall rules for.",
				Required:            true,
			},
			"rules": schema.ListNestedAttribute{
				MarkdownDescription: "List of firewall rules.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							MarkdownDescription: "Firewall rule identifier.",
							Computed:            true,
						},
						"name": schema.StringAttribute{
							MarkdownDescription: "Name of the firewall rule.",
							Computed:            true,
						},
						"filter_expr": schema.StringAttribute{
							MarkdownDescription: "Filter expression for the firewall rule.",
							Computed:            true,
						},
						"action": schema.StringAttribute{
							MarkdownDescription: "Action to take when rule matches.",
							Computed:            true,
						},
						"action_details": schema.MapAttribute{
							MarkdownDescription: "Additional details for the action.",
							Computed:            true,
							ElementType:         types.StringType,
						},
						"note": schema.StringAttribute{
							MarkdownDescription: "Note or description for the firewall rule.",
							Computed:            true,
						},
						"priority": schema.Int64Attribute{
							MarkdownDescription: "Priority of the firewall rule.",
							Computed:            true,
						},
						"is_enabled": schema.BoolAttribute{
							MarkdownDescription: "Whether the firewall rule is enabled.",
							Computed:            true,
						},
					},
				},
			},
		},
	}
}

// Configure sets up the data source with the provider client.
func (d *FirewallRulesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T", req.ProviderData),
		)

		return
	}

	d.client = client
}

// Read fetches firewall rules data.
func (d *FirewallRulesDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data FirewallRulesDataSourceModel

	// Read Terraform configuration data into the model
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Build the API path with domain parameter
	path := d.client.BuildPath(
		"/v1/firewall/{domain}/rules", map[string]string{
			"domain": data.DomainName.ValueString(),
		},
	)

	// Make API call to get firewall rules
	var apiResponse struct {
		Body []models.FirewallRule `json:"body"`
	}

	err := d.client.Get(ctx, path, &apiResponse)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read firewall rules, got error: %s", err),
		)
		return
	}

	// Map API response to data source model
	rules := make([]FirewallRuleModel, len(apiResponse.Body))
	for i, rule := range apiResponse.Body {
		// Convert action details to map
		var actionDetailsMap types.Map
		if rule.ActionDetails != nil {
			actionDetailsMapValue, diags := types.MapValueFrom(ctx, types.StringType, rule.ActionDetails)
			resp.Diagnostics.Append(diags...)
			if resp.Diagnostics.HasError() {
				return
			}
			actionDetailsMap = actionDetailsMapValue
		} else {
			actionDetailsMap = types.MapNull(types.StringType)
		}

		rules[i] = FirewallRuleModel{
			ID:            types.StringValue(rule.ID),
			Name:          types.StringValue(rule.Name),
			FilterExpr:    types.StringValue(rule.FilterExpr),
			Action:        types.StringValue(rule.Action),
			ActionDetails: actionDetailsMap,
			Note:          types.StringValue(rule.Note),
			Priority:      types.Int64Value(int64(rule.Priority)),
			IsEnabled:     types.BoolValue(rule.IsEnabled),
		}
	}

	data.Rules = rules

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
