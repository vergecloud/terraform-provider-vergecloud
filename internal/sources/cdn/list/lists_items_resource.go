package list

import (
	"context"
	"fmt"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

var _ resource.Resource = &ListsItemsResource{}
var _ resource.ResourceWithImportState = &ListsItemsResource{}

func NewListsItemsResource() resource.Resource {
	return &ListsItemsResource{}
}

type ListsItemsResource struct {
	client *client.Client
}

func (r *ListsItemsResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_lists_items"
}

func (r *ListsItemsResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a lists_items resource.",
		Attributes: map[string]schema.Attribute{
			"values": schema.ListNestedAttribute{
				Computed:      true,
				Optional:      true,
				PlanModifiers: []planmodifier.List{listplanmodifier.RequiresReplace()},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"value": schema.StringAttribute{Optional: true, Computed: true},
						"desc":  schema.StringAttribute{Optional: true, Computed: true},
					},
				},

				Description: "",
			},
			"message": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"id": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Description:   "",
			},
			"item_id": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Description:   "",
			},
		},
	}
}

func (r *ListsItemsResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Invalid provider data for lists_items: %s", err),
		)
		return
	}

	r.client = c
}

func (r *ListsItemsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ListsItemsModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	reqBody, bodyErr := plan.ToBody()
	if bodyErr != nil {
		resp.Diagnostics.AddError("Invalid configuration", bodyErr.Error())
		return
	}

	respBody, err := r.client.DoRequest(ctx, "POST", fmt.Sprintf("/lists/%v/items", url.PathEscape(plan.Id.ValueString())), reqBody)
	if err != nil {
		resp.Diagnostics.AddError("Error creating lists_items", err.Error())
		return
	}

	// Write responses may be empty or message-only: tolerate that, then refresh via GET.
	result, decErr := client.DecodeObject(respBody, false)
	if decErr != nil {
		resp.Diagnostics.AddWarning("Unexpected create response", fmt.Sprintf("Could not parse the lists_items create response: %s", decErr))
	}
	planned := plan
	plan.FromMap(result)
	plan.keepPlanned(&planned)

	tflog.Trace(ctx, "created lists_items resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ListsItemsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	// No read endpoint available; keep existing state as-is.
}

func (r *ListsItemsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	// Every configurable attribute requires replacement, so this is never planned;
	// saving the plan would record changes the API never received.
	resp.Diagnostics.AddError("Not Supported", "lists_items has no update endpoint; changes require replacement")
}

func (r *ListsItemsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state ListsItemsModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.DoRequest(ctx, "DELETE", fmt.Sprintf("/lists/%v/items/%v", url.PathEscape(state.Id.ValueString()), url.PathEscape(state.ItemId.ValueString())), nil)
	if err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Error deleting lists_items", err.Error())
		return
	}

	tflog.Trace(ctx, "deleted lists_items resource")
}

func (r *ListsItemsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Without a read endpoint the imported ID cannot be turned into state.
	resp.Diagnostics.AddError("Not Supported", "Import is not supported for lists_items")
}
