package waf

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

var _ resource.Resource = &WafSettingsResource{}
var _ resource.ResourceWithImportState = &WafSettingsResource{}

func NewWafSettingsResource() resource.Resource {
	return &WafSettingsResource{}
}

type WafSettingsResource struct {
	client *client.Client
}

func (r *WafSettingsResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_waf_settings"
}

func (r *WafSettingsResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a waf_settings resource.",
		Attributes: map[string]schema.Attribute{
			"is_enabled": schema.BoolAttribute{
				Computed:    true,
				Description: "",
			},
			"mode": schema.StringAttribute{
				Computed:    true,
				Optional:    true,
				Description: "",
			},
			"log_redaction": schema.StringAttribute{
				Computed:    true,
				Optional:    true,
				Description: "JSON-encoded value (use jsonencode).",
			},
			"packages": schema.StringAttribute{
				Computed:    true,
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

func (r *WafSettingsResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Invalid provider data for waf_settings: %s", err),
		)
		return
	}

	r.client = c
}

func (r *WafSettingsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan WafSettingsModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	reqBody, bodyErr := plan.ToBody()
	if bodyErr != nil {
		resp.Diagnostics.AddError("Invalid configuration", bodyErr.Error())
		return
	}

	respBody, err := r.client.DoRequest(ctx, "PATCH", fmt.Sprintf("/waf/%v/settings", plan.Domain.ValueString()), reqBody)
	if err != nil {
		resp.Diagnostics.AddError("Error creating waf_settings", err.Error())
		return
	}

	// Write responses may be empty or message-only: tolerate that, then refresh via GET.
	result, decErr := client.DecodeObject(respBody)
	if decErr != nil {
		resp.Diagnostics.AddWarning("Unexpected create response", fmt.Sprintf("Could not parse the waf_settings create response: %s", decErr))
	}
	plan.FromMap(result)
	if rb, rerr := r.client.DoRequest(ctx, "GET", fmt.Sprintf("/waf/%v/settings", plan.Domain.ValueString()), nil); rerr != nil {
		resp.Diagnostics.AddWarning("Could not refresh waf_settings", rerr.Error())
	} else if fresh, ferr := client.DecodeObject(rb); ferr != nil {
		resp.Diagnostics.AddWarning("Could not refresh waf_settings", ferr.Error())
	} else if fresh != nil {
		plan.FromReadMap(fresh, true)
	}

	tflog.Trace(ctx, "created waf_settings resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *WafSettingsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state WafSettingsModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respBody, err := r.client.DoRequest(ctx, "GET", fmt.Sprintf("/waf/%v/settings", state.Domain.ValueString()), nil)
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error reading waf_settings", err.Error())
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

func (r *WafSettingsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan WafSettingsModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	reqBody, bodyErr := plan.ToBody()
	if bodyErr != nil {
		resp.Diagnostics.AddError("Invalid configuration", bodyErr.Error())
		return
	}

	respBody, err := r.client.DoRequest(ctx, "PATCH", fmt.Sprintf("/waf/%v/settings", plan.Domain.ValueString()), reqBody)
	if err != nil {
		resp.Diagnostics.AddError("Error updating waf_settings", err.Error())
		return
	}

	// Write responses may be empty or message-only: tolerate that, then refresh via GET.
	result, decErr := client.DecodeObject(respBody)
	if decErr != nil {
		resp.Diagnostics.AddWarning("Unexpected update response", fmt.Sprintf("Could not parse the waf_settings update response: %s", decErr))
	}
	plan.FromMap(result)
	if rb, rerr := r.client.DoRequest(ctx, "GET", fmt.Sprintf("/waf/%v/settings", plan.Domain.ValueString()), nil); rerr != nil {
		resp.Diagnostics.AddWarning("Could not refresh waf_settings", rerr.Error())
	} else if fresh, ferr := client.DecodeObject(rb); ferr != nil {
		resp.Diagnostics.AddWarning("Could not refresh waf_settings", ferr.Error())
	} else if fresh != nil {
		plan.FromReadMap(fresh, true)
	}

	tflog.Trace(ctx, "updated waf_settings resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *WafSettingsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// No delete endpoint available; remove the resource from state.
}

func (r *WafSettingsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("domain"), req, resp)
}
