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
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

var _ resource.Resource = &LoadBalancersPoolsResource{}
var _ resource.ResourceWithImportState = &LoadBalancersPoolsResource{}

func NewLoadBalancersPoolsResource() resource.Resource {
	return &LoadBalancersPoolsResource{}
}

type LoadBalancersPoolsResource struct {
	client *client.Client
}

func (r *LoadBalancersPoolsResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_load_balancers_pools"
}

func (r *LoadBalancersPoolsResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a load_balancers_pools resource.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
				Description:   "",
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
			"status": schema.BoolAttribute{
				Required:    true,
				Description: "",
			},
			"priority": schema.Int64Attribute{
				Computed:    true,
				Optional:    true,
				Description: "Zero means the default pool",
			},
			"method": schema.StringAttribute{
				Required:    true,
				Description: "",
			},
			"grpc_status": schema.BoolAttribute{
				Computed:    true,
				Optional:    true,
				Description: "When set to true, incoming gRPC requests are forwarded using the gRPC protocol.",
			},
			"keepalive": schema.StringAttribute{
				Required:    true,
				Description: "",
			},
			"next_upstream_tcp": schema.StringAttribute{
				Required:    true,
				Description: "Try another server when the first one failed if on",
			},
			"next_upstream_tcp_codes": schema.SingleNestedAttribute{
				Computed: true,
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"head":    schema.ListAttribute{Optional: true, Computed: true, ElementType: types.Int64Type},
					"get":     schema.ListAttribute{Optional: true, Computed: true, ElementType: types.Int64Type},
					"post":    schema.ListAttribute{Optional: true, Computed: true, ElementType: types.Int64Type},
					"put":     schema.ListAttribute{Optional: true, Computed: true, ElementType: types.Int64Type},
					"delete":  schema.ListAttribute{Optional: true, Computed: true, ElementType: types.Int64Type},
					"options": schema.ListAttribute{Optional: true, Computed: true, ElementType: types.Int64Type},
					"patch":   schema.ListAttribute{Optional: true, Computed: true, ElementType: types.Int64Type},
				},

				Description: "",
			},
			"regions": schema.ListAttribute{
				Computed:    true,
				Optional:    true,
				ElementType: types.StringType,

				Description: "",
			},
			"origins": schema.ListNestedAttribute{
				Computed: true,
				Optional: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id":          schema.StringAttribute{Optional: true, Computed: true},
						"name":        schema.StringAttribute{Optional: true, Computed: true},
						"status":      schema.BoolAttribute{Optional: true, Computed: true},
						"address":     schema.StringAttribute{Optional: true, Computed: true},
						"port":        schema.Int64Attribute{Optional: true, Computed: true},
						"weight":      schema.Int64Attribute{Optional: true, Computed: true},
						"protocol":    schema.StringAttribute{Optional: true, Computed: true},
						"host_header": schema.StringAttribute{Optional: true, Computed: true},
					},
				},

				Description: "",
			},
			"monitoring_status": schema.StringAttribute{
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
		},
	}
}

func (r *LoadBalancersPoolsResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Invalid provider data for load_balancers_pools: %s", err),
		)
		return
	}

	r.client = c
}

func (r *LoadBalancersPoolsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan LoadBalancersPoolsModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	reqBody, bodyErr := plan.ToBody()
	if bodyErr != nil {
		resp.Diagnostics.AddError("Invalid configuration", bodyErr.Error())
		return
	}

	respBody, err := r.client.DoRequest(ctx, "POST", fmt.Sprintf("/load-balancers/%v/%v/pools", url.PathEscape(plan.Domain.ValueString()), url.PathEscape(plan.LoadBalancerId.ValueString())), reqBody)
	if err != nil {
		resp.Diagnostics.AddError("Error creating load_balancers_pools", err.Error())
		return
	}

	// Write responses may be empty or message-only: tolerate that, then refresh via GET.
	result, decErr := client.DecodeObject(respBody, true)
	if decErr != nil {
		resp.Diagnostics.AddWarning("Unexpected create response", fmt.Sprintf("Could not parse the load_balancers_pools create response: %s", decErr))
	}
	planned := plan
	plan.FromMap(result)
	if err := r.refresh(ctx, &plan); err != nil {
		resp.Diagnostics.AddWarning("Could not refresh load_balancers_pools", err.Error())
	}
	plan.keepPlanned(&planned)
	if plan.Id.IsNull() || plan.Id.IsUnknown() {
		resp.Diagnostics.AddError(
			"Missing load_balancers_pools ID",
			"The API response did not contain id; the resource cannot be saved to state.",
		)
		return
	}

	tflog.Trace(ctx, "created load_balancers_pools resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *LoadBalancersPoolsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state LoadBalancersPoolsModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respBody, err := r.client.DoRequest(ctx, "GET", fmt.Sprintf("/load-balancers/%v/%v/pools/%v", url.PathEscape(state.Domain.ValueString()), url.PathEscape(state.LoadBalancerId.ValueString()), url.PathEscape(state.Id.ValueString())), nil)
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error reading load_balancers_pools", err.Error())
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

// refresh reads the load_balancers_pools back after a write, so state holds what the API
// stored; m keeps its values when the API returns nothing.
func (r *LoadBalancersPoolsResource) refresh(ctx context.Context, m *LoadBalancersPoolsModel) error {
	respBody, err := r.client.DoRequest(ctx, "GET", fmt.Sprintf("/load-balancers/%v/%v/pools/%v", url.PathEscape(m.Domain.ValueString()), url.PathEscape(m.LoadBalancerId.ValueString()), url.PathEscape(m.Id.ValueString())), nil)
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

func (r *LoadBalancersPoolsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan LoadBalancersPoolsModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	reqBody, bodyErr := plan.ToBody()
	if bodyErr != nil {
		resp.Diagnostics.AddError("Invalid configuration", bodyErr.Error())
		return
	}

	respBody, err := r.client.DoRequest(ctx, "PUT", fmt.Sprintf("/load-balancers/%v/%v/pools/%v", url.PathEscape(plan.Domain.ValueString()), url.PathEscape(plan.LoadBalancerId.ValueString()), url.PathEscape(plan.Id.ValueString())), reqBody)
	if err != nil {
		resp.Diagnostics.AddError("Error updating load_balancers_pools", err.Error())
		return
	}

	// Write responses may be empty or message-only: tolerate that, then refresh via GET.
	result, decErr := client.DecodeObject(respBody, true)
	if decErr != nil {
		resp.Diagnostics.AddWarning("Unexpected update response", fmt.Sprintf("Could not parse the load_balancers_pools update response: %s", decErr))
	}
	planned := plan
	plan.FromMap(result)
	if err := r.refresh(ctx, &plan); err != nil {
		resp.Diagnostics.AddWarning("Could not refresh load_balancers_pools", err.Error())
	}
	plan.keepPlanned(&planned)

	tflog.Trace(ctx, "updated load_balancers_pools resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *LoadBalancersPoolsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state LoadBalancersPoolsModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.DoRequest(ctx, "DELETE", fmt.Sprintf("/load-balancers/%v/%v/pools/%v", url.PathEscape(state.Domain.ValueString()), url.PathEscape(state.LoadBalancerId.ValueString()), url.PathEscape(state.Id.ValueString())), nil)
	if err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Error deleting load_balancers_pools", err.Error())
		return
	}

	tflog.Trace(ctx, "deleted load_balancers_pools resource")
}

func (r *LoadBalancersPoolsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	if len(parts) != 3 {
		resp.Diagnostics.AddError("Invalid import ID", "expected format: <domain>/<load_balancer_id>/<id>")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("load_balancer_id"), parts[1])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[2])...)
}
