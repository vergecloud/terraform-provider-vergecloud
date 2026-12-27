package log_forwarders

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

var _ resource.Resource = &LogForwardersResource{}
var _ resource.ResourceWithImportState = &LogForwardersResource{}

func NewLogForwardersResource() resource.Resource {
	return &LogForwardersResource{}
}

type LogForwardersResource struct {
	client *client.Client
}

func (r *LogForwardersResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_log_forwarders"
}

func (r *LogForwardersResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a log_forwarders resource.",
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				Required:    true,
				Description: "",
			},
			"description": schema.StringAttribute{
				Computed:    true,
				Optional:    true,
				Description: "",
			},
			"type": schema.StringAttribute{
				Required:    true,
				Description: "",
			},
			"connection_type": schema.StringAttribute{
				Required:    true,
				Description: "",
			},
			"data_format_expr": schema.StringAttribute{
				Computed:    true,
				Optional:    true,
				Description: "Expression that filters which log events are forwarded",
			},
			"data_fields": schema.StringAttribute{
				Computed:    true,
				Optional:    true,
				Description: "JSON-encoded value (use jsonencode).",
			},
			"mask_rules": schema.ListNestedAttribute{
				Computed: true,
				Optional: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"pattern": schema.StringAttribute{Optional: true, Computed: true},
						"replace": schema.StringAttribute{Optional: true, Computed: true},
					},
				},

				Description: "Rules for masking sensitive data in forwarded logs",
			},
			"settings": schema.StringAttribute{
				Required:    true,
				Description: "JSON-encoded value (use jsonencode).",
			},
			"status": schema.BoolAttribute{
				Required:    true,
				Description: "",
			},
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
				Description:   "",
			},
			"domain": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Description:   "Domain name",
			},
		},
	}
}

func (r *LogForwardersResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Invalid provider data for log_forwarders: %s", err),
		)
		return
	}

	r.client = c
}

func (r *LogForwardersResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan LogForwardersModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	reqBody, bodyErr := plan.ToBody()
	if bodyErr != nil {
		resp.Diagnostics.AddError("Invalid configuration", bodyErr.Error())
		return
	}

	respBody, err := r.client.DoRequest(ctx, "POST", fmt.Sprintf("/log-forwarders/%v", url.PathEscape(plan.Domain.ValueString())), reqBody)
	if err != nil {
		resp.Diagnostics.AddError("Error creating log_forwarders", err.Error())
		return
	}

	// Write responses may be empty or message-only: tolerate that, then refresh via GET.
	result, decErr := client.DecodeObject(respBody, true)
	if decErr != nil {
		resp.Diagnostics.AddWarning("Unexpected create response", fmt.Sprintf("Could not parse the log_forwarders create response: %s", decErr))
	}
	planned := plan
	plan.FromMap(result)
	if err := r.refresh(ctx, &plan); err != nil {
		resp.Diagnostics.AddWarning("Could not refresh log_forwarders", err.Error())
	}
	plan.keepPlanned(&planned)
	if plan.Id.IsNull() || plan.Id.IsUnknown() {
		resp.Diagnostics.AddError(
			"Missing log_forwarders ID",
			"The API response did not contain id; the resource cannot be saved to state.",
		)
		return
	}

	tflog.Trace(ctx, "created log_forwarders resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *LogForwardersResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state LogForwardersModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respBody, err := r.client.DoRequest(ctx, "GET", fmt.Sprintf("/log-forwarders/%v/%v", url.PathEscape(state.Domain.ValueString()), url.PathEscape(state.Id.ValueString())), nil)
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error reading log_forwarders", err.Error())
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

// refresh reads the log_forwarders back after a write, so state holds what the API
// stored; m keeps its values when the API returns nothing.
func (r *LogForwardersResource) refresh(ctx context.Context, m *LogForwardersModel) error {
	respBody, err := r.client.DoRequest(ctx, "GET", fmt.Sprintf("/log-forwarders/%v/%v", url.PathEscape(m.Domain.ValueString()), url.PathEscape(m.Id.ValueString())), nil)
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

func (r *LogForwardersResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan LogForwardersModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	reqBody, bodyErr := plan.ToBody()
	if bodyErr != nil {
		resp.Diagnostics.AddError("Invalid configuration", bodyErr.Error())
		return
	}

	respBody, err := r.client.DoRequest(ctx, "PUT", fmt.Sprintf("/log-forwarders/%v/%v", url.PathEscape(plan.Domain.ValueString()), url.PathEscape(plan.Id.ValueString())), reqBody)
	if err != nil {
		resp.Diagnostics.AddError("Error updating log_forwarders", err.Error())
		return
	}

	// Write responses may be empty or message-only: tolerate that, then refresh via GET.
	result, decErr := client.DecodeObject(respBody, true)
	if decErr != nil {
		resp.Diagnostics.AddWarning("Unexpected update response", fmt.Sprintf("Could not parse the log_forwarders update response: %s", decErr))
	}
	planned := plan
	plan.FromMap(result)
	if err := r.refresh(ctx, &plan); err != nil {
		resp.Diagnostics.AddWarning("Could not refresh log_forwarders", err.Error())
	}
	plan.keepPlanned(&planned)

	tflog.Trace(ctx, "updated log_forwarders resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *LogForwardersResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state LogForwardersModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.DoRequest(ctx, "DELETE", fmt.Sprintf("/log-forwarders/%v/%v", url.PathEscape(state.Domain.ValueString()), url.PathEscape(state.Id.ValueString())), nil)
	if err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Error deleting log_forwarders", err.Error())
		return
	}

	tflog.Trace(ctx, "deleted log_forwarders resource")
}

func (r *LogForwardersResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	if len(parts) != 2 {
		resp.Diagnostics.AddError("Invalid import ID", "expected format: <domain>/<id>")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}
