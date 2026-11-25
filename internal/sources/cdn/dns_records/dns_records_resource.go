package dns_records

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

var _ resource.Resource = &DnsRecordsResource{}
var _ resource.ResourceWithImportState = &DnsRecordsResource{}

func NewDnsRecordsResource() resource.Resource {
	return &DnsRecordsResource{}
}

type DnsRecordsResource struct {
	client *client.Client
}

func (r *DnsRecordsResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_dns_records"
}

func (r *DnsRecordsResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a dns_records resource.",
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
			"ttl": schema.Int64Attribute{
				Computed:    true,
				Optional:    true,
				Description: "",
			},
			"cloud": schema.BoolAttribute{
				Computed:    true,
				Optional:    true,
				Description: "",
			},
			"upstream_https": schema.StringAttribute{
				Computed:    true,
				Optional:    true,
				Description: "",
			},
			"ip_filter_mode": schema.StringAttribute{
				Computed:    true,
				Optional:    true,
				Description: "JSON-encoded value (use jsonencode).",
			},
			"is_protected": schema.BoolAttribute{
				Computed:    true,
				Description: "Protected records cannot be modified or deleted by user.",
			},
			"usage": schema.StringAttribute{
				Computed:    true,
				Description: "JSON-encoded value (use jsonencode).",
			},
			"advanced_load_balancer_id": schema.StringAttribute{
				Computed:    true,
				Description: "Owner identifier of the Advanced Load Balancer that manages this record. Present when usage includes advanced-load-balancer.",
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"updated_at": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"value": schema.StringAttribute{
				Required:    true,
				Description: "JSON-encoded value (use jsonencode).",
			},
			"type": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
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

func (r *DnsRecordsResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Invalid provider data for dns_records: %s", err),
		)
		return
	}

	r.client = c
}

func (r *DnsRecordsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan DnsRecordsModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	reqBody, bodyErr := plan.ToBody()
	if bodyErr != nil {
		resp.Diagnostics.AddError("Invalid configuration", bodyErr.Error())
		return
	}

	respBody, err := r.client.DoRequest(ctx, "POST", fmt.Sprintf("/dns/%v/records", plan.Domain.ValueString()), reqBody)
	if err != nil {
		resp.Diagnostics.AddError("Error creating dns_records", err.Error())
		return
	}

	// Write responses may be empty or message-only: tolerate that, then refresh via GET.
	result, decErr := client.DecodeObject(respBody)
	if decErr != nil {
		resp.Diagnostics.AddWarning("Unexpected create response", fmt.Sprintf("Could not parse the dns_records create response: %s", decErr))
	}
	plan.FromMap(result)
	if rb, rerr := r.client.DoRequest(ctx, "GET", fmt.Sprintf("/dns/%v/records/%v", plan.Domain.ValueString(), plan.Id.ValueString()), nil); rerr != nil {
		resp.Diagnostics.AddWarning("Could not refresh dns_records", rerr.Error())
	} else if fresh, ferr := client.DecodeObject(rb); ferr != nil {
		resp.Diagnostics.AddWarning("Could not refresh dns_records", ferr.Error())
	} else if fresh != nil {
		plan.FromReadMap(fresh, true)
	}
	if plan.Id.IsNull() || plan.Id.IsUnknown() {
		resp.Diagnostics.AddError(
			"Missing dns_records ID",
			"The API response did not contain id; the resource cannot be saved to state.",
		)
		return
	}

	tflog.Trace(ctx, "created dns_records resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *DnsRecordsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state DnsRecordsModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respBody, err := r.client.DoRequest(ctx, "GET", fmt.Sprintf("/dns/%v/records/%v", state.Domain.ValueString(), state.Id.ValueString()), nil)
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error reading dns_records", err.Error())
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

func (r *DnsRecordsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan DnsRecordsModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	reqBody, bodyErr := plan.ToBody()
	if bodyErr != nil {
		resp.Diagnostics.AddError("Invalid configuration", bodyErr.Error())
		return
	}

	respBody, err := r.client.DoRequest(ctx, "PUT", fmt.Sprintf("/dns/%v/records/%v", plan.Domain.ValueString(), plan.Id.ValueString()), reqBody)
	if err != nil {
		resp.Diagnostics.AddError("Error updating dns_records", err.Error())
		return
	}

	// Write responses may be empty or message-only: tolerate that, then refresh via GET.
	result, decErr := client.DecodeObject(respBody)
	if decErr != nil {
		resp.Diagnostics.AddWarning("Unexpected update response", fmt.Sprintf("Could not parse the dns_records update response: %s", decErr))
	}
	plan.FromMap(result)
	if rb, rerr := r.client.DoRequest(ctx, "GET", fmt.Sprintf("/dns/%v/records/%v", plan.Domain.ValueString(), plan.Id.ValueString()), nil); rerr != nil {
		resp.Diagnostics.AddWarning("Could not refresh dns_records", rerr.Error())
	} else if fresh, ferr := client.DecodeObject(rb); ferr != nil {
		resp.Diagnostics.AddWarning("Could not refresh dns_records", ferr.Error())
	} else if fresh != nil {
		plan.FromReadMap(fresh, true)
	}

	tflog.Trace(ctx, "updated dns_records resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *DnsRecordsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state DnsRecordsModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.DoRequest(ctx, "DELETE", fmt.Sprintf("/dns/%v/records/%v", state.Domain.ValueString(), state.Id.ValueString()), nil)
	if err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Error deleting dns_records", err.Error())
		return
	}

	tflog.Trace(ctx, "deleted dns_records resource")
}

func (r *DnsRecordsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	if len(parts) != 2 {
		resp.Diagnostics.AddError("Invalid import ID", "expected format: <domain>/<id>")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}
