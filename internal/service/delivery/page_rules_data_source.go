// Package delivery implements VergeCloud delivery Terraform types.
package delivery

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/models"
)

type pageRulesDataSource struct {
	client *client.Client
}

// PageRulesDataSourceModel describes the data source data model.
type PageRulesDataSourceModel struct {
	DomainName types.String        `tfsdk:"domain_name"`
	PageRules  []PageRuleItemModel `tfsdk:"page_rules"`
}

// PageRuleItemModel is a single page rule entry in the data source.
type PageRuleItemModel struct {
	ID         types.String `tfsdk:"id"`
	Seq        types.Int64  `tfsdk:"seq"`
	URL        types.String `tfsdk:"url"`
	CacheLevel types.String `tfsdk:"cache_level"`
	WAFStatus  types.Bool   `tfsdk:"waf_status"`
	Status     types.Bool   `tfsdk:"status"`
}

func PageRulesDataSource() datasource.DataSource {
	return &pageRulesDataSource{}
}

// Metadata sets the data source type name.
func (d *pageRulesDataSource) Metadata(
	_ context.Context,
	req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_page_rules"
}

// Schema defines the schema for the page rules data source.
func (d *pageRulesDataSource) Schema(
	_ context.Context,
	_ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Fetch page rules for a domain.",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				MarkdownDescription: "The domain name to fetch page rules for.",
				Required:            true,
			},
			"page_rules": schema.ListNestedAttribute{
				MarkdownDescription: "List of page rules.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							MarkdownDescription: "The page rule ID.",
							Computed:            true,
						},
						"seq": schema.Int64Attribute{
							MarkdownDescription: "Order of the page rule (seq).",
							Computed:            true,
						},
						"url": schema.StringAttribute{
							MarkdownDescription: "URL pattern for the page rule.",
							Computed:            true,
						},
						"cache_level": schema.StringAttribute{
							MarkdownDescription: "Cache level (off, uri, query_string).",
							Computed:            true,
						},
						"waf_status": schema.BoolAttribute{
							MarkdownDescription: "Whether WAF is enabled for the page rule.",
							Computed:            true,
						},
						"status": schema.BoolAttribute{
							MarkdownDescription: "Whether the page rule is enabled.",
							Computed:            true,
						},
					},
				},
			},
		},
	}
}

// Configure sets up the data source with the provider client.
func (d *pageRulesDataSource) Configure(
	_ context.Context,
	req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	if req.ProviderData == nil {
		return
	}

	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T", req.ProviderData),
		)
		return
	}

	d.client = c
}

// Read fetches page rules data.
func (d *pageRulesDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data PageRulesDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	path := d.client.BuildPath(
		"/cdn/v1/page-rules/{domain}", map[string]string{
			"domain": data.DomainName.ValueString(),
		},
	)

	var apiRules []models.PageRule
	if err := d.client.Get(ctx, path, &apiRules); err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read page rules, got error: %s", err),
		)
		return
	}

	items := make([]PageRuleItemModel, len(apiRules))
	for i, r := range apiRules {
		items[i] = PageRuleItemModel{
			ID:         types.StringValue(r.ID),
			Seq:        types.Int64Value(int64(r.Seq)),
			URL:        types.StringValue(r.URL),
			CacheLevel: types.StringValue(r.CacheLevel),
			WAFStatus:  types.BoolValue(r.WAFStatus),
			Status:     types.BoolValue(r.Status),
		}
	}

	data.PageRules = items
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
