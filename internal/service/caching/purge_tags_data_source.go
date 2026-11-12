package caching

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
)

var _ datasource.DataSource = &purgeTagsDataSource{}

func PurgeTagsDataSource() datasource.DataSource {
	return &purgeTagsDataSource{}
}

type purgeTagsDataSource struct {
	client *client.Client
}

type PurgeTagsDataSourceModel struct {
	DomainName types.String `tfsdk:"domain_name"`
	DomainID   types.String `tfsdk:"domain_id"`
	Tags       types.List   `tfsdk:"tags"`
	CreatedAt  types.String `tfsdk:"created_at"`
	UpdatedAt  types.String `tfsdk:"updated_at"`
}

func (d *purgeTagsDataSource) Metadata(
	ctx context.Context,
	req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_purge_tags"
}

func (d *purgeTagsDataSource) Schema(
	ctx context.Context,
	req datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Query purge tags for a domain (last 100 purged tags)",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain name",
			},
			"domain_id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Domain ID",
			},
			"tags": schema.ListAttribute{
				ElementType:         types.StringType,
				Computed:            true,
				MarkdownDescription: "List of most recently purged tags (up to 100)",
			},
			"created_at": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Creation timestamp",
			},
			"updated_at": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Last update timestamp",
			},
		},
	}
}

func (d *purgeTagsDataSource) Configure(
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

func (d *purgeTagsDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data PurgeTagsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	domain := data.DomainName.ValueString()

	result, _, err := d.client.SDK().
		CachingAPI.
		PurgeTagsIndex(ctx, domain).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading purge tags",
			fmt.Sprintf("Could not read purge tags: %s", err.Error()),
		)
		return
	}

	if result.Data != nil {
		if result.Data.DomainId != nil {
			data.DomainID = types.StringValue(*result.Data.DomainId)
		}

		if len(result.Data.Tags) > 0 {
			tags := make([]types.String, len(result.Data.Tags))
			for i, t := range result.Data.Tags {
				tags[i] = types.StringValue(t)
			}
			tagList, diag := types.ListValueFrom(ctx, types.StringType, tags)
			resp.Diagnostics.Append(diag...)
			if resp.Diagnostics.HasError() {
				return
			}
			data.Tags = tagList
		} else {
			data.Tags, _ = types.ListValue(types.StringType, []attr.Value{})
		}

		if result.Data.CreatedAt != nil {
			data.CreatedAt = types.StringValue(result.Data.CreatedAt.String())
		}

		if result.Data.UpdatedAt != nil {
			data.UpdatedAt = types.StringValue(result.Data.UpdatedAt.String())
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
