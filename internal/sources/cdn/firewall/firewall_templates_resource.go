package firewall

import (
	"context"
	"fmt"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
)

var _ resource.Resource = &FirewallTemplatesResource{}
var _ resource.ResourceWithImportState = &FirewallTemplatesResource{}

func NewFirewallTemplatesResource() resource.Resource {
	return &FirewallTemplatesResource{}
}

type FirewallTemplatesResource struct {
	client *client.Client
}

func (r *FirewallTemplatesResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_firewall_templates"
}

func (r *FirewallTemplatesResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a firewall_templates resource.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
				Description:   "",
			},
			"name": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Description:   "",
			},
			"description": schema.StringAttribute{
				Computed:    true,
				Description: "",
			},
			"category": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Description:   "",
			},
			"regular_expression": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Description:   "Wireshark display filter / firewall filter expression",
			},
			"action": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Description:   "",
			},
			"action_details": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"mode": schema.Int64Attribute{
						Computed: true,
					},
					"ttl": schema.Int64Attribute{
						Computed: true,
					},
					"https_only": schema.BoolAttribute{
						Computed: true,
					},
					"rlimit": schema.BoolAttribute{
						Computed: true,
					},
					"challenge": schema.BoolAttribute{
						Computed: true,
					},
					"waf": schema.BoolAttribute{
						Computed: true,
					},
				},
				Description: "",
			},
			"meta": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"icon": schema.StringAttribute{
						Computed: true,
					},
					"color": schema.StringAttribute{
						Computed: true,
					},
				},
				Description: "",
			},
			"status": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Description:   "",
			},
		},
	}
}

func (r *FirewallTemplatesResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, err := client.FromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Invalid provider data for firewall_templates: %s", err),
		)
		return
	}

	r.client = c
}

func (r *FirewallTemplatesResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	resp.Diagnostics.AddError("Not Supported", "Create is not supported for firewall_templates")
}

func (r *FirewallTemplatesResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state FirewallTemplatesModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respBody, err := r.client.DoRequest(ctx, "GET", fmt.Sprintf("/firewall-templates/%v", url.PathEscape(state.Id.ValueString())), nil)
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error reading firewall_templates", err.Error())
		return
	}

	var result client.FirewallTemplate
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

// refresh reads the firewall_templates back after a write, so state holds what the API
// stored; m keeps its values when the API returns nothing.
func (r *FirewallTemplatesResource) refresh(ctx context.Context, m *FirewallTemplatesModel) error {
	respBody, err := r.client.DoRequest(ctx, "GET", fmt.Sprintf("/firewall-templates/%v", url.PathEscape(m.Id.ValueString())), nil)
	if err != nil {
		return err
	}
	var result client.FirewallTemplate
	found, err := client.DecodeOne(respBody, true, &result)
	if found && err == nil {
		m.FromClientModel(&result)
	}
	return err
}

func (r *FirewallTemplatesResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	// Every configurable attribute requires replacement, so this is never planned;
	// saving the plan would record changes the API never received.
	resp.Diagnostics.AddError("Not Supported", "firewall_templates has no update endpoint; changes require replacement")
}

func (r *FirewallTemplatesResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// No delete endpoint available; remove the resource from state.
}

func (r *FirewallTemplatesResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
