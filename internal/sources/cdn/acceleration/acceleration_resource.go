package acceleration

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

var _ resource.Resource = &AccelerationResource{}
var _ resource.ResourceWithImportState = &AccelerationResource{}

func NewAccelerationResource() resource.Resource {
	return &AccelerationResource{}
}

type AccelerationResource struct {
	client *client.Client
}

func (r *AccelerationResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_acceleration"
}

func (r *AccelerationResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a acceleration resource.",
		Attributes: map[string]schema.Attribute{
			"status": schema.StringAttribute{
				Computed:    true,
				Optional:    true,
				Description: "",
			},
			"extensions": schema.StringAttribute{
				Computed:    true,
				Optional:    true,
				Description: "JSON-encoded value (use jsonencode).",
			},
			"domain": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Description:   "Domain name",
			},
		},
	}
}

func (r *AccelerationResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Invalid provider data for acceleration: %s", err),
		)
		return
	}

	r.client = c
}

func (r *AccelerationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan AccelerationModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	reqBody, bodyErr := plan.ToBody()
	if bodyErr != nil {
		resp.Diagnostics.AddError("Invalid configuration", bodyErr.Error())
		return
	}

	respBody, err := r.client.DoRequest(ctx, "PATCH", fmt.Sprintf("/acceleration/%v", plan.Domain.ValueString()), reqBody)
	if err != nil {
		resp.Diagnostics.AddError("Error creating acceleration", err.Error())
		return
	}

	// Write responses may be empty or message-only: tolerate that, then refresh via GET.
	result, decErr := client.DecodeObject(respBody)
	if decErr != nil {
		resp.Diagnostics.AddWarning("Unexpected create response", fmt.Sprintf("Could not parse the acceleration create response: %s", decErr))
	}
	plan.FromMap(result)
	if rb, rerr := r.client.DoRequest(ctx, "GET", fmt.Sprintf("/acceleration/%v", plan.Domain.ValueString()), nil); rerr != nil {
		resp.Diagnostics.AddWarning("Could not refresh acceleration", rerr.Error())
	} else if fresh, ferr := client.DecodeObject(rb); ferr != nil {
		resp.Diagnostics.AddWarning("Could not refresh acceleration", ferr.Error())
	} else if fresh != nil {
		plan.FromReadMap(fresh, true)
	}

	tflog.Trace(ctx, "created acceleration resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *AccelerationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state AccelerationModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respBody, err := r.client.DoRequest(ctx, "GET", fmt.Sprintf("/acceleration/%v", state.Domain.ValueString()), nil)
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error reading acceleration", err.Error())
		return
	}

	var result map[string]interface{}
	if err := json.Unmarshal(client.Unwrap(respBody), &result); err != nil {
		resp.Diagnostics.AddError("Error parsing response", err.Error())
		return
	}

	state.FromReadMap(result, false)

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *AccelerationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan AccelerationModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	reqBody, bodyErr := plan.ToBody()
	if bodyErr != nil {
		resp.Diagnostics.AddError("Invalid configuration", bodyErr.Error())
		return
	}

	respBody, err := r.client.DoRequest(ctx, "PATCH", fmt.Sprintf("/acceleration/%v", plan.Domain.ValueString()), reqBody)
	if err != nil {
		resp.Diagnostics.AddError("Error updating acceleration", err.Error())
		return
	}

	// Write responses may be empty or message-only: tolerate that, then refresh via GET.
	result, decErr := client.DecodeObject(respBody)
	if decErr != nil {
		resp.Diagnostics.AddWarning("Unexpected update response", fmt.Sprintf("Could not parse the acceleration update response: %s", decErr))
	}
	plan.FromMap(result)
	if rb, rerr := r.client.DoRequest(ctx, "GET", fmt.Sprintf("/acceleration/%v", plan.Domain.ValueString()), nil); rerr != nil {
		resp.Diagnostics.AddWarning("Could not refresh acceleration", rerr.Error())
	} else if fresh, ferr := client.DecodeObject(rb); ferr != nil {
		resp.Diagnostics.AddWarning("Could not refresh acceleration", ferr.Error())
	} else if fresh != nil {
		plan.FromReadMap(fresh, true)
	}

	tflog.Trace(ctx, "updated acceleration resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *AccelerationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// No delete endpoint available; remove the resource from state.
}

func (r *AccelerationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("domain"), req, resp)
}
