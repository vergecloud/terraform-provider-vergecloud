package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/models"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &RateLimitRuleResource{}
var _ resource.ResourceWithImportState = &RateLimitRuleResource{}

func NewRateLimitRuleResource() resource.Resource {
	return &RateLimitRuleResource{}
}

// RateLimitRuleResource defines the resource implementation.
type RateLimitRuleResource struct {
	client *client.Client
}

// RateLimitRuleResourceModel describes the resource data model.
type RateLimitRuleResourceModel struct {
	ID             types.String `tfsdk:"id"`
	DomainName     types.String `tfsdk:"domain_name"`
	URLPattern     types.String `tfsdk:"url_pattern"`
	Rate           types.Int64  `tfsdk:"rate"`
	TimeDuration   types.Int64  `tfsdk:"time_duration"`
	Burst          types.Int64  `tfsdk:"burst"`
	BlockDuration  types.Int64  `tfsdk:"block_duration"`
	Action         types.String `tfsdk:"action"`
	IsEnabled      types.Bool   `tfsdk:"is_enabled"`
	Description    types.String `tfsdk:"description"`
	AllowedMethods types.List   `tfsdk:"allowed_methods"`
	ExcludeSources types.List   `tfsdk:"exclude_sources"`
}

func (r *RateLimitRuleResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_rate_limit_rule"
}

func (r *RateLimitRuleResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Rate limit rule resource for VergeCloud CDN",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Rate limit rule identifier",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain name",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"url_pattern": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "URL pattern to apply rate limiting to",
			},
			"rate": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "Number of requests allowed per time duration",
			},
			"time_duration": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "Time duration in seconds for rate limiting window",
			},
			"burst": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(0),
				MarkdownDescription: "Burst capacity for rate limiting",
			},
			"block_duration": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(300),
				MarkdownDescription: "Duration in seconds to block requests after rate limit is exceeded",
			},
			"action": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Action to take when rate limit is exceeded (block, challenge, js_challenge)",
			},
			"is_enabled": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: "Whether the rate limit rule is enabled",
			},
			"description": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Description of the rate limit rule",
			},
			"allowed_methods": schema.ListAttribute{
				ElementType:         types.StringType,
				Optional:            true,
				MarkdownDescription: "HTTP methods to apply rate limiting to",
			},
			"exclude_sources": schema.ListAttribute{
				ElementType:         types.StringType,
				Optional:            true,
				MarkdownDescription: "IP addresses or ranges to exclude from rate limiting",
			},
		},
	}
}

func (r *RateLimitRuleResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.Client)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	r.client = client
}

func (r *RateLimitRuleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data RateLimitRuleResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Convert allowed methods and exclude sources
	var allowedMethods []string
	if !data.AllowedMethods.IsNull() {
		resp.Diagnostics.Append(data.AllowedMethods.ElementsAs(ctx, &allowedMethods, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	var excludeSources []string
	if !data.ExcludeSources.IsNull() {
		resp.Diagnostics.Append(data.ExcludeSources.ElementsAs(ctx, &excludeSources, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	// Create API request
	createReq := models.CreateRateLimitRuleRequest{
		URLPattern:     data.URLPattern.ValueString(),
		Rate:           int(data.Rate.ValueInt64()),
		TimeDuration:   int(data.TimeDuration.ValueInt64()),
		Burst:          int(data.Burst.ValueInt64()),
		BlockDuration:  int(data.BlockDuration.ValueInt64()),
		Action:         data.Action.ValueString(),
		IsEnabled:      data.IsEnabled.ValueBool(),
		Description:    data.Description.ValueString(),
		AllowedMethods: allowedMethods,
		ExcludeSources: excludeSources,
	}

	// Call API
	var rateLimitRule models.RateLimitRule
	path := r.client.BuildPath("/v1/rate-limits/{domain}", map[string]string{
		"domain": data.DomainName.ValueString(),
	})

	err := r.client.Post(ctx, path, createReq, &rateLimitRule)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create rate limit rule, got error: %s", err))
		return
	}

	// Map response back to schema
	r.mapRateLimitRuleToModel(ctx, &rateLimitRule, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *RateLimitRuleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data RateLimitRuleResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Get rate limit rule from API
	var rateLimitRule models.RateLimitRule
	path := r.client.BuildPath("/v1/rate-limits/{domain}/{id}", map[string]string{
		"domain": data.DomainName.ValueString(),
		"id":     data.ID.ValueString(),
	})

	err := r.client.Get(ctx, path, &rateLimitRule)
	if err != nil {
		if client.IsNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read rate limit rule, got error: %s", err))
		return
	}

	// Map response back to schema
	r.mapRateLimitRuleToModel(ctx, &rateLimitRule, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *RateLimitRuleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data RateLimitRuleResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Convert allowed methods and exclude sources
	var allowedMethods []string
	if !data.AllowedMethods.IsNull() {
		resp.Diagnostics.Append(data.AllowedMethods.ElementsAs(ctx, &allowedMethods, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	var excludeSources []string
	if !data.ExcludeSources.IsNull() {
		resp.Diagnostics.Append(data.ExcludeSources.ElementsAs(ctx, &excludeSources, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	// Create API request
	isEnabled := data.IsEnabled.ValueBool()
	updateReq := models.UpdateRateLimitRuleRequest{
		URLPattern:     data.URLPattern.ValueString(),
		Rate:           int(data.Rate.ValueInt64()),
		TimeDuration:   int(data.TimeDuration.ValueInt64()),
		Burst:          int(data.Burst.ValueInt64()),
		BlockDuration:  int(data.BlockDuration.ValueInt64()),
		Action:         data.Action.ValueString(),
		IsEnabled:      &isEnabled,
		Description:    data.Description.ValueString(),
		AllowedMethods: allowedMethods,
		ExcludeSources: excludeSources,
	}

	// Call API
	var rateLimitRule models.RateLimitRule
	path := r.client.BuildPath("/v1/rate-limits/{domain}/{id}", map[string]string{
		"domain": data.DomainName.ValueString(),
		"id":     data.ID.ValueString(),
	})

	err := r.client.Put(ctx, path, updateReq, &rateLimitRule)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update rate limit rule, got error: %s", err))
		return
	}

	// Map response back to schema
	r.mapRateLimitRuleToModel(ctx, &rateLimitRule, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *RateLimitRuleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data RateLimitRuleResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Delete rate limit rule via API
	path := r.client.BuildPath("/v1/rate-limits/{domain}/{id}", map[string]string{
		"domain": data.DomainName.ValueString(),
		"id":     data.ID.ValueString(),
	})

	err := r.client.Delete(ctx, path)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete rate limit rule, got error: %s", err))
		return
	}
}

func (r *RateLimitRuleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Import format: domain_name:rate_limit_rule_id
	parts := strings.Split(req.ID, ":")
	if len(parts) != 2 {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			"Import ID must be in the format: domain_name:rate_limit_rule_id",
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}

// mapRateLimitRuleToModel maps a RateLimitRule API response to the Terraform model
func (r *RateLimitRuleResource) mapRateLimitRuleToModel(ctx context.Context, rlr *models.RateLimitRule, data *RateLimitRuleResourceModel, diags *diag.Diagnostics) {
	data.ID = types.StringValue(rlr.ID)
	data.URLPattern = types.StringValue(rlr.URLPattern)
	data.Rate = types.Int64Value(int64(rlr.Rate))
	data.TimeDuration = types.Int64Value(int64(rlr.TimeDuration))
	data.Burst = types.Int64Value(int64(rlr.Burst))
	data.BlockDuration = types.Int64Value(int64(rlr.BlockDuration))
	data.Action = types.StringValue(rlr.Action)
	data.IsEnabled = types.BoolValue(rlr.IsEnabled)
	data.Description = types.StringValue(rlr.Description)

	// Convert allowed methods
	if len(rlr.AllowedMethods) > 0 {
		allowedMethodsList, diagsConvert := types.ListValueFrom(ctx, types.StringType, rlr.AllowedMethods)
		diags.Append(diagsConvert...)
		if !diags.HasError() {
			data.AllowedMethods = allowedMethodsList
		}
	}

	// Convert exclude sources
	if len(rlr.ExcludeSources) > 0 {
		excludeSourcesList, diagsConvert := types.ListValueFrom(ctx, types.StringType, rlr.ExcludeSources)
		diags.Append(diagsConvert...)
		if !diags.HasError() {
			data.ExcludeSources = excludeSourcesList
		}
	}
}
