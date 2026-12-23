package response_transforms

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

var _ resource.Resource = &ResponseTransformsResource{}
var _ resource.ResourceWithImportState = &ResponseTransformsResource{}

func NewResponseTransformsResource() resource.Resource {
	return &ResponseTransformsResource{}
}

type ResponseTransformsResource struct {
	client *client.Client
}

func (r *ResponseTransformsResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_response_transforms"
}

func (r *ResponseTransformsResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a response_transforms resource.",
		Attributes: map[string]schema.Attribute{
			"seq": schema.Int64Attribute{
				Required:    true,
				Description: "Priority of the preset within the domain; higher values are applied first",
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "",
			},
			"description": schema.StringAttribute{
				Computed:    true,
				Optional:    true,
				Description: "",
			},
			"transforms": schema.ListNestedAttribute{
				Required: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"condition": schema.StringAttribute{Required: true},
						"actions": schema.ListNestedAttribute{Required: true, NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"type":  schema.StringAttribute{Required: true},
								"mode":  schema.StringAttribute{Required: true},
								"key":   schema.StringAttribute{Required: true},
								"value": schema.StringAttribute{Required: true},
							},
						},
						},
					},
				},

				Description: "",
			},
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
				Description:   "",
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"updated_at": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"domain": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Description:   "Domain name",
			},
		},
	}
}

func (r *ResponseTransformsResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Invalid provider data for response_transforms: %s", err),
		)
		return
	}

	r.client = c
}

func (r *ResponseTransformsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ResponseTransformsModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	reqBody, bodyErr := plan.ToBody()
	if bodyErr != nil {
		resp.Diagnostics.AddError("Invalid configuration", bodyErr.Error())
		return
	}

	respBody, err := r.client.DoRequest(ctx, "POST", fmt.Sprintf("/response-transforms/%v", url.PathEscape(plan.Domain.ValueString())), reqBody)
	if err != nil {
		resp.Diagnostics.AddError("Error creating response_transforms", err.Error())
		return
	}

	// Write responses may be empty or message-only: tolerate that, then refresh via GET.
	result, decErr := client.DecodeObject(respBody, true)
	if decErr != nil {
		resp.Diagnostics.AddWarning("Unexpected create response", fmt.Sprintf("Could not parse the response_transforms create response: %s", decErr))
	}
	planned := plan
	plan.FromMap(result)
	if err := r.refresh(ctx, &plan); err != nil {
		resp.Diagnostics.AddWarning("Could not refresh response_transforms", err.Error())
	}
	plan.keepPlanned(&planned)
	if plan.Id.IsNull() || plan.Id.IsUnknown() {
		resp.Diagnostics.AddError(
			"Missing response_transforms ID",
			"The API response did not contain id; the resource cannot be saved to state.",
		)
		return
	}

	tflog.Trace(ctx, "created response_transforms resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ResponseTransformsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state ResponseTransformsModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respBody, err := r.client.DoRequest(ctx, "GET", fmt.Sprintf("/response-transforms/%v/%v", url.PathEscape(state.Domain.ValueString()), url.PathEscape(state.Id.ValueString())), nil)
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error reading response_transforms", err.Error())
		return
	}

	var result map[string]interface{}
	found, err := client.DecodeOne(respBody, true, &result)
	if err != nil {
		resp.Diagnostics.AddError("Error parsing response", err.Error())
		return
	}
	if !found {
		// An empty body or empty list: the resource no longer exists.
		resp.State.RemoveResource(ctx)
		return
	}

	state.FromReadMap(result, false)

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// refresh reads the response_transforms back after a write, so state holds what the API
// stored; m keeps its values when the API returns nothing.
func (r *ResponseTransformsResource) refresh(ctx context.Context, m *ResponseTransformsModel) error {
	respBody, err := r.client.DoRequest(ctx, "GET", fmt.Sprintf("/response-transforms/%v/%v", url.PathEscape(m.Domain.ValueString()), url.PathEscape(m.Id.ValueString())), nil)
	if err != nil {
		return err
	}
	var result map[string]interface{}
	found, err := client.DecodeOne(respBody, true, &result)
	if found && err == nil {
		m.FromReadMap(result, true)
	}
	return err
}

func (r *ResponseTransformsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan ResponseTransformsModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	reqBody, bodyErr := plan.ToBody()
	if bodyErr != nil {
		resp.Diagnostics.AddError("Invalid configuration", bodyErr.Error())
		return
	}

	respBody, err := r.client.DoRequest(ctx, "PATCH", fmt.Sprintf("/response-transforms/%v/%v", url.PathEscape(plan.Domain.ValueString()), url.PathEscape(plan.Id.ValueString())), reqBody)
	if err != nil {
		resp.Diagnostics.AddError("Error updating response_transforms", err.Error())
		return
	}

	// Write responses may be empty or message-only: tolerate that, then refresh via GET.
	result, decErr := client.DecodeObject(respBody, true)
	if decErr != nil {
		resp.Diagnostics.AddWarning("Unexpected update response", fmt.Sprintf("Could not parse the response_transforms update response: %s", decErr))
	}
	planned := plan
	plan.FromMap(result)
	if err := r.refresh(ctx, &plan); err != nil {
		resp.Diagnostics.AddWarning("Could not refresh response_transforms", err.Error())
	}
	plan.keepPlanned(&planned)

	tflog.Trace(ctx, "updated response_transforms resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ResponseTransformsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state ResponseTransformsModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.DoRequest(ctx, "DELETE", fmt.Sprintf("/response-transforms/%v/%v", url.PathEscape(state.Domain.ValueString()), url.PathEscape(state.Id.ValueString())), nil)
	if err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Error deleting response_transforms", err.Error())
		return
	}

	tflog.Trace(ctx, "deleted response_transforms resource")
}

func (r *ResponseTransformsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	if len(parts) != 2 {
		resp.Diagnostics.AddError("Invalid import ID", "expected format: <domain>/<id>")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}
