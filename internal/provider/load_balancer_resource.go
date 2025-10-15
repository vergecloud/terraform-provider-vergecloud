package provider

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"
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
	"github.com/vergecloud/vergecloud-go"
	"github.com/vergecloud/vergecloud-go/models/apierrors"
	"github.com/vergecloud/vergecloud-go/models/components"
	"github.com/vergecloud/vergecloud-go/optionalnullable"
)

const (
	DefaultLBHealthCheckInterval = 30
	DefaultLBHealthCheckTimeout  = 5
	DefaultLBHealthCheckRetries  = 3

	// Default load balancer settings used when the API does not return configured values.
	defaultLoadBalancerMethod       = "round_robin"
	defaultLoadBalancerKeepalive    = "off"
	defaultLoadBalancerNextUpstream = "error timeout invalid_header http_500"
	defaultOriginProtocolHTTP       = "http"
	defaultOriginProtocolHTTPS      = "https"
	defaultOriginPort               = 80
	defaultOriginPortTLS            = 443
)

type loadBalancerDefaults struct {
	method       string
	keepalive    string
	nextUpstream string
}

// Ensure provider defined types fully satisfy framework interfaces.
var (
	_ resource.Resource                = &LoadBalancerResource{}
	_ resource.ResourceWithImportState = &LoadBalancerResource{}
)

// NewLoadBalancerResource creates a new load balancer resource.
func NewLoadBalancerResource() resource.Resource {
	return &LoadBalancerResource{}
}

// LoadBalancerResource defines the resource implementation.
type LoadBalancerResource struct {
	client *vergecloud.VergeCloud
}

// LoadBalancerResourceModel describes the resource data model.
type LoadBalancerResourceModel struct {
	HealthCheck *LoadBalancerHealthCheckModel `tfsdk:"health_check"`
	ID          types.String                  `tfsdk:"id"`
	DomainName  types.String                  `tfsdk:"domain_name"`
	Name        types.String                  `tfsdk:"name"`
	Description types.String                  `tfsdk:"description"`
	Region      types.String                  `tfsdk:"region"`
	Origins     []LoadBalancerOriginModel     `tfsdk:"origins"`
	Enabled     types.Bool                    `tfsdk:"enabled"`
}

// LoadBalancerOriginModel describes the origin model.
type LoadBalancerOriginModel struct {
	Name    types.String `tfsdk:"name"`
	Address types.String `tfsdk:"address"`
	Weight  types.Int64  `tfsdk:"weight"`
	Enabled types.Bool   `tfsdk:"enabled"`
}

// LoadBalancerHealthCheckModel describes the health check model.
type LoadBalancerHealthCheckModel struct {
	Path     types.String `tfsdk:"path"`
	Interval types.Int64  `tfsdk:"interval"`
	Timeout  types.Int64  `tfsdk:"timeout"`
	Retries  types.Int64  `tfsdk:"retries"`
	Enabled  types.Bool   `tfsdk:"enabled"`
}

// Metadata returns the metadata for the load balancer resource.
func (r *LoadBalancerResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_load_balancer"
}

// Schema returns the schema for the load balancer resource.
func (r *LoadBalancerResource) Schema(
	_ context.Context,
	_ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Load balancer resource for VergeCloud CDN",
		Attributes:          r.buildLoadBalancerAttributes(),
		Blocks:              r.buildLoadBalancerBlocks(),
	}
}

// Configure configures the load balancer resource.
func (r *LoadBalancerResource) Configure(_ context.Context, req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*vergecloud.VergeCloud)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf(
				"Expected *vergecloud.VergeCloud, got: %T. Please report this issue to the provider developers.",
				req.ProviderData,
			),
		)

		return
	}

	r.client = client
}

// Create creates a load balancer in the API.
func (r *LoadBalancerResource) Create(
	ctx context.Context,
	req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var plan LoadBalancerResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if r.client == nil {
		resp.Diagnostics.AddError(
			"Client Not Configured",
			"The VergeCloud client is not configured. Please configure the provider before applying.",
		)
		return
	}

	domain := plan.DomainName.ValueString()
	defaults, defaultsDiags := r.loadBalancerDefaults(ctx, domain)
	resp.Diagnostics.Append(defaultsDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	store := r.buildLoadBalancerStore(&plan, defaults)

	createResp, err := r.client.LoadBalancers.Create(
		ctx,
		domain,
		store,
	)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to create load balancer: %v", err),
		)
		return
	}

	if createResp == nil || createResp.HumaResponseLBResponseBody == nil {
		resp.Diagnostics.AddError(
			"Client Error",
			"Unable to create load balancer: empty response payload.",
		)
		return
	}

	lb := createResp.HumaResponseLBResponseBody.GetData()
	if lbID := lb.GetID(); lbID != nil {
		plan.ID = types.StringValue(*lbID)
	} else {
		resp.Diagnostics.AddError(
			"Client Error",
			"Unable to determine load balancer identifier from response.",
		)
		return
	}

	poolDiags := r.ensurePrimaryPool(ctx, domain, plan.ID.ValueString(), &plan, defaults)
	resp.Diagnostics.Append(poolDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	refreshDiags := r.refreshLoadBalancerState(ctx, &plan, nil)
	resp.Diagnostics.Append(refreshDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read reads a load balancer from the API.
func (r *LoadBalancerResource) Read(
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var state LoadBalancerResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if r.client == nil {
		resp.Diagnostics.AddError(
			"Client Not Configured",
			"The VergeCloud client is not configured. Please configure the provider before running this resource.",
		)
		return
	}

	if state.ID.IsNull() || state.ID.ValueString() == "" {
		resp.State.RemoveResource(ctx)
		return
	}

	refreshDiags := r.refreshLoadBalancerState(ctx, &state, &state)
	resp.Diagnostics.Append(refreshDiags...)
	if resp.Diagnostics.HasError() {
		if isLoadBalancerNotFoundDiagnostics(resp.Diagnostics) {
			resp.State.RemoveResource(ctx)
			resp.Diagnostics = nil
		}
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update updates a load balancer in the API.
func (r *LoadBalancerResource) Update(
	ctx context.Context,
	req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var plan LoadBalancerResourceModel
	var state LoadBalancerResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if r.client == nil {
		resp.Diagnostics.AddError(
			"Client Not Configured",
			"The VergeCloud client is not configured. Please configure the provider before applying.",
		)
		return
	}

	domain := plan.DomainName.ValueString()
	lbID := state.ID.ValueString()
	if lbID == "" {
		resp.Diagnostics.AddError(
			"Missing Load Balancer ID",
			"Load balancer identifier is missing from state. Please re-create the resource.",
		)
		return
	}

	defaults, defaultsDiags := r.loadBalancerDefaults(ctx, domain)
	resp.Diagnostics.Append(defaultsDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	updateReq := r.buildLoadBalancerUpdate(&plan, lbID, defaults)

	updateResp, err := r.client.LoadBalancers.Patch(
		ctx,
		domain,
		lbID,
		updateReq,
	)
	if err != nil && !isLoadBalancerNotFound(err) {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to update load balancer: %v", err),
		)
		return
	}

	if updateResp != nil && updateResp.HumaResponseLBResponseBody == nil {
		resp.Diagnostics.AddError(
			"Client Error",
			"Unable to update load balancer: empty response payload.",
		)
		return
	}

	poolDiags := r.ensurePrimaryPool(ctx, domain, lbID, &plan, defaults)
	resp.Diagnostics.Append(poolDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	refreshDiags := r.refreshLoadBalancerState(ctx, &plan, &state)
	resp.Diagnostics.Append(refreshDiags...)
	if resp.Diagnostics.HasError() {
		if isLoadBalancerNotFoundDiagnostics(resp.Diagnostics) {
			resp.State.RemoveResource(ctx)
			resp.Diagnostics = nil
		}
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete deletes a load balancer from the API.
func (r *LoadBalancerResource) Delete(
	ctx context.Context,
	req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var state LoadBalancerResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if r.client == nil {
		resp.Diagnostics.AddError(
			"Client Not Configured",
			"The VergeCloud client is not configured. Please configure the provider before applying.",
		)
		return
	}

	if state.ID.IsNull() || state.ID.ValueString() == "" {
		return
	}

	_, err := r.client.LoadBalancers.Delete(
		ctx,
		state.DomainName.ValueString(),
		state.ID.ValueString(),
	)
	if err != nil && !isLoadBalancerNotFound(err) {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to delete load balancer: %v", err),
		)
	}
}

// ImportState imports a load balancer from the API.
func (r *LoadBalancerResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	parts := strings.Split(req.ID, ":")
	if len(parts) != ImportIDPartsCount {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			"Import ID must be in the format: domain_name:load_balancer_id",
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}

// buildLoadBalancerAttributes creates the main attributes for the load balancer schema.
func (r *LoadBalancerResource) buildLoadBalancerAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"id": schema.StringAttribute{
			Computed:            true,
			MarkdownDescription: "Load balancer identifier",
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
		"name": schema.StringAttribute{
			Required:            true,
			MarkdownDescription: "Load balancer name",
		},
		"description": schema.StringAttribute{
			Optional:            true,
			MarkdownDescription: "Load balancer description",
		},
		"enabled": schema.BoolAttribute{
			Optional:            true,
			Computed:            true,
			Default:             booldefault.StaticBool(true),
			MarkdownDescription: "Whether the load balancer is enabled",
		},
		"region": schema.StringAttribute{
			Optional:            true,
			MarkdownDescription: "Load balancer region",
		},
	}
}

// buildOriginBlock creates the origins block for the load balancer schema.
func (r *LoadBalancerResource) buildOriginBlock() schema.ListNestedBlock {
	return schema.ListNestedBlock{
		MarkdownDescription: "Origin servers for the load balancer",
		NestedObject: schema.NestedBlockObject{
			Attributes: map[string]schema.Attribute{
				"name": schema.StringAttribute{
					Required:            true,
					MarkdownDescription: "Origin name",
				},
				"address": schema.StringAttribute{
					Required:            true,
					MarkdownDescription: "Origin server address. Supports host or host:port formats.",
				},
				"weight": schema.Int64Attribute{
					Optional:            true,
					Computed:            true,
					Default:             int64default.StaticInt64(1),
					MarkdownDescription: "Origin weight for load balancing",
				},
				"enabled": schema.BoolAttribute{
					Optional:            true,
					Computed:            true,
					Default:             booldefault.StaticBool(true),
					MarkdownDescription: "Whether the origin is enabled",
				},
			},
		},
	}
}

// buildHealthCheckBlock creates the health check block for the load balancer schema.
func (r *LoadBalancerResource) buildHealthCheckBlock() schema.SingleNestedBlock {
	return schema.SingleNestedBlock{
		MarkdownDescription: "Health check configuration",
		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
				MarkdownDescription: "Whether health checks are enabled",
			},
			"path": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Health check path",
			},
			"interval": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(DefaultLBHealthCheckInterval),
				MarkdownDescription: "Health check interval in seconds",
			},
			"timeout": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(DefaultLBHealthCheckTimeout),
				MarkdownDescription: "Health check timeout in seconds",
			},
			"retries": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(DefaultLBHealthCheckRetries),
				MarkdownDescription: "Number of health check retries",
			},
		},
	}
}

// buildLoadBalancerBlocks creates the nested blocks for the load balancer schema.
func (r *LoadBalancerResource) buildLoadBalancerBlocks() map[string]schema.Block {
	return map[string]schema.Block{
		"origins":      r.buildOriginBlock(),
		"health_check": r.buildHealthCheckBlock(),
	}
}

func (r *LoadBalancerResource) buildLoadBalancerStore(plan *LoadBalancerResourceModel, defaults loadBalancerDefaults) components.LoadBalancerStore {
	store := components.LoadBalancerStore{
		Name:   plan.Name.ValueString(),
		Method: defaults.method,
		Status: plan.Enabled.ValueBool(),
	}

	if desc := plan.Description.ValueString(); desc != "" {
		store.Description = vergecloud.Pointer(desc)
	}

	return store
}

func (r *LoadBalancerResource) buildLoadBalancerUpdate(plan *LoadBalancerResourceModel, lbID string, defaults loadBalancerDefaults) components.LoadBalancer {
	update := components.LoadBalancer{
		ID:     vergecloud.Pointer(lbID),
		Name:   vergecloud.Pointer(plan.Name.ValueString()),
		Method: vergecloud.Pointer(defaults.method),
		Status: vergecloud.Pointer(plan.Enabled.ValueBool()),
	}

	if desc := plan.Description.ValueString(); desc != "" {
		update.Description = vergecloud.Pointer(desc)
	}

	return update
}

func (r *LoadBalancerResource) loadBalancerDefaults(ctx context.Context, domain string) (loadBalancerDefaults, diag.Diagnostics) {
	defaults := loadBalancerDefaults{
		method:       defaultLoadBalancerMethod,
		keepalive:    defaultLoadBalancerKeepalive,
		nextUpstream: defaultLoadBalancerNextUpstream,
	}

	var diags diag.Diagnostics

	if r.client == nil {
		return defaults, diags
	}

	settingsResp, err := r.client.LoadBalancers.GetSettings(
		ctx,
		domain,
	)
	if err != nil {
		diags.AddWarning(
			"Unable to retrieve load balancer defaults",
			fmt.Sprintf("Falling back to static defaults due to API error: %v", err),
		)
		return defaults, diags
	}

	if settingsResp == nil || settingsResp.HumaResponseLBSettingResponseBody == nil {
		return defaults, diags
	}

	settings := settingsResp.HumaResponseLBSettingResponseBody.GetData()

	if method := settings.GetMethod(); method != nil && *method != "" {
		defaults.method = *method
	}

	if keepalive := settings.GetKeepalive(); keepalive != nil && *keepalive != "" {
		defaults.keepalive = *keepalive
	}

	if next := settings.GetNextUpstreamTCP(); next != nil && *next != "" {
		defaults.nextUpstream = *next
	}

	return defaults, diags
}

func (r *LoadBalancerResource) ensurePrimaryPool(
	ctx context.Context,
	domain, lbID string,
	plan *LoadBalancerResourceModel,
	defaults loadBalancerDefaults,
) diag.Diagnostics {
	var diags diag.Diagnostics

	pools, err := r.fetchPools(ctx, domain, lbID)
	if err != nil {
		diags.AddError(
			"Client Error",
			fmt.Sprintf("Unable to retrieve load balancer pools: %v", err),
		)
		return diags
	}

	originStores := convertOriginsToStores(plan.Origins)

	regions := buildRegionSlice(plan.Region)

	if len(pools) == 0 {
		store := components.LoadBalancerPoolStoreWithOrigin{
			Name:            plan.Name.ValueString(),
			Status:          plan.Enabled.ValueBool(),
			Keepalive:       defaults.keepalive,
			Method:          defaults.method,
			NextUpstreamTCP: defaults.nextUpstream,
		}

		if len(originStores) > 0 || plan.Origins != nil {
			store.Origins = optionalnullable.From(&originStores)
		}

		if len(regions) > 0 {
			store.Regions = optionalnullable.From(&regions)
		}

		_, err := r.client.LoadBalancers.CreatePool(
			ctx,
			domain,
			lbID,
			store,
		)
		if err != nil {
			diags.AddError(
				"Client Error",
				fmt.Sprintf("Unable to create load balancer pool: %v", err),
			)
		}

		return diags
	}

	primary := pools[0]
	store := components.LoadBalancerPoolStoreWithOrigin{
		Name:            fallbackString(primary.GetName(), plan.Name.ValueString()),
		Status:          plan.Enabled.ValueBool(),
		Keepalive:       fallbackString(primary.GetKeepalive(), defaults.keepalive),
		Method:          fallbackString(primary.GetMethod(), defaults.method),
		NextUpstreamTCP: fallbackString(primary.GetNextUpstreamTCP(), defaults.nextUpstream),
	}

	if len(originStores) > 0 || plan.Origins != nil {
		store.Origins = optionalnullable.From(&originStores)
	}

	if len(regions) > 0 {
		store.Regions = optionalnullable.From(&regions)
	}

	if primaryID := primary.GetID(); primaryID != nil && *primaryID != "" {
		_, err := r.client.LoadBalancers.UpdatePoolWithOrigins(
			ctx,
			domain,
			lbID,
			*primaryID,
			store,
		)
		if err != nil {
			diags.AddError(
				"Client Error",
				fmt.Sprintf("Unable to update load balancer pool: %v", err),
			)
		}
	} else {
		diags.AddError(
			"Client Error",
			"Unable to update load balancer pool: missing pool identifier.",
		)
	}

	return diags
}

func (r *LoadBalancerResource) refreshLoadBalancerState(
	ctx context.Context,
	data *LoadBalancerResourceModel,
	fallback *LoadBalancerResourceModel,
) diag.Diagnostics {
	var diags diag.Diagnostics

	if r.client == nil {
		diags.AddError(
			"Client Not Configured",
			"The VergeCloud client is not configured. Please configure the provider before applying.",
		)
		return diags
	}

	lb, err := r.fetchLoadBalancer(ctx, data.DomainName.ValueString(), data.ID.ValueString())
	if err != nil {
		if isLoadBalancerNotFound(err) {
			diags.AddError(
				"Load Balancer Not Found",
				"The load balancer could not be found. It may have been deleted outside of Terraform.",
			)
			return diags
		}
		diags.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read load balancer: %v", err),
		)
		return diags
	}

	pools, err := r.fetchPools(ctx, data.DomainName.ValueString(), data.ID.ValueString())
	if err != nil {
		diags.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read load balancer pools: %v", err),
		)
		return diags
	}

	var primary *components.LBPResponse
	if len(pools) > 0 {
		primary = &pools[0]
	}

	r.mapLBResponseToModel(lb, primary, data, fallback)

	return diags
}

func (r *LoadBalancerResource) fetchLoadBalancer(ctx context.Context, domain, id string) (*components.LBResponse, error) {
	if domain == "" || id == "" {
		return nil, fmt.Errorf("domain and load balancer identifier must be provided")
	}

	resp, err := r.client.LoadBalancers.Get(
		ctx,
		domain,
		id,
	)
	if err != nil {
		return nil, err
	}

	if resp == nil || resp.HumaResponseLBResponseBody == nil {
		return nil, fmt.Errorf("empty response payload")
	}

	data := resp.HumaResponseLBResponseBody.GetData()
	return &data, nil
}

func (r *LoadBalancerResource) fetchPools(ctx context.Context, domain, lbID string) ([]components.LBPResponse, error) {
	resp, err := r.client.LoadBalancers.GetPools(
		ctx,
		domain,
		lbID,
	)
	if err != nil {
		return nil, err
	}

	if resp == nil || resp.HumaResponseListLBPResponseBody == nil {
		return nil, nil
	}

	return resp.HumaResponseListLBPResponseBody.GetData(), nil
}

func (r *LoadBalancerResource) mapLBResponseToModel(
	lb *components.LBResponse,
	pool *components.LBPResponse,
	data *LoadBalancerResourceModel,
	fallback *LoadBalancerResourceModel,
) {
	data.DomainName = types.StringValue(data.DomainName.ValueString())

	if lbID := lb.GetID(); lbID != nil {
		data.ID = types.StringValue(*lbID)
	}

	if name := lb.GetName(); name != nil && *name != "" {
		data.Name = types.StringValue(*name)
	}

	data.Description = types.StringPointerValue(lb.GetDescription())
	data.Enabled = types.BoolPointerValue(lb.GetStatus())

	if pool != nil {
		if origins, ok := pool.GetOrigins().GetOrZero(); ok {
			data.Origins = convertLBOriginsToModel(origins)
		} else if fallback != nil {
			data.Origins = fallback.Origins
		} else {
			data.Origins = nil
		}

		if regions, ok := pool.GetRegions().GetOrZero(); ok && len(regions) > 0 {
			if region := regions[0].GetRegion(); region != nil {
				data.Region = types.StringValue(*region)
			} else if regionName := regions[0].GetName(); regionName != nil {
				data.Region = types.StringValue(*regionName)
			} else {
				data.Region = types.StringNull()
			}
		} else if fallback != nil {
			data.Region = fallback.Region
		} else {
			data.Region = types.StringNull()
		}

		// Health check mapping is currently limited to preserving existing state because the API
		// does not expose structured configuration in the pool update request payload.
		if fallback != nil && fallback.HealthCheck != nil {
			data.HealthCheck = fallback.HealthCheck
		}
	} else {
		if fallback != nil {
			data.Origins = fallback.Origins
			data.Region = fallback.Region
			data.HealthCheck = fallback.HealthCheck
		} else {
			data.Origins = nil
			data.Region = types.StringNull()
			data.HealthCheck = nil
		}
	}
}

func convertOriginsToStores(origins []LoadBalancerOriginModel) []components.LoadBalancerOriginStore {
	if origins == nil {
		return nil
	}

	result := make([]components.LoadBalancerOriginStore, 0, len(origins))

	for _, origin := range origins {
		host, port := parseOriginAddress(origin.Address.ValueString())
		protocol := defaultOriginProtocolHTTP
		if port == defaultOriginPortTLS {
			protocol = defaultOriginProtocolHTTPS
		}

		result = append(
			result, components.LoadBalancerOriginStore{
				Address:  host,
				Name:     vergecloud.Pointer(origin.Name.ValueString()),
				Port:     port,
				Protocol: protocol,
				Status:   origin.Enabled.ValueBool(),
				Weight:   int(origin.Weight.ValueInt64()),
			},
		)
	}

	return result
}

func convertLBOriginsToModel(origins []components.LBOrigin) []LoadBalancerOriginModel {
	if origins == nil {
		return nil
	}

	result := make([]LoadBalancerOriginModel, 0, len(origins))

	for _, origin := range origins {
		addr := ""
		if host := origin.GetAddress(); host != nil {
			addr = *host
		}

		if port := origin.GetPort(); port != nil && *port != 0 {
			if addr != "" && *port != defaultOriginPort {
				addr = fmt.Sprintf("%s:%d", addr, *port)
			}
		}

		model := LoadBalancerOriginModel{
			Name:    types.StringPointerValue(origin.GetName()),
			Address: types.StringValue(addr),
			Enabled: types.BoolPointerValue(origin.GetStatus()),
		}

		model.Weight = types.Int64PointerValue(intPointerToInt64(origin.GetWeight()))

		result = append(result, model)
	}

	return result
}

func intPointerToInt64(value *int) *int64 {
	if value == nil {
		return nil
	}
	v := int64(*value)
	return &v
}

func parseOriginAddress(address string) (string, int) {
	if address == "" {
		return "", defaultOriginPort
	}

	// Attempt to parse host:port while handling IPv6 notation.
	if strings.Contains(address, ":") {
		host, portStr, err := net.SplitHostPort(address)
		if err == nil {
			if port, convErr := parsePort(portStr); convErr == nil {
				return host, port
			}
		}
	}

	return address, defaultOriginPort
}

func parsePort(value string) (int, error) {
	port, err := strconv.Atoi(value)
	if err != nil {
		return 0, err
	}
	if port <= 0 || port > 65535 {
		return 0, fmt.Errorf("invalid port %d", port)
	}
	return port, nil
}

func buildRegionSlice(region types.String) []string {
	if region.IsNull() || region.ValueString() == "" {
		return nil
	}
	return []string{region.ValueString()}
}

func fallbackString(value *string, fallback string) string {
	if value != nil && *value != "" {
		return *value
	}
	return fallback
}

func isLoadBalancerNotFound(err error) bool {
	var apiErr *apierrors.ErrorModel
	if errors.As(err, &apiErr) {
		if apiErr.Status != nil && *apiErr.Status == 404 {
			return true
		}
	}

	return IsNotFoundError(err)
}

func isLoadBalancerNotFoundDiagnostics(diags diag.Diagnostics) bool {
	for _, d := range diags {
		if d.Severity() == diag.SeverityError && strings.Contains(strings.ToLower(d.Detail()), "not found") {
			return true
		}
	}
	return false
}
