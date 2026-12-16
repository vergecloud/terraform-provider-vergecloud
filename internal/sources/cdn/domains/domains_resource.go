package domains

import (
	"context"
	"fmt"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

var _ resource.Resource = &DomainsResource{}
var _ resource.ResourceWithImportState = &DomainsResource{}

func NewDomainsResource() resource.Resource {
	return &DomainsResource{}
}

type DomainsResource struct {
	client *client.Client
}

func (r *DomainsResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_domains"
}

func (r *DomainsResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a domains resource.",
		Attributes: map[string]schema.Attribute{
			"domain": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Description:   "Name of the domain",
			},
			"domain_type": schema.StringAttribute{
				Computed:      true,
				Optional:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Description:   "If you want to register a subdomain, you can use cname setup by sending partial type",
			},
			"import_dns_records": schema.BoolAttribute{
				Computed:      true,
				Optional:      true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.RequiresReplace()},
				Description:   "If set to true, Automatically creates A records for the root (@) and www, and attempts to detect and add a wildcard (*) record based on DNS resolution.",
			},
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
				Description:   "",
			},
			"account_id": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"name": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"custom_ns_limit": schema.Int64Attribute{
				Computed:    true,
				Description: "Maximum number of custom nameservers this domain may store. Defaults to 2. An administrator can raise it; customers cannot change this value. The nameserver list must hold at least 2 entries and at most this limit. ",
			},
			"cname_target": schema.StringAttribute{
				Computed:    true,
				Description: "Current record for CNAME Setup of the domain",
			},
			"custom_cname": schema.StringAttribute{
				Computed:    true,
				Description: "Domain's custom record for CNAME Setup",
			},
			"type": schema.StringAttribute{
				Computed:    true,
				Description: "Partial domain is using CNAME Setup and full domain is using NS Setup",
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"dns_cloud": schema.BoolAttribute{
				Computed:    true,
				Description: "",
			},
			"fingerprint_status": schema.BoolAttribute{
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
		},
	}
}

func (r *DomainsResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Invalid provider data for domains: %s", err),
		)
		return
	}

	r.client = c
}

func (r *DomainsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan DomainsModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	reqBody, bodyErr := plan.ToBody()
	if bodyErr != nil {
		resp.Diagnostics.AddError("Invalid configuration", bodyErr.Error())
		return
	}

	respBody, err := r.client.DoRequest(ctx, "POST", "/domains", reqBody)
	if err != nil {
		resp.Diagnostics.AddError("Error creating domains", err.Error())
		return
	}

	// Write responses may be empty or message-only: tolerate that, then refresh via GET.
	result, decErr := client.DecodeObject(respBody, true)
	if decErr != nil {
		resp.Diagnostics.AddWarning("Unexpected create response", fmt.Sprintf("Could not parse the domains create response: %s", decErr))
	}
	planned := plan
	plan.FromMap(result)
	if err := r.refresh(ctx, &plan); err != nil {
		resp.Diagnostics.AddWarning("Could not refresh domains", err.Error())
	}
	plan.keepPlanned(&planned)

	tflog.Trace(ctx, "created domains resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *DomainsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state DomainsModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respBody, err := r.client.DoRequest(ctx, "GET", fmt.Sprintf("/domains/%v", url.PathEscape(state.Domain.ValueString())), nil)
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error reading domains", err.Error())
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

// refresh reads the domains back after a write, so state holds what the API
// stored; m keeps its values when the API returns nothing.
func (r *DomainsResource) refresh(ctx context.Context, m *DomainsModel) error {
	respBody, err := r.client.DoRequest(ctx, "GET", fmt.Sprintf("/domains/%v", url.PathEscape(m.Domain.ValueString())), nil)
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

func (r *DomainsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	// Every configurable attribute requires replacement, so this is never planned;
	// saving the plan would record changes the API never received.
	resp.Diagnostics.AddError("Not Supported", "domains has no update endpoint; changes require replacement")
}

func (r *DomainsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state DomainsModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.DoRequest(ctx, "DELETE", fmt.Sprintf("/domains/%v", url.PathEscape(state.Domain.ValueString())), nil)
	if err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Error deleting domains", err.Error())
		return
	}

	tflog.Trace(ctx, "deleted domains resource")
}

func (r *DomainsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("domain"), req, resp)
}
