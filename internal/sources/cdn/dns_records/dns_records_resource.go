package dns_records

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

var _ resource.Resource = &DnsRecordsResource{}
var _ resource.ResourceWithImportState = &DnsRecordsResource{}
var _ resource.ResourceWithValidateConfig = &DnsRecordsResource{}
var _ resource.ResourceWithUpgradeState = &DnsRecordsResource{}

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
		// 1: `value` (a jsonencode string) became one typed attribute per `type`.
		Version: 1,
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
			"ip_filter_mode": schema.SingleNestedAttribute{
				Computed: true,
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"count":      schema.StringAttribute{Optional: true, Computed: true},
					"order":      schema.StringAttribute{Optional: true, Computed: true},
					"geo_filter": schema.StringAttribute{Optional: true, Computed: true},
				},

				Description: "",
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
			"a": schema.ListNestedAttribute{
				Optional: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"ip":      schema.StringAttribute{Required: true},
						"port":    schema.Int64Attribute{Optional: true, Computed: true},
						"weight":  schema.Int64Attribute{Optional: true, Computed: true},
						"country": schema.StringAttribute{Optional: true, Computed: true},
					},
				},

				Description: "Value of a `a` record; set exactly when type is \"a\".",
			},
			"aaaa": schema.ListNestedAttribute{
				Optional: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"ip":      schema.StringAttribute{Required: true},
						"port":    schema.Int64Attribute{Optional: true, Computed: true},
						"weight":  schema.Int64Attribute{Optional: true, Computed: true},
						"country": schema.StringAttribute{Optional: true, Computed: true},
					},
				},

				Description: "Value of a `aaaa` record; set exactly when type is \"aaaa\".",
			},
			"aname": schema.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"location":    schema.StringAttribute{Required: true},
					"host_header": schema.StringAttribute{Required: true},
					"port":        schema.Int64Attribute{Optional: true, Computed: true},
				},

				Description: "Value of a `aname` record; set exactly when type is \"aname\".",
			},
			"caa": schema.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"value": schema.StringAttribute{Required: true},
					"tag":   schema.StringAttribute{Required: true},
				},

				Description: "Value of a `caa` record; set exactly when type is \"caa\".",
			},
			"cname": schema.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"host":        schema.StringAttribute{Required: true},
					"host_header": schema.StringAttribute{Required: true},
					"port":        schema.Int64Attribute{Optional: true, Computed: true},
				},

				Description: "Value of a `cname` record; set exactly when type is \"cname\".",
			},
			"dkim": schema.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"text": schema.StringAttribute{Required: true},
				},

				Description: "Value of a `dkim` record; set exactly when type is \"dkim\".",
			},
			"mx": schema.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"host":     schema.StringAttribute{Required: true},
					"priority": schema.Int64Attribute{Required: true},
				},

				Description: "Value of a `mx` record; set exactly when type is \"mx\".",
			},
			"ns": schema.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"host": schema.StringAttribute{Required: true},
				},

				Description: "Value of a `ns` record; set exactly when type is \"ns\".",
			},
			"ptr": schema.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"domain": schema.StringAttribute{Optional: true, Computed: true},
				},

				Description: "Value of a `ptr` record; set exactly when type is \"ptr\".",
			},
			"spf": schema.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"text": schema.StringAttribute{Required: true},
				},

				Description: "Value of a `spf` record; set exactly when type is \"spf\".",
			},
			"srv": schema.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"target":   schema.StringAttribute{Required: true},
					"port":     schema.Int64Attribute{Required: true},
					"weight":   schema.Int64Attribute{Optional: true, Computed: true},
					"priority": schema.Int64Attribute{Optional: true, Computed: true},
				},

				Description: "Value of a `srv` record; set exactly when type is \"srv\".",
			},
			"tlsa": schema.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"usage":         schema.StringAttribute{Required: true},
					"selector":      schema.StringAttribute{Required: true},
					"matching_type": schema.StringAttribute{Required: true},
					"certificate":   schema.StringAttribute{Required: true},
				},

				Description: "Value of a `tlsa` record; set exactly when type is \"tlsa\".",
			},
			"txt": schema.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"text": schema.StringAttribute{Required: true},
				},

				Description: "Value of a `txt` record; set exactly when type is \"txt\".",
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

// ValidateConfig requires exactly the value attribute matching `type`.
func (r *DnsRecordsResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config DnsRecordsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := config.checkVariant(); err != nil {
		resp.Diagnostics.AddError("Invalid dns_records value", err.Error())
	}
}

// UpgradeState moves a version 0 `value` JSON string to the attribute of its type.
func (r *DnsRecordsResource) UpgradeState(ctx context.Context) map[int64]resource.StateUpgrader {
	return map[int64]resource.StateUpgrader{
		0: {StateUpgrader: func(ctx context.Context, req resource.UpgradeStateRequest, resp *resource.UpgradeStateResponse) {
			v, err := client.UpgradeVariantState(req.RawState.JSON, resp.State.Schema.Type().TerraformType(ctx), DnsRecordsVariants, DnsRecordsVariantPaths)
			if err != nil {
				resp.Diagnostics.AddError("Unable to upgrade dns_records state", err.Error())
				return
			}
			resp.State.Raw = v
		}},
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

	respBody, err := r.client.DoRequest(ctx, "POST", fmt.Sprintf("/dns/%v/records", url.PathEscape(plan.Domain.ValueString())), reqBody)
	if err != nil {
		resp.Diagnostics.AddError("Error creating dns_records", err.Error())
		return
	}

	// Write responses may be empty or message-only: tolerate that, then refresh via GET.
	result, decErr := client.DecodeObject(respBody, true)
	if decErr != nil {
		resp.Diagnostics.AddWarning("Unexpected create response", fmt.Sprintf("Could not parse the dns_records create response: %s", decErr))
	}
	planned := plan
	plan.FromMap(result)
	if err := r.refresh(ctx, &plan); err != nil {
		resp.Diagnostics.AddWarning("Could not refresh dns_records", err.Error())
	}
	plan.keepPlanned(&planned)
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

	respBody, err := r.client.DoRequest(ctx, "GET", fmt.Sprintf("/dns/%v/records/%v", url.PathEscape(state.Domain.ValueString()), url.PathEscape(state.Id.ValueString())), nil)
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error reading dns_records", err.Error())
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

// refresh reads the dns_records back after a write, so state holds what the API
// stored; m keeps its values when the API returns nothing.
func (r *DnsRecordsResource) refresh(ctx context.Context, m *DnsRecordsModel) error {
	respBody, err := r.client.DoRequest(ctx, "GET", fmt.Sprintf("/dns/%v/records/%v", url.PathEscape(m.Domain.ValueString()), url.PathEscape(m.Id.ValueString())), nil)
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

	respBody, err := r.client.DoRequest(ctx, "PUT", fmt.Sprintf("/dns/%v/records/%v", url.PathEscape(plan.Domain.ValueString()), url.PathEscape(plan.Id.ValueString())), reqBody)
	if err != nil {
		resp.Diagnostics.AddError("Error updating dns_records", err.Error())
		return
	}

	// Write responses may be empty or message-only: tolerate that, then refresh via GET.
	result, decErr := client.DecodeObject(respBody, true)
	if decErr != nil {
		resp.Diagnostics.AddWarning("Unexpected update response", fmt.Sprintf("Could not parse the dns_records update response: %s", decErr))
	}
	planned := plan
	plan.FromMap(result)
	if err := r.refresh(ctx, &plan); err != nil {
		resp.Diagnostics.AddWarning("Could not refresh dns_records", err.Error())
	}
	plan.keepPlanned(&planned)

	tflog.Trace(ctx, "updated dns_records resource")
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *DnsRecordsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state DnsRecordsModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.DoRequest(ctx, "DELETE", fmt.Sprintf("/dns/%v/records/%v", url.PathEscape(state.Domain.ValueString()), url.PathEscape(state.Id.ValueString())), nil)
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
