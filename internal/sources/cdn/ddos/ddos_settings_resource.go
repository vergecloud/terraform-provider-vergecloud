package ddos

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

var _ resource.Resource = &DdosSettingsResource{}
var _ resource.ResourceWithImportState = &DdosSettingsResource{}

func NewDdosSettingsResource() resource.Resource {
	return &DdosSettingsResource{}
}

type DdosSettingsResource struct {
	client *client.Client
}

func (r *DdosSettingsResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ddos_settings"
}

func (r *DdosSettingsResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a ddos_settings resource.",
		Attributes: map[string]schema.Attribute{
			"is_enabled": schema.BoolAttribute{
				Computed:    true,
				Description: "",
			},
			"protection_mode": schema.StringAttribute{
				Computed:    true,
				Optional:    true,
				Description: "",
			},
			"captcha_service": schema.StringAttribute{
				Computed:    true,
				Optional:    true,
				Description: "",
			},
			"site_key": schema.StringAttribute{
				Computed:    true,
				Optional:    true,
				Description: "it can be configured when the captcha_service is set to arcaptcha",
			},
			"secret_key": schema.StringAttribute{
				Computed:    true,
				Optional:    true,
				Description: "it can be configured when the captcha_service is set to arcaptcha",
			},
			"ttl": schema.Int64Attribute{
				Computed:    true,
				Optional:    true,
				Description: "Time in seconds for cookie max-age",
			},
			"https_only": schema.BoolAttribute{
				Computed:    true,
				Optional:    true,
				Description: "Adds \"SameSite=None; Secure\" to set-cookie header",
			},
			"preflight": schema.StringAttribute{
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

func (r *DdosSettingsResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Invalid provider data for ddos_settings: %s", err),
		)
		return
	}

	r.client = c
}

func (r *DdosSettingsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan DdosSettingsModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	reqBody, bodyErr := plan.ToBody()
	if bodyErr != nil {
		resp.Diagnostics.AddError("Invalid configuration", bodyErr.Error())
		return
	}

	respBody, err := r.client.DoRequest(ctx, "PATCH", fmt.Sprintf("/ddos/%v/settings", plan.Domain.ValueString()), reqBody)
	if err != nil {
		resp.Diagnostics.AddError("Error creating ddos_settings", err.Error())
		return
	}

	// Write responses may be empty or message-only: tolerate that, then refresh via GET.
	result, decErr := client.DecodeObject(respBody)
	if decErr != nil {
		resp.Diagnostics.AddWarning("Unexpected create response", fmt.Sprintf("Could not parse the ddos_settings create response: %s", decErr))
	}
	plan.FromMap(result)
	if rb, rerr := r.client.DoRequest(ctx, "GET", fmt.Sprintf("/ddos/%v/settings", plan.Domain.ValueString()), nil); rerr != nil {
		resp.Diagnostics.AddWarning("Could not refresh ddos_settings", rerr.Error())
	} else if fresh, ferr := client.DecodeObject(rb); ferr != nil {
		resp.Diagnostics.AddWarning("Could not refresh ddos_settings", ferr.Error())
	} else if fresh != nil {
		plan.FromReadMap(fresh, true)
	}

	tflog.Trace(ctx, "created ddos_settings resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *DdosSettingsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state DdosSettingsModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respBody, err := r.client.DoRequest(ctx, "GET", fmt.Sprintf("/ddos/%v/settings", state.Domain.ValueString()), nil)
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error reading ddos_settings", err.Error())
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

func (r *DdosSettingsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan DdosSettingsModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	reqBody, bodyErr := plan.ToBody()
	if bodyErr != nil {
		resp.Diagnostics.AddError("Invalid configuration", bodyErr.Error())
		return
	}

	respBody, err := r.client.DoRequest(ctx, "PATCH", fmt.Sprintf("/ddos/%v/settings", plan.Domain.ValueString()), reqBody)
	if err != nil {
		resp.Diagnostics.AddError("Error updating ddos_settings", err.Error())
		return
	}

	// Write responses may be empty or message-only: tolerate that, then refresh via GET.
	result, decErr := client.DecodeObject(respBody)
	if decErr != nil {
		resp.Diagnostics.AddWarning("Unexpected update response", fmt.Sprintf("Could not parse the ddos_settings update response: %s", decErr))
	}
	plan.FromMap(result)
	if rb, rerr := r.client.DoRequest(ctx, "GET", fmt.Sprintf("/ddos/%v/settings", plan.Domain.ValueString()), nil); rerr != nil {
		resp.Diagnostics.AddWarning("Could not refresh ddos_settings", rerr.Error())
	} else if fresh, ferr := client.DecodeObject(rb); ferr != nil {
		resp.Diagnostics.AddWarning("Could not refresh ddos_settings", ferr.Error())
	} else if fresh != nil {
		plan.FromReadMap(fresh, true)
	}

	tflog.Trace(ctx, "updated ddos_settings resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *DdosSettingsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// No delete endpoint available; remove the resource from state.
}

func (r *DdosSettingsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("domain"), req, resp)
}
