package ssl

import (
	"context"
	"fmt"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

var _ resource.Resource = &SslResource{}
var _ resource.ResourceWithImportState = &SslResource{}

func NewSslResource() resource.Resource {
	return &SslResource{}
}

type SslResource struct {
	client *client.Client
}

func (r *SslResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ssl"
}

func (r *SslResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a ssl resource.",
		Attributes: map[string]schema.Attribute{
			"fingerprint_status": schema.BoolAttribute{
				Computed:    true,
				Optional:    true,
				Description: "Whether Domain is using fingerprint or not",
			},
			"ssl_status": schema.BoolAttribute{
				Computed:    true,
				Optional:    true,
				Description: "Whether Domain is using ssl module or not",
			},
			"certificate_mode": schema.StringAttribute{
				Computed:    true,
				Description: "Indicates certificate is managed by verge, or its up to the user",
			},
			"tls_version": schema.StringAttribute{
				Computed:    true,
				Optional:    true,
				Description: "Minimum version of TLS. Empty ('') means default.",
			},
			"hsts_status": schema.BoolAttribute{
				Computed:    true,
				Optional:    true,
				Description: "Whether HSTS is enabled",
			},
			"quic_status": schema.BoolAttribute{
				Computed:    true,
				Optional:    true,
				Description: "Whether QUIC is enabled",
			},
			"verify_sni": schema.BoolAttribute{
				Computed:    true,
				Optional:    true,
				Description: "When true, verify that the TLS SNI matches the requested hostname",
			},
			"hsts_max_age": schema.StringAttribute{
				Computed:    true,
				Optional:    true,
				Description: "HSTS max age directive",
			},
			"hsts_subdomain": schema.BoolAttribute{
				Computed:    true,
				Optional:    true,
				Description: "",
			},
			"hsts_preload": schema.BoolAttribute{
				Computed:    true,
				Optional:    true,
				Description: "",
			},
			"https_redirect": schema.BoolAttribute{
				Computed:    true,
				Optional:    true,
				Description: "",
			},
			"replace_http": schema.BoolAttribute{
				Computed:    true,
				Optional:    true,
				Description: "Replace HTTP with HTTPs in HTML and JS sources",
			},
			"certificate_key_type": schema.StringAttribute{
				Computed:    true,
				Optional:    true,
				Description: "",
			},
			"certificates": schema.StringAttribute{
				Computed:    true,
				Description: "JSON-encoded value (use jsonencode).",
			},
			"orders": schema.StringAttribute{
				Computed:    true,
				Description: "JSON-encoded value (use jsonencode).",
			},
			"certificate": schema.StringAttribute{
				Computed:    true,
				Optional:    true,
				Description: "a user uploaded certificate's uuid or `managed`",
			},
			"domain": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Description:   "Domain name",
			},
		},
	}
}

func (r *SslResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Invalid provider data for ssl: %s", err),
		)
		return
	}

	r.client = c
}

func (r *SslResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan SslModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	reqBody, bodyErr := plan.ToBody()
	if bodyErr != nil {
		resp.Diagnostics.AddError("Invalid configuration", bodyErr.Error())
		return
	}

	respBody, err := r.client.DoRequest(ctx, "PATCH", fmt.Sprintf("/ssl/%v", url.PathEscape(plan.Domain.ValueString())), reqBody)
	if err != nil {
		resp.Diagnostics.AddError("Error creating ssl", err.Error())
		return
	}

	// Write responses may be empty or message-only: tolerate that, then refresh via GET.
	result, decErr := client.DecodeObject(respBody, true)
	if decErr != nil {
		resp.Diagnostics.AddWarning("Unexpected create response", fmt.Sprintf("Could not parse the ssl create response: %s", decErr))
	}
	planned := plan
	plan.FromMap(result)
	if err := r.refresh(ctx, &plan); err != nil {
		resp.Diagnostics.AddWarning("Could not refresh ssl", err.Error())
	}
	plan.keepPlanned(&planned)

	tflog.Trace(ctx, "created ssl resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *SslResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state SslModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respBody, err := r.client.DoRequest(ctx, "GET", fmt.Sprintf("/ssl/%v", url.PathEscape(state.Domain.ValueString())), nil)
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error reading ssl", err.Error())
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

// refresh reads the ssl back after a write, so state holds what the API
// stored; m keeps its values when the API returns nothing.
func (r *SslResource) refresh(ctx context.Context, m *SslModel) error {
	respBody, err := r.client.DoRequest(ctx, "GET", fmt.Sprintf("/ssl/%v", url.PathEscape(m.Domain.ValueString())), nil)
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

func (r *SslResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan SslModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	reqBody, bodyErr := plan.ToBody()
	if bodyErr != nil {
		resp.Diagnostics.AddError("Invalid configuration", bodyErr.Error())
		return
	}

	respBody, err := r.client.DoRequest(ctx, "PATCH", fmt.Sprintf("/ssl/%v", url.PathEscape(plan.Domain.ValueString())), reqBody)
	if err != nil {
		resp.Diagnostics.AddError("Error updating ssl", err.Error())
		return
	}

	// Write responses may be empty or message-only: tolerate that, then refresh via GET.
	result, decErr := client.DecodeObject(respBody, true)
	if decErr != nil {
		resp.Diagnostics.AddWarning("Unexpected update response", fmt.Sprintf("Could not parse the ssl update response: %s", decErr))
	}
	planned := plan
	plan.FromMap(result)
	if err := r.refresh(ctx, &plan); err != nil {
		resp.Diagnostics.AddWarning("Could not refresh ssl", err.Error())
	}
	plan.keepPlanned(&planned)

	tflog.Trace(ctx, "updated ssl resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *SslResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// No delete endpoint available; remove the resource from state.
}

func (r *SslResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("domain"), req, resp)
}
