package custom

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

var _ resource.Resource = &CustomPagesResource{}
var _ resource.ResourceWithImportState = &CustomPagesResource{}

func NewCustomPagesResource() resource.Resource {
	return &CustomPagesResource{}
}

type CustomPagesResource struct {
	client *client.Client
}

func (r *CustomPagesResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_custom_pages"
}

func (r *CustomPagesResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a custom_pages resource.",
		Attributes: map[string]schema.Attribute{
			"under_construction": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"status_code": schema.Int64Attribute{
						Computed: true,
					},
					"type": schema.StringAttribute{
						Computed: true,
					},
					"url": schema.StringAttribute{
						Computed: true,
					},
					"file": schema.StringAttribute{
						Computed: true,
					},
				},
				Description: "",
			},
			"firewall_error": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"status_code": schema.Int64Attribute{
						Computed: true,
					},
					"type": schema.StringAttribute{
						Computed: true,
					},
					"url": schema.StringAttribute{
						Computed: true,
					},
					"file": schema.StringAttribute{
						Computed: true,
					},
				},
				Description: "",
			},
			"waf_protection": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"status_code": schema.Int64Attribute{
						Computed: true,
					},
					"type": schema.StringAttribute{
						Computed: true,
					},
					"url": schema.StringAttribute{
						Computed: true,
					},
					"file": schema.StringAttribute{
						Computed: true,
					},
				},
				Description: "",
			},
			"rate_limit_exceeded": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"status_code": schema.Int64Attribute{
						Computed: true,
					},
					"type": schema.StringAttribute{
						Computed: true,
					},
					"url": schema.StringAttribute{
						Computed: true,
					},
					"file": schema.StringAttribute{
						Computed: true,
					},
				},
				Description: "",
			},
			"secure_link_expired": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"status_code": schema.Int64Attribute{
						Computed: true,
					},
					"type": schema.StringAttribute{
						Computed: true,
					},
					"url": schema.StringAttribute{
						Computed: true,
					},
					"file": schema.StringAttribute{
						Computed: true,
					},
				},
				Description: "",
			},
			"secure_link_invalid": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"status_code": schema.Int64Attribute{
						Computed: true,
					},
					"type": schema.StringAttribute{
						Computed: true,
					},
					"url": schema.StringAttribute{
						Computed: true,
					},
					"file": schema.StringAttribute{
						Computed: true,
					},
				},
				Description: "",
			},
			"error_500": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"status_code": schema.Int64Attribute{
						Computed: true,
					},
					"type": schema.StringAttribute{
						Computed: true,
					},
					"url": schema.StringAttribute{
						Computed: true,
					},
					"file": schema.StringAttribute{
						Computed: true,
					},
				},
				Description: "",
			},
			"ddos_js": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"status_code": schema.Int64Attribute{
						Computed: true,
					},
					"type": schema.StringAttribute{
						Computed: true,
					},
					"url": schema.StringAttribute{
						Computed: true,
					},
					"file": schema.StringAttribute{
						Computed: true,
					},
				},
				Description: "",
			},
			"ddos_captcha": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"status_code": schema.Int64Attribute{
						Computed: true,
					},
					"type": schema.StringAttribute{
						Computed: true,
					},
					"url": schema.StringAttribute{
						Computed: true,
					},
					"file": schema.StringAttribute{
						Computed: true,
					},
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

func (r *CustomPagesResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Invalid provider data for custom_pages: %s", err),
		)
		return
	}

	r.client = c
}

func (r *CustomPagesResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan CustomPagesModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The endpoint declares no request body.
	var reqBody interface{}

	respBody, err := r.client.DoRequest(ctx, "POST", fmt.Sprintf("/custom-pages/%v", url.PathEscape(plan.Domain.ValueString())), reqBody)
	if err != nil {
		resp.Diagnostics.AddError("Error creating custom_pages", err.Error())
		return
	}

	// The create response does not describe the custom_pages; it is read back below.
	_ = respBody
	found := false
	if !found {
		if err := r.refresh(ctx, &plan); err != nil {
			resp.Diagnostics.AddWarning("Could not refresh custom_pages", err.Error())
		}
	}
	plan.fillUnknowns()

	tflog.Trace(ctx, "created custom_pages resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *CustomPagesResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state CustomPagesModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respBody, err := r.client.DoRequest(ctx, "GET", fmt.Sprintf("/custom-pages/%v", url.PathEscape(state.Domain.ValueString())), nil)
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error reading custom_pages", err.Error())
		return
	}

	var result client.CustomPages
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

	state.FromClientModel(&result)

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// refresh reads the custom_pages back after a write, so state holds what the API
// stored; m keeps its values when the API returns nothing.
func (r *CustomPagesResource) refresh(ctx context.Context, m *CustomPagesModel) error {
	respBody, err := r.client.DoRequest(ctx, "GET", fmt.Sprintf("/custom-pages/%v", url.PathEscape(m.Domain.ValueString())), nil)
	if err != nil {
		return err
	}
	var result client.CustomPages
	found, err := client.DecodeOne(respBody, true, &result)
	if found && err == nil {
		m.FromClientModel(&result)
	}
	return err
}

func (r *CustomPagesResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan CustomPagesModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The endpoint declares no request body.
	var reqBody interface{}

	respBody, err := r.client.DoRequest(ctx, "POST", fmt.Sprintf("/custom-pages/%v", url.PathEscape(plan.Domain.ValueString())), reqBody)
	if err != nil {
		resp.Diagnostics.AddError("Error updating custom_pages", err.Error())
		return
	}

	// The update response does not describe the custom_pages; it is read back below.
	_ = respBody
	found := false
	if !found {
		if err := r.refresh(ctx, &plan); err != nil {
			resp.Diagnostics.AddWarning("Could not refresh custom_pages", err.Error())
		}
	}
	plan.fillUnknowns()

	tflog.Trace(ctx, "updated custom_pages resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *CustomPagesResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// No delete endpoint available; remove the resource from state.
}

func (r *CustomPagesResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("domain"), req, resp)
}
