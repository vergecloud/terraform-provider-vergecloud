package domains

import (
	"context"
	"fmt"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

var _ resource.Resource = &DomainsHostHeaderWhitelistsResource{}
var _ resource.ResourceWithImportState = &DomainsHostHeaderWhitelistsResource{}

func NewDomainsHostHeaderWhitelistsResource() resource.Resource {
	return &DomainsHostHeaderWhitelistsResource{}
}

type DomainsHostHeaderWhitelistsResource struct {
	client *client.Client
}

func (r *DomainsHostHeaderWhitelistsResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_domains_host_header_whitelists"
}

func (r *DomainsHostHeaderWhitelistsResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a domains_host_header_whitelists resource.",
		Attributes: map[string]schema.Attribute{
			"target_account": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Description:   "Target CDN organization to allow using this domain as `Host`. Must differ from this domain's owner organization and must be a valid organization identifier. Ignored (with `422` on `domain`) if the domain is globally whitelisted.",
			},
			"globally_whitelisted": schema.BoolAttribute{
				Computed:    true,
				Description: "If true, the domain is on the global allowlist; any organization may use it as HTTP `Host`, and per-organization whitelists are not applied for access checks.",
			},
			"domain": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Description:   "Domain name",
			},
		},
	}
}

func (r *DomainsHostHeaderWhitelistsResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Invalid provider data for domains_host_header_whitelists: %s", err),
		)
		return
	}

	r.client = c
}

func (r *DomainsHostHeaderWhitelistsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan DomainsHostHeaderWhitelistsModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	reqBody, bodyErr := plan.ToBody()
	if bodyErr != nil {
		resp.Diagnostics.AddError("Invalid configuration", bodyErr.Error())
		return
	}

	respBody, err := r.client.DoRequest(ctx, "POST", fmt.Sprintf("/host-header-whitelists/%v", url.PathEscape(plan.Domain.ValueString())), reqBody)
	if err != nil {
		resp.Diagnostics.AddError("Error creating domains_host_header_whitelists", err.Error())
		return
	}

	// Write responses may be empty or message-only: tolerate that, then refresh via GET.
	result, decErr := client.DecodeObject(respBody, true)
	if decErr != nil {
		resp.Diagnostics.AddWarning("Unexpected create response", fmt.Sprintf("Could not parse the domains_host_header_whitelists create response: %s", decErr))
	}
	planned := plan
	plan.FromMap(result)
	plan.keepPlanned(&planned)

	tflog.Trace(ctx, "created domains_host_header_whitelists resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *DomainsHostHeaderWhitelistsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	// No read endpoint available; keep existing state as-is.
}

func (r *DomainsHostHeaderWhitelistsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	// Every configurable attribute requires replacement, so this is never planned;
	// saving the plan would record changes the API never received.
	resp.Diagnostics.AddError("Not Supported", "domains_host_header_whitelists has no update endpoint; changes require replacement")
}

func (r *DomainsHostHeaderWhitelistsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state DomainsHostHeaderWhitelistsModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.DoRequest(ctx, "DELETE", fmt.Sprintf("/host-header-whitelists/%v/%v", url.PathEscape(state.Domain.ValueString()), url.PathEscape(state.TargetAccount.ValueString())), nil)
	if err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Error deleting domains_host_header_whitelists", err.Error())
		return
	}

	tflog.Trace(ctx, "deleted domains_host_header_whitelists resource")
}

func (r *DomainsHostHeaderWhitelistsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Without a read endpoint the imported ID cannot be turned into state.
	resp.Diagnostics.AddError("Not Supported", "Import is not supported for domains_host_header_whitelists")
}
