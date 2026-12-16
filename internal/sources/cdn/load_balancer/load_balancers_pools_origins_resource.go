package load_balancer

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

var _ resource.Resource = &LoadBalancersPoolsOriginsResource{}
var _ resource.ResourceWithImportState = &LoadBalancersPoolsOriginsResource{}

func NewLoadBalancersPoolsOriginsResource() resource.Resource {
	return &LoadBalancersPoolsOriginsResource{}
}

type LoadBalancersPoolsOriginsResource struct {
	client *client.Client
}

func (r *LoadBalancersPoolsOriginsResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_load_balancers_pools_origins"
}

func (r *LoadBalancersPoolsOriginsResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a load_balancers_pools_origins resource.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
				Description:   "",
			},
			"name": schema.StringAttribute{
				Computed:    true,
				Optional:    true,
				Description: "",
			},
			"status": schema.BoolAttribute{
				Required:    true,
				Description: "",
			},
			"address": schema.StringAttribute{
				Required:    true,
				Description: "",
			},
			"port": schema.Int64Attribute{
				Required:    true,
				Description: "",
			},
			"weight": schema.Int64Attribute{
				Required:    true,
				Description: "",
			},
			"protocol": schema.StringAttribute{
				Required:    true,
				Description: "",
			},
			"host_header": schema.StringAttribute{
				Computed:    true,
				Optional:    true,
				Description: "",
			},
			"health_check_status": schema.StringAttribute{
				Computed:    true,
				Description: "",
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
			"load_balancer_id": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Description:   "ID of the load balancer",
			},
			"load_balancer_pool_id": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Description:   "ID of a pool of the load balancer",
			},
		},
	}
}

func (r *LoadBalancersPoolsOriginsResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Invalid provider data for load_balancers_pools_origins: %s", err),
		)
		return
	}

	r.client = c
}

func (r *LoadBalancersPoolsOriginsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan LoadBalancersPoolsOriginsModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	reqBody, bodyErr := plan.ToBody()
	if bodyErr != nil {
		resp.Diagnostics.AddError("Invalid configuration", bodyErr.Error())
		return
	}

	respBody, err := r.client.DoRequest(ctx, "POST", fmt.Sprintf("/load-balancers/%v/%v/pools/%v/origins", url.PathEscape(plan.Domain.ValueString()), url.PathEscape(plan.LoadBalancerId.ValueString()), url.PathEscape(plan.LoadBalancerPoolId.ValueString())), reqBody)
	if err != nil {
		resp.Diagnostics.AddError("Error creating load_balancers_pools_origins", err.Error())
		return
	}

	// Write responses may be empty or message-only: tolerate that, then refresh via GET.
	result, decErr := client.DecodeObject(respBody, true)
	if decErr != nil {
		resp.Diagnostics.AddWarning("Unexpected create response", fmt.Sprintf("Could not parse the load_balancers_pools_origins create response: %s", decErr))
	}
	planned := plan
	plan.FromMap(result)
	if err := r.refresh(ctx, &plan); err != nil {
		resp.Diagnostics.AddWarning("Could not refresh load_balancers_pools_origins", err.Error())
	}
	plan.keepPlanned(&planned)
	if plan.Id.IsNull() || plan.Id.IsUnknown() {
		resp.Diagnostics.AddError(
			"Missing load_balancers_pools_origins ID",
			"The API response did not contain id; the resource cannot be saved to state.",
		)
		return
	}

	tflog.Trace(ctx, "created load_balancers_pools_origins resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *LoadBalancersPoolsOriginsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state LoadBalancersPoolsOriginsModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respBody, err := r.client.DoRequest(ctx, "GET", fmt.Sprintf("/load-balancers/%v/%v/pools/%v/origins/%v", url.PathEscape(state.Domain.ValueString()), url.PathEscape(state.LoadBalancerId.ValueString()), url.PathEscape(state.LoadBalancerPoolId.ValueString()), url.PathEscape(state.Id.ValueString())), nil)
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error reading load_balancers_pools_origins", err.Error())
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

// refresh reads the load_balancers_pools_origins back after a write, so state holds what the API
// stored; m keeps its values when the API returns nothing.
func (r *LoadBalancersPoolsOriginsResource) refresh(ctx context.Context, m *LoadBalancersPoolsOriginsModel) error {
	respBody, err := r.client.DoRequest(ctx, "GET", fmt.Sprintf("/load-balancers/%v/%v/pools/%v/origins/%v", url.PathEscape(m.Domain.ValueString()), url.PathEscape(m.LoadBalancerId.ValueString()), url.PathEscape(m.LoadBalancerPoolId.ValueString()), url.PathEscape(m.Id.ValueString())), nil)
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

func (r *LoadBalancersPoolsOriginsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan LoadBalancersPoolsOriginsModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	reqBody, bodyErr := plan.ToBody()
	if bodyErr != nil {
		resp.Diagnostics.AddError("Invalid configuration", bodyErr.Error())
		return
	}

	respBody, err := r.client.DoRequest(ctx, "PATCH", fmt.Sprintf("/load-balancers/%v/%v/pools/%v/origins/%v", url.PathEscape(plan.Domain.ValueString()), url.PathEscape(plan.LoadBalancerId.ValueString()), url.PathEscape(plan.LoadBalancerPoolId.ValueString()), url.PathEscape(plan.Id.ValueString())), reqBody)
	if err != nil {
		resp.Diagnostics.AddError("Error updating load_balancers_pools_origins", err.Error())
		return
	}

	// Write responses may be empty or message-only: tolerate that, then refresh via GET.
	result, decErr := client.DecodeObject(respBody, true)
	if decErr != nil {
		resp.Diagnostics.AddWarning("Unexpected update response", fmt.Sprintf("Could not parse the load_balancers_pools_origins update response: %s", decErr))
	}
	planned := plan
	plan.FromMap(result)
	if err := r.refresh(ctx, &plan); err != nil {
		resp.Diagnostics.AddWarning("Could not refresh load_balancers_pools_origins", err.Error())
	}
	plan.keepPlanned(&planned)

	tflog.Trace(ctx, "updated load_balancers_pools_origins resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *LoadBalancersPoolsOriginsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state LoadBalancersPoolsOriginsModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.DoRequest(ctx, "DELETE", fmt.Sprintf("/load-balancers/%v/%v/pools/%v/origins/%v", url.PathEscape(state.Domain.ValueString()), url.PathEscape(state.LoadBalancerId.ValueString()), url.PathEscape(state.LoadBalancerPoolId.ValueString()), url.PathEscape(state.Id.ValueString())), nil)
	if err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Error deleting load_balancers_pools_origins", err.Error())
		return
	}

	tflog.Trace(ctx, "deleted load_balancers_pools_origins resource")
}

func (r *LoadBalancersPoolsOriginsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	if len(parts) != 4 {
		resp.Diagnostics.AddError("Invalid import ID", "expected format: <domain>/<load_balancer_id>/<load_balancer_pool_id>/<id>")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("load_balancer_id"), parts[1])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("load_balancer_pool_id"), parts[2])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[3])...)
}
