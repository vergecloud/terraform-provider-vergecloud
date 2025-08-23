package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/models"
)

// Ensure provider defined types fully satisfy framework interfaces.
var (
	_ resource.Resource                = &SubscriptionResource{}
	_ resource.ResourceWithImportState = &SubscriptionResource{}
)

// NewSubscriptionResource is a helper function to simplify the provider implementation.
func NewSubscriptionResource() resource.Resource {
	return &SubscriptionResource{}
}

// SubscriptionResource defines the resource implementation.
type SubscriptionResource struct {
	client *client.Client
}

// SubscriptionResourceModel describes the resource data model.
type SubscriptionResourceModel struct {
	ID                 types.String `tfsdk:"id"`
	PlanID             types.String `tfsdk:"plan_id"`
	Status             types.String `tfsdk:"status"`
	CurrentPeriodStart types.String `tfsdk:"current_period_start"`
	CurrentPeriodEnd   types.String `tfsdk:"current_period_end"`
	CancelAtPeriodEnd  types.Bool   `tfsdk:"cancel_at_period_end"`
}

// Metadata sets the resource type name.
func (r *SubscriptionResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_subscription"
}

// Schema defines the schema for the resource.
func (r *SubscriptionResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Subscription resource for managing VergeCloud billing subscriptions.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Subscription identifier",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"plan_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Plan identifier for the subscription",
			},
			"status": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Current status of the subscription",
			},
			"current_period_start": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Start date of the current billing period",
			},
			"current_period_end": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "End date of the current billing period",
			},
			"cancel_at_period_end": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
				MarkdownDescription: "Whether to cancel the subscription at the end of the current period",
			},
		},
	}
}

// Configure configures the resource with the provider client.
func (r *SubscriptionResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

// Create creates a new subscription resource.
func (r *SubscriptionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data SubscriptionResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Create API request
	createReq := models.CreateSubscriptionRequest{
		PlanID: data.PlanID.ValueString(),
	}

	// Call API
	var subscription models.Subscription
	err := r.client.Post(ctx, "/v1/billing/subscriptions", createReq, &subscription)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			FormatResourceError("subscription", "create", err),
		)
		return
	}

	// Map response back to schema
	data.ID = types.StringValue(subscription.ID)
	data.PlanID = types.StringValue(subscription.PlanID)
	data.Status = types.StringValue(subscription.Status)
	data.CancelAtPeriodEnd = types.BoolValue(subscription.CancelAtPeriodEnd)

	if !subscription.CurrentPeriodStart.IsZero() {
		data.CurrentPeriodStart = types.StringValue(subscription.CurrentPeriodStart.Format("2006-01-02T15:04:05Z"))
	}
	if !subscription.CurrentPeriodEnd.IsZero() {
		data.CurrentPeriodEnd = types.StringValue(subscription.CurrentPeriodEnd.Format("2006-01-02T15:04:05Z"))
	}

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Read refreshes the Terraform state with the latest data.
func (r *SubscriptionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data SubscriptionResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Get subscription from API
	var subscription models.Subscription
	path := r.client.BuildPath("/v1/billing/subscriptions/{subscription_id}", map[string]string{
		"subscription_id": data.ID.ValueString(),
	})

	err := r.client.Get(ctx, path, &subscription)
	if err != nil {
		if client.IsNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			"Client Error",
			FormatResourceError("subscription", "read", err),
		)
		return
	}

	// Update the model with fresh data
	data.PlanID = types.StringValue(subscription.PlanID)
	data.Status = types.StringValue(subscription.Status)
	data.CancelAtPeriodEnd = types.BoolValue(subscription.CancelAtPeriodEnd)

	if !subscription.CurrentPeriodStart.IsZero() {
		data.CurrentPeriodStart = types.StringValue(subscription.CurrentPeriodStart.Format("2006-01-02T15:04:05Z"))
	}
	if !subscription.CurrentPeriodEnd.IsZero() {
		data.CurrentPeriodEnd = types.StringValue(subscription.CurrentPeriodEnd.Format("2006-01-02T15:04:05Z"))
	}

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Update updates an existing subscription resource.
func (r *SubscriptionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data SubscriptionResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Create API request
	updateReq := models.UpdateSubscriptionRequest{
		PlanID:            data.PlanID.ValueString(),
		CancelAtPeriodEnd: &[]bool{data.CancelAtPeriodEnd.ValueBool()}[0],
	}

	// Call API
	var subscription models.Subscription
	path := r.client.BuildPath("/v1/billing/subscriptions/{subscription_id}", map[string]string{
		"subscription_id": data.ID.ValueString(),
	})

	err := r.client.Patch(ctx, path, updateReq, &subscription)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			FormatResourceError("subscription", "update", err),
		)
		return
	}

	// Update the model with response data
	data.PlanID = types.StringValue(subscription.PlanID)
	data.Status = types.StringValue(subscription.Status)
	data.CancelAtPeriodEnd = types.BoolValue(subscription.CancelAtPeriodEnd)

	if !subscription.CurrentPeriodStart.IsZero() {
		data.CurrentPeriodStart = types.StringValue(subscription.CurrentPeriodStart.Format("2006-01-02T15:04:05Z"))
	}
	if !subscription.CurrentPeriodEnd.IsZero() {
		data.CurrentPeriodEnd = types.StringValue(subscription.CurrentPeriodEnd.Format("2006-01-02T15:04:05Z"))
	}

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Delete deletes a subscription resource.
func (r *SubscriptionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data SubscriptionResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Cancel subscription via API (typically subscriptions are cancelled, not deleted)
	updateReq := models.UpdateSubscriptionRequest{
		CancelAtPeriodEnd: &[]bool{true}[0],
	}

	path := r.client.BuildPath("/v1/billing/subscriptions/{subscription_id}", map[string]string{
		"subscription_id": data.ID.ValueString(),
	})

	var subscription models.Subscription
	err := r.client.Patch(ctx, path, updateReq, &subscription)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			FormatResourceError("subscription", "cancel", err),
		)
		return
	}
}

// ImportState imports an existing subscription resource.
func (r *SubscriptionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Import ID should be the subscription ID
	if strings.TrimSpace(req.ID) == "" {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			FormatImportError("subscription", req.ID, "subscription_id"),
		)
		return
	}

	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
