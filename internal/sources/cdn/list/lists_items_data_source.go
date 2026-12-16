package list

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

var _ datasource.DataSource = &ListsItemsDataSource{}

func NewListsItemsDataSource() datasource.DataSource {
	return &ListsItemsDataSource{}
}

type ListsItemsDataSource struct {
	client *client.Client
}

func (d *ListsItemsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_lists_items"
}

func (d *ListsItemsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches a lists_items data source.",
		Attributes: map[string]schema.Attribute{
			"values": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"value": schema.StringAttribute{Computed: true},
						"desc":  schema.StringAttribute{Computed: true},
					},
				},

				Description: "",
			},
			"message": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"item_id": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
		},
	}
}

func (d *ListsItemsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Invalid provider data for lists_items: %s", err),
		)
		return
	}

	d.client = c
}

func (d *ListsItemsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	resp.Diagnostics.AddError("Not Supported", "Read is not supported for lists_items")
}
