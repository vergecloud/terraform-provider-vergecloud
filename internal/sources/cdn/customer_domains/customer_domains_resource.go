package customer_domains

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

var _ resource.Resource = &CustomerDomainsResource{}
var _ resource.ResourceWithImportState = &CustomerDomainsResource{}

func NewCustomerDomainsResource() resource.Resource {
	return &CustomerDomainsResource{}
}

type CustomerDomainsResource struct {
	client *client.Client
}

func (r *CustomerDomainsResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_customer_domains"
}

func (r *CustomerDomainsResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a customer_domains resource.",
		Attributes: map[string]schema.Attribute{
			"domain": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Description:   "Customer-owned domain name to register it should be a partial domain(e.g. `app.tenant.example`).",
			},
			"upstream": schema.StringAttribute{
				Computed:    true,
				Optional:    true,
				Description: "Optional upstream host the customer's CNAME will target. When omitted, defaults to the provider apex. When supplied, must be either the provider apex or `<record>.<provider>` where `<record>` is a cloud-compatible DNS record (A / AAAA / CNAME / ANAME) that already exists in the provider zone. ",
			},
			"protocol": schema.StringAttribute{
				Computed:    true,
				Optional:    true,
				Description: "Optional edge-to-origin protocol. When omitted, inherits the provider domain's load balancing protocol. ",
			},
			"ssl": schema.SingleNestedAttribute{
				Computed: true,
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"ssl_status":           schema.BoolAttribute{Optional: true, Computed: true},
					"fingerprint_status":   schema.BoolAttribute{Optional: true, Computed: true},
					"hsts_status":          schema.BoolAttribute{Optional: true, Computed: true},
					"hsts_subdomain":       schema.BoolAttribute{Optional: true, Computed: true},
					"hsts_preload":         schema.BoolAttribute{Optional: true, Computed: true},
					"https_redirect":       schema.BoolAttribute{Optional: true, Computed: true},
					"replace_http":         schema.BoolAttribute{Optional: true, Computed: true},
					"quic_status":          schema.BoolAttribute{Optional: true, Computed: true},
					"tls_version":          schema.StringAttribute{Optional: true, Computed: true},
					"hsts_max_age":         schema.StringAttribute{Optional: true, Computed: true},
					"certificate_key_type": schema.StringAttribute{Optional: true, Computed: true},
				},

				Description: "",
			},
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
				Description:   "",
			},
			"name": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"certificate_status": schema.StringAttribute{
				Computed:    true,
				Description: "Derived SSL certificate lifecycle status for the customer domain. `valid` when an active edge certificate exists; `pending` when the domain is active and a managed edge order is in progress; `failed` when the domain is active with no active certificate and no in-progress edge order; `unprocessed` when the domain is not active and no active certificate exists. ",
			},
			"certificate_expiry_date": schema.StringAttribute{
				Computed:    true,
				Description: "Expiry date of the active edge certificate. Present only when `certificate_status` is `valid`; otherwise `null`. ",
			},
			"type": schema.StringAttribute{
				Computed:    true,
				Description: "Always `partial` for customer domains (they use CNAME setup).",
			},
			"cname_target": schema.StringAttribute{
				Computed:    true,
				Description: "The hostname customers must add as a CNAME record on `domain` for the domain to become active. Resolves to the configured upstream (provider apex or one of its records). ",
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

func (r *CustomerDomainsResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Invalid provider data for customer_domains: %s", err),
		)
		return
	}

	r.client = c
}

func (r *CustomerDomainsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan CustomerDomainsModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	reqBody, bodyErr := plan.ToBody()
	if bodyErr != nil {
		resp.Diagnostics.AddError("Invalid configuration", bodyErr.Error())
		return
	}

	respBody, err := r.client.DoRequest(ctx, "POST", fmt.Sprintf("/customer-domains/%v", url.PathEscape(plan.Domain.ValueString())), reqBody)
	if err != nil {
		resp.Diagnostics.AddError("Error creating customer_domains", err.Error())
		return
	}

	// Write responses may be empty or message-only: tolerate that, then refresh via GET.
	result, decErr := client.DecodeObject(respBody, true)
	if decErr != nil {
		resp.Diagnostics.AddWarning("Unexpected create response", fmt.Sprintf("Could not parse the customer_domains create response: %s", decErr))
	}
	planned := plan
	plan.FromMap(result)
	if err := r.refresh(ctx, &plan); err != nil {
		resp.Diagnostics.AddWarning("Could not refresh customer_domains", err.Error())
	}
	plan.keepPlanned(&planned)
	if plan.Id.IsNull() || plan.Id.IsUnknown() {
		resp.Diagnostics.AddError(
			"Missing customer_domains ID",
			"The API response did not contain id; the resource cannot be saved to state.",
		)
		return
	}

	tflog.Trace(ctx, "created customer_domains resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *CustomerDomainsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state CustomerDomainsModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respBody, err := r.client.DoRequest(ctx, "GET", fmt.Sprintf("/customer-domains/%v/%v", url.PathEscape(state.Domain.ValueString()), url.PathEscape(state.Id.ValueString())), nil)
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error reading customer_domains", err.Error())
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

// refresh reads the customer_domains back after a write, so state holds what the API
// stored; m keeps its values when the API returns nothing.
func (r *CustomerDomainsResource) refresh(ctx context.Context, m *CustomerDomainsModel) error {
	respBody, err := r.client.DoRequest(ctx, "GET", fmt.Sprintf("/customer-domains/%v/%v", url.PathEscape(m.Domain.ValueString()), url.PathEscape(m.Id.ValueString())), nil)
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

func (r *CustomerDomainsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan CustomerDomainsModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	reqBody, bodyErr := plan.ToBody()
	if bodyErr != nil {
		resp.Diagnostics.AddError("Invalid configuration", bodyErr.Error())
		return
	}

	respBody, err := r.client.DoRequest(ctx, "PATCH", fmt.Sprintf("/customer-domains/%v/%v", url.PathEscape(plan.Domain.ValueString()), url.PathEscape(plan.Id.ValueString())), reqBody)
	if err != nil {
		resp.Diagnostics.AddError("Error updating customer_domains", err.Error())
		return
	}

	// Write responses may be empty or message-only: tolerate that, then refresh via GET.
	result, decErr := client.DecodeObject(respBody, true)
	if decErr != nil {
		resp.Diagnostics.AddWarning("Unexpected update response", fmt.Sprintf("Could not parse the customer_domains update response: %s", decErr))
	}
	planned := plan
	plan.FromMap(result)
	if err := r.refresh(ctx, &plan); err != nil {
		resp.Diagnostics.AddWarning("Could not refresh customer_domains", err.Error())
	}
	plan.keepPlanned(&planned)

	tflog.Trace(ctx, "updated customer_domains resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *CustomerDomainsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state CustomerDomainsModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.DoRequest(ctx, "DELETE", fmt.Sprintf("/customer-domains/%v/%v", url.PathEscape(state.Domain.ValueString()), url.PathEscape(state.Id.ValueString())), nil)
	if err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Error deleting customer_domains", err.Error())
		return
	}

	tflog.Trace(ctx, "deleted customer_domains resource")
}

func (r *CustomerDomainsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	if len(parts) != 2 {
		resp.Diagnostics.AddError("Invalid import ID", "expected format: <domain>/<id>")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}
