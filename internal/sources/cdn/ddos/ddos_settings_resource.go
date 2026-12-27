package ddos

import (
	"context"
	"fmt"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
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
			"preflight": schema.SingleNestedAttribute{
				Computed: true,
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"access_origin":         schema.StringAttribute{Optional: true, Computed: true},
					"access_credentials":    schema.StringAttribute{Optional: true, Computed: true},
					"access_methods":        schema.ListAttribute{Optional: true, Computed: true, ElementType: types.StringType},
					"access_headers":        schema.StringAttribute{Optional: true, Computed: true},
					"access_expose_headers": schema.StringAttribute{Optional: true, Computed: true},
				},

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

	respBody, err := r.client.DoRequest(ctx, "PATCH", fmt.Sprintf("/ddos/%v/settings", url.PathEscape(plan.Domain.ValueString())), reqBody)
	if err != nil {
		resp.Diagnostics.AddError("Error creating ddos_settings", err.Error())
		return
	}

	// Write responses may be empty or message-only: tolerate that, then refresh via GET.
	result, decErr := client.DecodeObject(respBody, true)
	if decErr != nil {
		resp.Diagnostics.AddWarning("Unexpected create response", fmt.Sprintf("Could not parse the ddos_settings create response: %s", decErr))
	}
	planned := plan
	plan.FromMap(result)
	if err := r.refresh(ctx, &plan); err != nil {
		resp.Diagnostics.AddWarning("Could not refresh ddos_settings", err.Error())
	}
	plan.keepPlanned(&planned)

	tflog.Trace(ctx, "created ddos_settings resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *DdosSettingsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state DdosSettingsModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respBody, err := r.client.DoRequest(ctx, "GET", fmt.Sprintf("/ddos/%v/settings", url.PathEscape(state.Domain.ValueString())), nil)
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error reading ddos_settings", err.Error())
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

// refresh reads the ddos_settings back after a write, so state holds what the API
// stored; m keeps its values when the API returns nothing.
func (r *DdosSettingsResource) refresh(ctx context.Context, m *DdosSettingsModel) error {
	respBody, err := r.client.DoRequest(ctx, "GET", fmt.Sprintf("/ddos/%v/settings", url.PathEscape(m.Domain.ValueString())), nil)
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

	respBody, err := r.client.DoRequest(ctx, "PATCH", fmt.Sprintf("/ddos/%v/settings", url.PathEscape(plan.Domain.ValueString())), reqBody)
	if err != nil {
		resp.Diagnostics.AddError("Error updating ddos_settings", err.Error())
		return
	}

	// Write responses may be empty or message-only: tolerate that, then refresh via GET.
	result, decErr := client.DecodeObject(respBody, true)
	if decErr != nil {
		resp.Diagnostics.AddWarning("Unexpected update response", fmt.Sprintf("Could not parse the ddos_settings update response: %s", decErr))
	}
	planned := plan
	plan.FromMap(result)
	if err := r.refresh(ctx, &plan); err != nil {
		resp.Diagnostics.AddWarning("Could not refresh ddos_settings", err.Error())
	}
	plan.keepPlanned(&planned)

	tflog.Trace(ctx, "updated ddos_settings resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *DdosSettingsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// No delete endpoint available; remove the resource from state.
}

func (r *DdosSettingsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("domain"), req, resp)
}
