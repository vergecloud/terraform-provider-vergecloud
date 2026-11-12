package advancedlb

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
)

var _ datasource.DataSource = &advancedLoadBalancersDataSource{}

func AdvancedLoadBalancersDataSource() datasource.DataSource {
	return &advancedLoadBalancersDataSource{}
}

type advancedLoadBalancersDataSource struct {
	client *client.Client
}

type AdvancedLoadBalancersDataSourceModel struct {
	DomainName types.String           `tfsdk:"domain_name"`
	Items      []AdvancedLoadBalancer `tfsdk:"items"`
}

type AdvancedLoadBalancer struct {
	ID           types.String `tfsdk:"id"`
	Name         types.String `tfsdk:"name"`
	Description  types.String `tfsdk:"description"`
	RecordType   types.String `tfsdk:"record_type"`
	SteeringMode types.String `tfsdk:"steering_mode"`
	AnswerMode   types.String `tfsdk:"answer_mode"`
}

func (d *advancedLoadBalancersDataSource) Metadata(
	ctx context.Context,
	req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_advanced_load_balancers"
}

func (d *advancedLoadBalancersDataSource) Schema(
	ctx context.Context,
	req datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Query advanced load balancers for a domain",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain name",
			},
			"items": schema.ListNestedAttribute{
				Computed:            true,
				MarkdownDescription: "List of advanced load balancers",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Load balancer ID",
						},
						"name": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Load balancer name",
						},
						"description": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Load balancer description",
						},
						"record_type": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Record type",
						},
						"steering_mode": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Steering mode",
						},
						"answer_mode": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Answer mode",
						},
					},
				},
			},
		},
	}
}

func (d *advancedLoadBalancersDataSource) Configure(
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

func (d *advancedLoadBalancersDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data AdvancedLoadBalancersDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	domain := data.DomainName.ValueString()

	result, _, err := d.client.SDK().
		AdvancedLoadBalancingAPI.
		AdvancedLoadBalancersIndex(ctx, domain).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading advanced load balancers",
			fmt.Sprintf("Could not read ALBs: %s", err.Error()),
		)
		return
	}

	// Map response to items
	data.Items = make([]AdvancedLoadBalancer, 0)
	if result.Data != nil {
		for _, alb := range result.Data {
			item := AdvancedLoadBalancer{}
			if alb.Id != nil {
				item.ID = types.StringValue(*alb.Id)
			}
			if alb.Name != nil {
				item.Name = types.StringValue(*alb.Name)
			}
			if alb.Description.Get() != nil {
				item.Description = types.StringValue(*alb.Description.Get())
			}
			if alb.RecordType != nil {
				item.RecordType = types.StringValue(*alb.RecordType)
			}
			if alb.SteeringMode != nil {
				item.SteeringMode = types.StringValue(*alb.SteeringMode)
			}
			if alb.AnswerMode != nil {
				item.AnswerMode = types.StringValue(*alb.AnswerMode)
			}
			data.Items = append(data.Items, item)
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
