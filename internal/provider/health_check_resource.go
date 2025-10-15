package provider

import (
	"context"
	"errors"
	"fmt"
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
	"github.com/vergecloud/vergecloud-go/models/operations"
)

// Health check configuration constants.
const (
	// DefaultHealthCheckPort is the default port for health checks.
	DefaultHealthCheckPort = 80
	// DefaultHealthCheckInterval is the default interval for health checks in seconds.
	DefaultHealthCheckInterval = 30
	// DefaultHealthCheckTimeout is the default timeout for health checks in seconds.
	DefaultHealthCheckTimeout = 5
	// DefaultHealthCheckRetries is the default number of retries for health checks.
	DefaultHealthCheckRetries = 3
	// ImportIDPartsCount is the expected number of parts in import ID.
	ImportIDPartsCount = 2
)

// Ensure provider defined types fully satisfy framework interfaces.
var (
	_ resource.Resource                = &HealthCheckResource{}
	_ resource.ResourceWithImportState = &HealthCheckResource{}
)

// NewHealthCheckResource creates a new health check resource.
func NewHealthCheckResource() resource.Resource {
	return &HealthCheckResource{}
}

// HealthCheckResource defines the resource implementation.
type HealthCheckResource struct {
	client *vergecloud.VergeCloud
}

// HealthCheckResourceModel describes the resource data model.
type HealthCheckResourceModel struct {
	Path        types.String `tfsdk:"path"`
	DomainName  types.String `tfsdk:"domain_name"`
	Name        types.String `tfsdk:"name"`
	Type        types.String `tfsdk:"type"`
	Address     types.String `tfsdk:"address"`
	ID          types.String `tfsdk:"id"`
	Description types.String `tfsdk:"description"`
	Zone        types.String `tfsdk:"zone"`
	Port        types.Int64  `tfsdk:"port"`
	Interval    types.Int64  `tfsdk:"interval"`
	Timeout     types.Int64  `tfsdk:"timeout"`
	Retries     types.Int64  `tfsdk:"retries"`
	Enabled     types.Bool   `tfsdk:"enabled"`
}

// Metadata sets the resource type name.
func (r *HealthCheckResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_health_check"
}

// Schema defines the schema for the health check resource.
func (r *HealthCheckResource) Schema(
	_ context.Context,
	_ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Health check resource for VergeCloud CDN",
		Attributes:          r.getHealthCheckAttributes(),
	}
}

// Configure sets up the resource with the provider client.
func (r *HealthCheckResource) Configure(_ context.Context, req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	// Prevent panic if the provider has not been configured.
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

// Create creates a new health check.
func (r *HealthCheckResource) Create(
	ctx context.Context,
	req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data HealthCheckResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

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

	// Build SDK request
	createReq, diags := r.buildCreateHealthCheckRequest(ctx, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Call API
	apiResp, err := r.client.HealthChecks.Create(
		ctx,
		data.DomainName.ValueString(),
		*createReq,
	)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to create health check: %v", err),
		)
		return
	}

	if apiResp == nil || apiResp.HumaResponseHealthCheckResponseBody == nil {
		resp.Diagnostics.AddError(
			"Client Error",
			"Unable to create health check: empty response payload.",
		)
		return
	}

	// Map response back to schema
	r.mapSDKHealthCheckToModel(ctx, &apiResp.HumaResponseHealthCheckResponseBody.Data, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Read reads a health check from the API.
func (r *HealthCheckResource) Read(
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var data HealthCheckResourceModel

	// Read Terraform state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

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

	domain := data.DomainName.ValueString()
	id := data.ID.ValueString()

	// Call API
	apiResp, err := r.client.HealthChecks.Get(
		ctx,
		domain,
		id,
	)
	if err != nil {
		if isHealthCheckNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read health check: %v", err),
		)
		return
	}

	if apiResp == nil || apiResp.HumaResponseHealthCheckResponseBody == nil {
		resp.Diagnostics.AddError(
			"Client Error",
			"Unable to read health check: empty response payload.",
		)
		return
	}

	// Map response back to schema
	r.mapSDKHealthCheckToModel(ctx, &apiResp.HumaResponseHealthCheckResponseBody.Data, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Update updates a health check in the API.
func (r *HealthCheckResource) Update(
	ctx context.Context,
	req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var data HealthCheckResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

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

	// Build SDK request
	updateReq, diags := r.buildUpdateHealthCheckRequest(ctx, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	domain := data.DomainName.ValueString()
	id := data.ID.ValueString()

	// Call API
	apiResp, err := r.client.HealthChecks.Update(
		ctx,
		domain,
		id,
		*updateReq,
	)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to update health check: %v", err),
		)
		return
	}

	if apiResp == nil || apiResp.HumaResponseHealthCheckResponseBody == nil {
		resp.Diagnostics.AddError(
			"Client Error",
			"Unable to update health check: empty response payload.",
		)
		return
	}

	// Map response back to schema
	r.mapSDKHealthCheckToModel(ctx, &apiResp.HumaResponseHealthCheckResponseBody.Data, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Delete deletes a health check from the API.
func (r *HealthCheckResource) Delete(
	ctx context.Context,
	req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var data HealthCheckResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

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

	// Delete health check via API
	_, err := r.client.HealthChecks.Delete(
		ctx,
		data.DomainName.ValueString(),
		data.ID.ValueString(),
	)
	if err != nil && !isHealthCheckNotFound(err) {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to delete health check: %v", err),
		)
	}
}

// ImportState imports a health check from the API.
func (r *HealthCheckResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	// Import format: domain_name:health_check_id
	parts := strings.Split(req.ID, ":")
	if len(parts) != ImportIDPartsCount {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			"Import ID must be in the format: domain_name:health_check_id",
		)

		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}

// getHealthCheckAttributes returns the attribute definitions for the health check resource.
func (r *HealthCheckResource) getHealthCheckAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"id":          r.getIDAttribute(),
		"domain_name": r.getDomainNameAttribute(),
		"name":        r.getNameAttribute(),
		"type":        r.getTypeAttribute(),
		"address":     r.getAddressAttribute(),
		"port":        r.getPortAttribute(),
		"path":        r.getPathAttribute(),
		"interval":    r.getIntervalAttribute(),
		"timeout":     r.getTimeoutAttribute(),
		"retries":     r.getRetriesAttribute(),
		"enabled":     r.getEnabledAttribute(),
		"description": r.getDescriptionAttribute(),
		"zone":        r.getZoneAttribute(),
	}
}

// getIDAttribute returns the ID attribute definition.
func (r *HealthCheckResource) getIDAttribute() schema.StringAttribute {
	return schema.StringAttribute{
		Computed:            true,
		MarkdownDescription: "Health check identifier",
		PlanModifiers: []planmodifier.String{
			stringplanmodifier.UseStateForUnknown(),
		},
	}
}

// getDomainNameAttribute returns the domain name attribute definition.
func (r *HealthCheckResource) getDomainNameAttribute() schema.StringAttribute {
	return schema.StringAttribute{
		Required:            true,
		MarkdownDescription: "Domain name",
		PlanModifiers: []planmodifier.String{
			stringplanmodifier.RequiresReplace(),
		},
	}
}

// getNameAttribute returns the name attribute definition.
func (r *HealthCheckResource) getNameAttribute() schema.StringAttribute {
	return schema.StringAttribute{
		Required:            true,
		MarkdownDescription: "Health check name",
	}
}

// getTypeAttribute returns the type attribute definition.
func (r *HealthCheckResource) getTypeAttribute() schema.StringAttribute {
	return schema.StringAttribute{
		Required:            true,
		MarkdownDescription: "Health check type (http, https, tcp).",
	}
}

// getAddressAttribute returns the address attribute definition.
func (r *HealthCheckResource) getAddressAttribute() schema.StringAttribute {
	return schema.StringAttribute{
		Required:            true,
		MarkdownDescription: "Target address for health check",
	}
}

// getPortAttribute returns the port attribute definition.
func (r *HealthCheckResource) getPortAttribute() schema.Int64Attribute {
	return schema.Int64Attribute{
		Optional:            true,
		Computed:            true,
		Default:             int64default.StaticInt64(DefaultHealthCheckPort),
		MarkdownDescription: "Target port for health check",
	}
}

// getPathAttribute returns the path attribute definition.
func (r *HealthCheckResource) getPathAttribute() schema.StringAttribute {
	return schema.StringAttribute{
		Optional:            true,
		MarkdownDescription: "Path for HTTP/HTTPS health checks",
	}
}

// getIntervalAttribute returns the interval attribute definition.
func (r *HealthCheckResource) getIntervalAttribute() schema.Int64Attribute {
	return schema.Int64Attribute{
		Optional:            true,
		Computed:            true,
		Default:             int64default.StaticInt64(DefaultHealthCheckInterval),
		MarkdownDescription: "Health check interval in seconds",
	}
}

// getTimeoutAttribute returns the timeout attribute definition.
func (r *HealthCheckResource) getTimeoutAttribute() schema.Int64Attribute {
	return schema.Int64Attribute{
		Optional:            true,
		Computed:            true,
		Default:             int64default.StaticInt64(DefaultHealthCheckTimeout),
		MarkdownDescription: "Health check timeout in seconds",
	}
}

// getRetriesAttribute returns the retries attribute definition.
func (r *HealthCheckResource) getRetriesAttribute() schema.Int64Attribute {
	return schema.Int64Attribute{
		Optional:            true,
		Computed:            true,
		Default:             int64default.StaticInt64(DefaultHealthCheckRetries),
		MarkdownDescription: "Number of retries before marking as unhealthy",
	}
}

// getEnabledAttribute returns the enabled attribute definition.
func (r *HealthCheckResource) getEnabledAttribute() schema.BoolAttribute {
	return schema.BoolAttribute{
		Optional:            true,
		Computed:            true,
		Default:             booldefault.StaticBool(true),
		MarkdownDescription: "Whether the health check is enabled",
	}
}

// getDescriptionAttribute returns the description attribute definition.
func (r *HealthCheckResource) getDescriptionAttribute() schema.StringAttribute {
	return schema.StringAttribute{
		Optional:            true,
		MarkdownDescription: "Health check description",
	}
}

// getZoneAttribute returns the zone attribute definition.
func (r *HealthCheckResource) getZoneAttribute() schema.StringAttribute {
	return schema.StringAttribute{
		Optional:            true,
		MarkdownDescription: "Health check zone",
	}
}

// Helper functions for SDK mapping

func (r *HealthCheckResource) buildUpdateHealthCheckRequest(ctx context.Context, data *HealthCheckResourceModel) (*operations.UpdateHealthCheckBaseHealthCheck, diag.Diagnostics) {
	var diags diag.Diagnostics

	checkType := strings.ToUpper(data.Type.ValueString())

	var healthCheckType *operations.UpdateHealthCheckType
	switch checkType {
	case "HTTP":
		healthCheckType = vergecloud.Pointer(operations.UpdateHealthCheckTypeHTTP)
	case "HTTPS":
		healthCheckType = vergecloud.Pointer(operations.UpdateHealthCheckTypeHTTPS)
	case "TCP":
		healthCheckType = vergecloud.Pointer(operations.UpdateHealthCheckTypeTCP)
	default:
		diags.AddError(
			"Invalid Health Check Type",
			fmt.Sprintf(
				"Unsupported health check type: %s. Supported types: HTTP, HTTPS, TCP.", data.Type.ValueString(),
			),
		)
		return nil, diags
	}

	requestConfig, configDiags := r.buildUpdateRequestConfig(checkType, data)
	diags.Append(configDiags...)
	if diags.HasError() {
		return nil, diags
	}

	request := &operations.UpdateHealthCheckBaseHealthCheck{
		Name:          vergecloud.Pointer(data.Name.ValueString()),
		Type:          healthCheckType,
		Status:        vergecloud.Pointer(resolveBoolAttr(data.Enabled, true)),
		Description:   getStringPointer(strings.TrimSpace(data.Description.ValueString())),
		RequestConfig: requestConfig,
	}

	if origin := strings.TrimSpace(data.Address.ValueString()); origin != "" {
		request.Origin = vergecloud.Pointer(origin)
	}

	intervalMs := int64FromAttr(data.Interval, DefaultHealthCheckInterval) * 1000
	request.Interval = vergecloud.Pointer(intervalMs)

	retries := int64FromAttr(data.Retries, DefaultHealthCheckRetries)
	request.Retries = vergecloud.Pointer(retries)

	if zoneName, ok := normalizeZoneValue(data.Zone); ok {
		request.ZoneCritical = []operations.UpdateHealthCheckZoneCritical{
			{Name: vergecloud.Pointer(zoneName)},
		}
	}

	return request, diags
}

func (r *HealthCheckResource) buildUpdateRequestConfig(checkType string, data *HealthCheckResourceModel) (*operations.UpdateHealthCheckRequestConfig, diag.Diagnostics) {
	var diags diag.Diagnostics

	switch checkType {
	case "HTTP", "HTTPS":
		httpConfig, httpDiags := r.buildUpdateHTTPConfig(checkType, data)
		diags.Append(httpDiags...)
		if diags.HasError() {
			return nil, diags
		}

		config := operations.CreateUpdateHealthCheckRequestConfigUpdateHealthCheckHTTPConfig(*httpConfig)
		return &config, diags

	case "TCP":
		tcpConfig, tcpDiags := r.buildUpdateTCPConfig(data)
		diags.Append(tcpDiags...)
		if diags.HasError() {
			return nil, diags
		}

		config := operations.CreateUpdateHealthCheckRequestConfigUpdateHealthCheckTCPConfig(*tcpConfig)
		return &config, diags

	default:
		diags.AddError(
			"Invalid Health Check Type",
			fmt.Sprintf("Unsupported health check type for request config: %s", checkType),
		)
		return nil, diags
	}
}

func (r *HealthCheckResource) buildUpdateHTTPConfig(_ string, data *HealthCheckResourceModel) (*operations.UpdateHealthCheckHTTPConfig, diag.Diagnostics) {
	var diags diag.Diagnostics

	port := int64FromAttr(data.Port, DefaultHealthCheckPort)
	timeoutMs := int64FromAttr(data.Timeout, DefaultHealthCheckTimeout) * 1000
	path := normalizeHTTPPath(data.Path)

	config := &operations.UpdateHealthCheckHTTPConfig{
		Port:          port,
		Path:          path,
		Method:        operations.UpdateHealthCheckMethodGet,
		AllowInsecure: false,
		Headers:       map[string]string{},
		SentHeaders:   []operations.UpdateHealthCheckSentHeader{},
		ExpectedResponse: operations.UpdateHealthCheckExpectedResponse{
			Codes: []int64{200},
		},
		Timeout: timeoutMs,
	}

	return config, diags
}

func (r *HealthCheckResource) buildUpdateTCPConfig(data *HealthCheckResourceModel) (*operations.UpdateHealthCheckTCPConfig, diag.Diagnostics) {
	var diags diag.Diagnostics

	port := int64FromAttr(data.Port, DefaultHealthCheckPort)
	timeoutMs := int64FromAttr(data.Timeout, DefaultHealthCheckTimeout) * 1000

	config := &operations.UpdateHealthCheckTCPConfig{
		Port:    port,
		Timeout: timeoutMs,
	}

	return config, diags
}

func (r *HealthCheckResource) buildCreateHealthCheckRequest(ctx context.Context, data *HealthCheckResourceModel) (*operations.CreateNewHealthCheckBaseHealthCheck, diag.Diagnostics) {
	var diags diag.Diagnostics

	checkType := strings.ToUpper(data.Type.ValueString())

	var healthCheckType *operations.CreateNewHealthCheckType
	switch checkType {
	case "HTTP":
		healthCheckType = vergecloud.Pointer(operations.CreateNewHealthCheckTypeHTTP)
	case "HTTPS":
		healthCheckType = vergecloud.Pointer(operations.CreateNewHealthCheckTypeHTTPS)
	case "TCP":
		healthCheckType = vergecloud.Pointer(operations.CreateNewHealthCheckTypeTCP)
	default:
		diags.AddError(
			"Invalid Health Check Type",
			fmt.Sprintf(
				"Unsupported health check type: %s. Supported types: HTTP, HTTPS, TCP.", data.Type.ValueString(),
			),
		)
		return nil, diags
	}

	requestConfig, configDiags := r.buildRequestConfig(checkType, data)
	diags.Append(configDiags...)
	if diags.HasError() {
		return nil, diags
	}

	request := &operations.CreateNewHealthCheckBaseHealthCheck{
		Name:          vergecloud.Pointer(data.Name.ValueString()),
		Type:          healthCheckType,
		Status:        vergecloud.Pointer(resolveBoolAttr(data.Enabled, true)),
		Description:   getStringPointer(strings.TrimSpace(data.Description.ValueString())),
		RequestConfig: requestConfig,
	}

	if origin := strings.TrimSpace(data.Address.ValueString()); origin != "" {
		request.Origin = vergecloud.Pointer(origin)
	}

	intervalMs := int64FromAttr(data.Interval, DefaultHealthCheckInterval) * 1000
	request.Interval = vergecloud.Pointer(intervalMs)

	retries := int64FromAttr(data.Retries, DefaultHealthCheckRetries)
	request.Retries = vergecloud.Pointer(retries)

	if zoneName, ok := normalizeZoneValue(data.Zone); ok {
		request.ZoneCritical = []operations.CreateNewHealthCheckZoneCritical{
			{Name: vergecloud.Pointer(zoneName)},
		}
	}

	return request, diags
}

func (r *HealthCheckResource) buildRequestConfig(checkType string, data *HealthCheckResourceModel) (*operations.CreateNewHealthCheckRequestConfig, diag.Diagnostics) {
	var diags diag.Diagnostics

	switch checkType {
	case "HTTP", "HTTPS":
		httpConfig, httpDiags := r.buildHTTPConfig(checkType, data)
		diags.Append(httpDiags...)
		if diags.HasError() {
			return nil, diags
		}

		config := operations.CreateCreateNewHealthCheckRequestConfigCreateNewHealthCheckHTTPConfig(*httpConfig)
		return &config, diags

	case "TCP":
		tcpConfig, tcpDiags := r.buildTCPConfig(data)
		diags.Append(tcpDiags...)
		if diags.HasError() {
			return nil, diags
		}

		config := operations.CreateCreateNewHealthCheckRequestConfigCreateNewHealthCheckTCPConfig(*tcpConfig)
		return &config, diags

	default:
		diags.AddError(
			"Invalid Health Check Type",
			fmt.Sprintf("Unsupported health check type for request config: %s", checkType),
		)
		return nil, diags
	}
}

func (r *HealthCheckResource) buildHTTPConfig(_ string, data *HealthCheckResourceModel) (*operations.CreateNewHealthCheckHTTPConfig, diag.Diagnostics) {
	var diags diag.Diagnostics

	port := int64FromAttr(data.Port, DefaultHealthCheckPort)
	timeoutMs := int64FromAttr(data.Timeout, DefaultHealthCheckTimeout) * 1000
	path := normalizeHTTPPath(data.Path)

	config := &operations.CreateNewHealthCheckHTTPConfig{
		Port:          port,
		Path:          path,
		Method:        operations.CreateNewHealthCheckMethodGet,
		AllowInsecure: false,
		Headers:       map[string]string{},
		SentHeaders:   []operations.CreateNewHealthCheckSentHeader{},
		ExpectedResponse: operations.CreateNewHealthCheckExpectedResponse{
			Codes: []int64{200},
		},
		Timeout: timeoutMs,
	}

	return config, diags
}

func (r *HealthCheckResource) buildTCPConfig(data *HealthCheckResourceModel) (*operations.CreateNewHealthCheckTCPConfig, diag.Diagnostics) {
	var diags diag.Diagnostics

	port := int64FromAttr(data.Port, DefaultHealthCheckPort)
	timeoutMs := int64FromAttr(data.Timeout, DefaultHealthCheckTimeout) * 1000

	config := &operations.CreateNewHealthCheckTCPConfig{
		Port:    port,
		Timeout: timeoutMs,
	}

	return config, diags
}

func (r *HealthCheckResource) mapSDKHealthCheckToModel(ctx context.Context, sdkHealthCheck *components.HealthCheckResponse, data *HealthCheckResourceModel, diags *diag.Diagnostics) {
	if sdkHealthCheck == nil {
		return
	}

	if id := sdkHealthCheck.GetID(); id != nil && *id != "" {
		data.ID = types.StringValue(*id)
	}

	if name := sdkHealthCheck.GetName(); name != nil && *name != "" {
		data.Name = types.StringValue(*name)
	}

	if origin := sdkHealthCheck.GetOrigin(); origin != nil && *origin != "" {
		data.Address = types.StringValue(*origin)
	}

	if checkType := sdkHealthCheck.GetType(); checkType != nil && *checkType != "" {
		data.Type = types.StringValue(strings.ToLower(*checkType))
	}

	if status := sdkHealthCheck.GetStatus(); status != nil {
		data.Enabled = types.BoolPointerValue(status)
	}

	if description := sdkHealthCheck.GetDescription(); description != nil {
		data.Description = types.StringPointerValue(description)
	}

	if interval := sdkHealthCheck.GetInterval(); interval != nil && *interval > 0 {
		data.Interval = types.Int64Value(int64(*interval) / 1000)
	}

	if retries := sdkHealthCheck.GetRetries(); retries != nil {
		data.Retries = types.Int64Value(int64(*retries))
	}

	if config := sdkHealthCheck.GetRequestConfig(); len(config) > 0 {
		if port, ok := int64FromInterface(config["port"]); ok && port > 0 {
			data.Port = types.Int64Value(port)
		}

		if timeoutMs, ok := int64FromInterface(config["timeout"]); ok && timeoutMs > 0 {
			data.Timeout = types.Int64Value(timeoutMs / 1000)
		}

		if pathRaw, ok := config["path"]; ok {
			if path, ok := pathRaw.(string); ok && strings.TrimSpace(path) != "" {
				data.Path = types.StringValue(path)
			} else {
				data.Path = types.StringNull()
			}
		}
	}

	if zoneName := firstZoneName(
		sdkHealthCheck.GetZoneCritical(),
		sdkHealthCheck.GetZoneNonCritical(),
		sdkHealthCheck.GetZoneOff(),
		sdkHealthCheck.GetZoneQuietCritical(),
	); zoneName != "" {
		data.Zone = types.StringValue(zoneName)
	} else if data.Zone.IsNull() || data.Zone.IsUnknown() {
		data.Zone = types.StringNull()
	}

	ensureInt64Attribute(&data.Port, DefaultHealthCheckPort)
	ensureInt64Attribute(&data.Interval, DefaultHealthCheckInterval)
	ensureInt64Attribute(&data.Timeout, DefaultHealthCheckTimeout)
	ensureInt64Attribute(&data.Retries, DefaultHealthCheckRetries)
}

func resolveBoolAttr(value types.Bool, fallback bool) bool {
	if value.IsNull() || value.IsUnknown() {
		return fallback
	}

	return value.ValueBool()
}

func int64FromAttr(value types.Int64, fallback int64) int64 {
	if value.IsNull() || value.IsUnknown() {
		return fallback
	}

	return value.ValueInt64()
}

func normalizeHTTPPath(value types.String) string {
	if value.IsNull() || value.IsUnknown() {
		return "/"
	}

	path := strings.TrimSpace(value.ValueString())
	if path == "" {
		return "/"
	}

	if !strings.HasPrefix(path, "/") {
		return "/" + path
	}

	return path
}

func normalizeZoneValue(value types.String) (string, bool) {
	if value.IsNull() || value.IsUnknown() {
		return "", false
	}

	zone := strings.TrimSpace(value.ValueString())
	if zone == "" {
		return "", false
	}

	return zone, true
}

func int64FromInterface(value any) (int64, bool) {
	switch v := value.(type) {
	case int:
		return int64(v), true
	case int8:
		return int64(v), true
	case int16:
		return int64(v), true
	case int32:
		return int64(v), true
	case int64:
		return v, true
	case uint:
		return int64(v), true
	case uint16:
		return int64(v), true
	case uint32:
		return int64(v), true
	case uint64:
		return int64(v), true
	case float32:
		return int64(v), true
	case float64:
		return int64(v), true
	case string:
		if v == "" {
			return 0, false
		}
		parsed, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return 0, false
		}
		return parsed, true
	default:
		return 0, false
	}
}

func firstZoneName(groups ...[]components.HealthZone) string {
	for _, group := range groups {
		for _, zone := range group {
			if name := zone.GetName(); name != nil && *name != "" {
				return *name
			}
			if id := zone.GetID(); id != nil && *id != "" {
				return *id
			}
		}
	}

	return ""
}

func ensureInt64Attribute(value *types.Int64, fallback int64) {
	if value == nil {
		return
	}

	if value.IsNull() || value.IsUnknown() {
		*value = types.Int64Value(fallback)
		return
	}

	if current := value.ValueInt64(); current == 0 {
		*value = types.Int64Value(fallback)
	}
}

// Helper function to get string pointer
func getStringPointer(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// isHealthCheckNotFound checks if the error indicates a not found condition
func isHealthCheckNotFound(err error) bool {
	var apiErr *apierrors.ErrorModel
	if errors.As(err, &apiErr) {
		if apiErr.Status != nil && *apiErr.Status == 404 {
			return true
		}
	}

	return IsNotFoundError(err)
}
