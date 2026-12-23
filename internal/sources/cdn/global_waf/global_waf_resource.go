package global_waf

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

var _ resource.Resource = &GlobalWafResource{}
var _ resource.ResourceWithImportState = &GlobalWafResource{}

func NewGlobalWafResource() resource.Resource {
	return &GlobalWafResource{}
}

type GlobalWafResource struct {
	client *client.Client
}

func (r *GlobalWafResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_global_waf"
}

func (r *GlobalWafResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a global_waf resource.",
		Attributes: map[string]schema.Attribute{
			"presets": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Computed: true,
						},
						"name": schema.StringAttribute{
							Computed: true,
						},
						"description": schema.StringAttribute{
							Computed: true,
						},
						"packages": schema.StringAttribute{
							Computed: true,
						},
					},
				},
				Description: "",
			},
			"packages": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Computed: true,
						},
						"name": schema.StringAttribute{
							Computed: true,
						},
						"provider": schema.StringAttribute{
							Computed: true,
						},
						"params_schema": schema.StringAttribute{
							Computed: true,
						},
						"disabled_rules": schema.ListAttribute{
							Computed:    true,
							ElementType: types.StringType,
						},
						"disabled_rulesets": schema.ListAttribute{
							Computed:    true,
							ElementType: types.StringType,
						},
					},
				},
				Description: "",
			},
		},
	}
}

func (r *GlobalWafResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Invalid provider data for global_waf: %s", err),
		)
		return
	}

	r.client = c
}

func (r *GlobalWafResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	resp.Diagnostics.AddError("Not Supported", "Create is not supported for global_waf")
}

func (r *GlobalWafResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state GlobalWafModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respBody, err := r.client.DoRequest(ctx, "GET", "/waf", nil)
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error reading global_waf", err.Error())
		return
	}

	var result client.WafPresets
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

// refresh reads the global_waf back after a write, so state holds what the API
// stored; m keeps its values when the API returns nothing.
func (r *GlobalWafResource) refresh(ctx context.Context, m *GlobalWafModel) error {
	respBody, err := r.client.DoRequest(ctx, "GET", "/waf", nil)
	if err != nil {
		return err
	}
	var result client.WafPresets
	found, err := client.DecodeOne(respBody, true, &result)
	if found && err == nil {
		m.FromClientModel(&result)
	}
	return err
}

func (r *GlobalWafResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	// Every configurable attribute requires replacement, so this is never planned;
	// saving the plan would record changes the API never received.
	resp.Diagnostics.AddError("Not Supported", "global_waf has no update endpoint; changes require replacement")
}

func (r *GlobalWafResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// No delete endpoint available; remove the resource from state.
}

func (r *GlobalWafResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
