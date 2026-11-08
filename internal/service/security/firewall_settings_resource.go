package security

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	cdn "github.com/vergecloud/cdn-go-sdk"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/tfhelper"
)

var (
	_ resource.Resource                = &firewallSettingsResource{}
	_ resource.ResourceWithImportState = &firewallSettingsResource{}
)

// FirewallSettingsResource manages domain-level firewall settings.
func FirewallSettingsResource() resource.Resource {
	return &firewallSettingsResource{}
}

type firewallSettingsResource struct {
	client *client.Client
}

type firewallSettingsModel struct {
	ID                   types.String `tfsdk:"id"`
	DomainName           types.String `tfsdk:"domain_name"`
	IsEnabled            types.Bool   `tfsdk:"is_enabled"`
	DefaultAction        types.String `tfsdk:"default_action"`
	VerifySni            types.Bool   `tfsdk:"verify_sni"`
	SkipGlobalWhitelist  types.Bool   `tfsdk:"skip_global_whitelist"`
	SkipGlobalFirewall   types.Bool   `tfsdk:"skip_global_firewall"`
	DefaultActionDetails types.String `tfsdk:"default_action_details"`
}

func (r *firewallSettingsResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_firewall_settings"
}

func (r *firewallSettingsResource) Schema(_ context.Context, _ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Domain-level firewall settings.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"domain_name": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"is_enabled": schema.BoolAttribute{
				Optional:      true,
				Computed:      true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"default_action": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"verify_sni": schema.BoolAttribute{
				Optional: true,
				Computed: true,
			},
			"skip_global_whitelist": schema.BoolAttribute{
				Optional: true,
				Computed: true,
			},
			"skip_global_firewall": schema.BoolAttribute{
				Optional: true,
				Computed: true,
			},
			"default_action_details": tfhelper.JSONAttribute("Default action details object."),
		},
	}
}

func (r *firewallSettingsResource) Configure(_ context.Context, req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	apiClient, err := tfhelper.ClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", err.Error())
		return
	}

	r.client = apiClient
}

func (r *firewallSettingsResource) Create(ctx context.Context, req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data firewallSettingsModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !r.apply(ctx, &data, &resp.Diagnostics) {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *firewallSettingsResource) Update(ctx context.Context, req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var data firewallSettingsModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !r.apply(ctx, &data, &resp.Diagnostics) {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *firewallSettingsResource) Read(ctx context.Context, req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var data firewallSettingsModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := r.client.SDK().FirewallAPI.
		FirewallSettingsIndex(r.client.AuthContext(ctx), data.DomainName.ValueString()).
		Execute()
	if err != nil {
		sdkErr := client.SDKError(err, httpResp)
		if client.IsNotFoundError(sdkErr) {
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read firewall settings: %s", sdkErr),
		)
		return
	}

	settings := result.GetData()
	flattenFirewallSettings(&settings, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *firewallSettingsResource) Delete(_ context.Context, _ resource.DeleteRequest,
	_ *resource.DeleteResponse,
) {
	// Settings cannot be deleted; removing them from state leaves the API values untouched.
}

func (r *firewallSettingsResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}

func (r *firewallSettingsResource) apply(
	ctx context.Context,
	data *firewallSettingsModel,
	diagnostics *diag.Diagnostics,
) bool {
	settings := cdn.FirewallSettings{}

	if !data.IsEnabled.IsNull() && !data.IsEnabled.IsUnknown() {
		value := data.IsEnabled.ValueBool()
		settings.IsEnabled = &value
	}

	if !data.DefaultAction.IsNull() && !data.DefaultAction.IsUnknown() {
		value := data.DefaultAction.ValueString()
		settings.DefaultAction = &value
	}

	if !data.VerifySni.IsNull() && !data.VerifySni.IsUnknown() {
		value := data.VerifySni.ValueBool()
		settings.VerifySni = &value
	}

	if !data.SkipGlobalWhitelist.IsNull() && !data.SkipGlobalWhitelist.IsUnknown() {
		value := data.SkipGlobalWhitelist.ValueBool()
		settings.SkipGlobalWhitelist = *cdn.NewNullableBool(&value)
	}

	if !data.SkipGlobalFirewall.IsNull() && !data.SkipGlobalFirewall.IsUnknown() {
		value := data.SkipGlobalFirewall.ValueBool()
		settings.SkipGlobalFirewall = *cdn.NewNullableBool(&value)
	}

	if !data.DefaultActionDetails.IsNull() && !data.DefaultActionDetails.IsUnknown() {
		var details cdn.FirewallActionDetails
		if err := tfhelper.UnmarshalJSON(data.DefaultActionDetails, &details); err != nil {
			diagnostics.AddError("Invalid Configuration", err.Error())
			return false
		}

		settings.DefaultActionDetails = *cdn.NewNullableFirewallActionDetails(&details)
	}

	result, httpResp, err := r.client.SDK().FirewallAPI.
		FirewallSettingsUpdate(r.client.AuthContext(ctx), data.DomainName.ValueString()).
		FirewallSettings(settings).
		Execute()
	if err != nil {
		diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to update firewall settings: %s", client.SDKError(err, httpResp)),
		)
		return false
	}

	updated := result.GetData()
	flattenFirewallSettings(&updated, data)

	return true
}

func flattenFirewallSettings(settings *cdn.FirewallSettingsView, data *firewallSettingsModel) {
	data.ID = data.DomainName

	if settings == nil {
		return
	}

	data.IsEnabled = boolValue(settings.IsEnabled)
	data.DefaultAction = stringValue(settings.DefaultAction)
	data.VerifySni = boolValue(settings.VerifySni)
	data.SkipGlobalWhitelist = nullableBoolValue(settings.SkipGlobalWhitelist)
	data.SkipGlobalFirewall = nullableBoolValue(settings.SkipGlobalFirewall)
	data.DefaultActionDetails = tfhelper.JSONStringOrNull(settings.DefaultActionDetails)
}

func nullableBoolValue(value cdn.NullableBool) types.Bool {
	converted := value.Get()
	if converted == nil {
		return types.BoolNull()
	}

	return types.BoolValue(*converted)
}
