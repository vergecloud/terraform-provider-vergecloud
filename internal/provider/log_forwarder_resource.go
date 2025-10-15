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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	vergecloud "github.com/vergecloud/vergecloud-go"
	"github.com/vergecloud/vergecloud-go/models/apierrors"
	"github.com/vergecloud/vergecloud-go/models/components"
	"github.com/vergecloud/vergecloud-go/models/operations"
)

const defaultLogForwarderCategory = "access"

var (
	_ resource.Resource                = &LogForwarderResource{}
	_ resource.ResourceWithImportState = &LogForwarderResource{}
)

func NewLogForwarderResource() resource.Resource {
	return &LogForwarderResource{}
}

type LogForwarderResource struct {
	client *vergecloud.VergeCloud
}

type LogForwarderResourceModel struct {
	Config      types.Map    `tfsdk:"config"`
	ID          types.String `tfsdk:"id"`
	DomainName  types.String `tfsdk:"domain_name"`
	Name        types.String `tfsdk:"name"`
	Type        types.String `tfsdk:"type"`
	Destination types.String `tfsdk:"destination"`
	Description types.String `tfsdk:"description"`
	Enabled     types.Bool   `tfsdk:"enabled"`
}

func (r *LogForwarderResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_log_forwarder"
}

func (r *LogForwarderResource) Schema(
	_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Log forwarder resource for VergeCloud CDN",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Log forwarder identifier",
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
				MarkdownDescription: "Log forwarder name",
			},
			"type": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Log forwarder connection type (for example `syslog` or `s3`).",
			},
			"enabled": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: "Whether the log forwarder is enabled",
			},
			"destination": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Log destination (for example `host:port` for syslog or `s3://bucket/path`).",
			},
			"config": schema.MapAttribute{
				ElementType:         types.StringType,
				Optional:            true,
				MarkdownDescription: "Log forwarder configuration parameters.",
			},
			"description": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Log forwarder description",
			},
		},
	}
}

func (r *LogForwarderResource) Configure(_ context.Context, req resource.ConfigureRequest,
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

func (r *LogForwarderResource) Create(
	ctx context.Context,
	req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var plan LogForwarderResourceModel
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

	configMap, configDiags := lfExtractStringMap(ctx, plan.Config)
	resp.Diagnostics.Append(configDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	buildResult, buildDiags := buildLogForwarderPayload(
		plan.Type.ValueString(),
		plan.Destination.ValueString(),
		configMap,
	)
	resp.Diagnostics.Append(buildDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	plan.Type = types.StringValue(buildResult.canonicalType)
	plan.Destination = types.StringValue(buildResult.destination)

	configValue, configValueDiags := types.MapValueFrom(
		ctx,
		types.StringType,
		buildResult.normalizedConfig,
	)
	resp.Diagnostics.Append(configValueDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	plan.Config = configValue

	if plan.Description.IsNull() {
		plan.Description = types.StringValue("")
	}

	request := operations.CreateNewLogForwarderLogForwarderSchema{
		Name:           plan.Name.ValueString(),
		Description:    plan.Description.ValueString(),
		ConnectionType: buildResult.createConnType,
		Settings:       buildResult.createSettings,
		Status:         plan.Enabled.ValueBool(),
		Type:           buildResult.createCategory,
	}

	if buildResult.dataFormatExpr != "" {
		request.DataFormatExpr = vergecloud.Pointer(buildResult.dataFormatExpr)
	}

	apiResp, err := r.client.LogForwarders.Create(
		ctx,
		plan.DomainName.ValueString(),
		request,
	)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to create log forwarder: %v", err),
		)
		return
	}

	if apiResp == nil || apiResp.HumaResponseLogForwarderGenericBody == nil {
		resp.Diagnostics.AddError(
			"Client Error",
			"Unable to create log forwarder: empty response payload.",
		)
		return
	}

	resourceData := apiResp.HumaResponseLogForwarderGenericBody.GetData()
	r.mapLogForwarderGenericToModel(ctx, &resourceData, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *LogForwarderResource) Read(
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var state LogForwarderResourceModel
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
		resp.State.RemoveResource(ctx)
		return
	}

	apiResp, err := r.client.LogForwarders.GetDetails(
		ctx,
		state.DomainName.ValueString(),
		state.ID.ValueString(),
	)
	if err != nil {
		if isLogForwarderNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read log forwarder: %v", err),
		)
		return
	}

	if apiResp == nil || apiResp.HumaResponseLogForwarderGenericBody == nil {
		resp.Diagnostics.AddError(
			"Client Error",
			"Unable to read log forwarder: empty response payload.",
		)
		return
	}

	resourceData := apiResp.HumaResponseLogForwarderGenericBody.GetData()
	r.mapLogForwarderGenericToModel(ctx, &resourceData, &state, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *LogForwarderResource) Update(
	ctx context.Context,
	req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var plan LogForwarderResourceModel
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

	configMap, configDiags := lfExtractStringMap(ctx, plan.Config)
	resp.Diagnostics.Append(configDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	buildResult, buildDiags := buildLogForwarderPayload(
		plan.Type.ValueString(),
		plan.Destination.ValueString(),
		configMap,
	)
	resp.Diagnostics.Append(buildDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	plan.Type = types.StringValue(buildResult.canonicalType)
	plan.Destination = types.StringValue(buildResult.destination)

	configValue, configValueDiags := types.MapValueFrom(
		ctx,
		types.StringType,
		buildResult.normalizedConfig,
	)
	resp.Diagnostics.Append(configValueDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	plan.Config = configValue

	if plan.Description.IsNull() {
		plan.Description = types.StringValue("")
	}

	request := operations.UpdateLogForwarderLogForwarderSchema{
		Name:           plan.Name.ValueString(),
		Description:    plan.Description.ValueString(),
		ConnectionType: buildResult.updateConnType,
		Settings:       buildResult.updateSettings,
		Status:         plan.Enabled.ValueBool(),
		Type:           buildResult.updateCategory,
	}

	if buildResult.dataFormatExpr != "" {
		request.DataFormatExpr = vergecloud.Pointer(buildResult.dataFormatExpr)
	}

	apiResp, err := r.client.LogForwarders.Update(
		ctx,
		plan.DomainName.ValueString(),
		plan.ID.ValueString(),
		request,
	)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to update log forwarder: %v", err),
		)
		return
	}

	if apiResp == nil || apiResp.HumaResponseLogForwarderGenericBody == nil {
		resp.Diagnostics.AddError(
			"Client Error",
			"Unable to update log forwarder: empty response payload.",
		)
		return
	}

	resourceData := apiResp.HumaResponseLogForwarderGenericBody.GetData()
	r.mapLogForwarderGenericToModel(ctx, &resourceData, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *LogForwarderResource) Delete(
	ctx context.Context,
	req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var state LogForwarderResourceModel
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

	_, err := r.client.LogForwarders.Delete(
		ctx,
		state.DomainName.ValueString(),
		state.ID.ValueString(),
	)
	if err != nil && !isLogForwarderNotFound(err) {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to delete log forwarder: %v", err),
		)
	}
}

func (r *LogForwarderResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	parts := strings.Split(req.ID, ":")
	if len(parts) != ImportIDPartsCount {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			"Import ID must be in the format: domain_name:log_forwarder_id",
		)

		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}

type logForwarderBuildResult struct {
	createConnType   operations.CreateNewLogForwarderConnectionType
	updateConnType   operations.UpdateLogForwarderConnectionType
	createSettings   operations.CreateNewLogForwarderLogForwarderSetting
	updateSettings   operations.UpdateLogForwarderLogForwarderSetting
	createCategory   operations.CreateNewLogForwarderType
	updateCategory   operations.UpdateLogForwarderType
	normalizedConfig map[string]string
	destination      string
	canonicalType    string
	dataFormatExpr   string
}

func buildLogForwarderPayload(
	inputType, destination string,
	config map[string]string,
) (logForwarderBuildResult, diag.Diagnostics) {
	var diags diag.Diagnostics

	canonicalType := strings.ToLower(strings.TrimSpace(inputType))
	if canonicalType == "" {
		diags.AddError("Missing Log Forwarder Type", "The `type` attribute must be provided.")
		return logForwarderBuildResult{}, diags
	}

	normalized := cloneStringMap(config)

	builder := logForwarderBuildResult{
		normalizedConfig: normalized,
		canonicalType:    canonicalType,
	}

	var (
		settingsCreate operations.CreateNewLogForwarderLogForwarderSetting
		settingsUpdate operations.UpdateLogForwarderLogForwarderSetting
		connCreate     operations.CreateNewLogForwarderConnectionType
		connUpdate     operations.UpdateLogForwarderConnectionType
		newDestination string
		settingsDiags  diag.Diagnostics
	)

	switch canonicalType {
	case "syslog":
		settingsCreate, settingsUpdate, connCreate, connUpdate, newDestination, settingsDiags = buildSyslogSettings(
			destination,
			normalized,
		)
	case "s3":
		settingsCreate, settingsUpdate, connCreate, connUpdate, newDestination, settingsDiags = buildS3Settings(
			destination,
			normalized,
		)
	default:
		diags.AddError(
			"Unsupported Log Forwarder Type",
			fmt.Sprintf(
				"Log forwarder type %q is not supported by the VergeCloud SDK. Supported types are: syslog, s3.",
				canonicalType,
			),
		)
		return logForwarderBuildResult{}, diags
	}

	if settingsDiags.HasError() {
		return logForwarderBuildResult{}, settingsDiags
	}
	diags.Append(settingsDiags...)

	builder.createSettings = settingsCreate
	builder.updateSettings = settingsUpdate
	builder.createConnType = connCreate
	builder.updateConnType = connUpdate
	builder.destination = newDestination

	categoryString := determineLogCategory(normalized)
	createCategory, ok := createCategoryFromString(categoryString)
	if !ok {
		diags.AddError(
			"Invalid Log Category",
			fmt.Sprintf(
				"Unsupported log category %q. Supported values are access, waf, dns, error, event.",
				categoryString,
			),
		)
		return logForwarderBuildResult{}, diags
	}
	updateCategory := updateCategoryFromString(categoryString)

	builder.createCategory = createCategory
	builder.updateCategory = updateCategory

	if expr, ok := lookupConfigValue(normalized, "data_format_expr"); ok {
		builder.dataFormatExpr = expr
	}

	return builder, diags
}

func buildSyslogSettings(
	destination string,
	config map[string]string,
) (operations.CreateNewLogForwarderLogForwarderSetting, operations.UpdateLogForwarderLogForwarderSetting, operations.CreateNewLogForwarderConnectionType, operations.UpdateLogForwarderConnectionType, string, diag.Diagnostics) {
	var diags diag.Diagnostics

	host := firstNonEmpty(config["host"], config["address"])
	var portStr string
	if p, ok := lookupConfigValue(config, "port"); ok {
		portStr = p
	}

	destHost, destPort, destErr := parseSyslogDestination(destination)
	if destErr != nil {
		diags.AddError("Invalid Destination", destErr.Error())
		return operations.CreateNewLogForwarderLogForwarderSetting{}, operations.UpdateLogForwarderLogForwarderSetting{}, "", "", "", diags
	}

	if host == "" {
		host = destHost
	}

	var port int64
	if portStr != "" {
		parsedPort, err := strconv.ParseInt(portStr, 10, 64)
		if err != nil {
			diags.AddError(
				"Invalid Port",
				fmt.Sprintf("Unable to parse syslog port %q: %v", portStr, err),
			)
			return operations.CreateNewLogForwarderLogForwarderSetting{}, operations.UpdateLogForwarderLogForwarderSetting{}, "", "", "", diags
		}
		port = parsedPort
	} else if destPort != 0 {
		port = destPort
	} else {
		port = 514
	}

	if host == "" {
		diags.AddError("Missing Host", "Syslog log forwarders require a destination host.")
		return operations.CreateNewLogForwarderLogForwarderSetting{}, operations.UpdateLogForwarderLogForwarderSetting{}, "", "", "", diags
	}

	config["host"] = host
	config["port"] = strconv.FormatInt(port, 10)

	tlsValue, hasTLS := lookupConfigValue(config, "tls")
	if !hasTLS {
		if v, ok := lookupConfigValue(config, "use_tls"); ok {
			tlsValue = v
		}
	}

	var tlsPointer *bool
	if tlsValue != "" {
		parsed, err := lfParseBool(tlsValue)
		if err != nil {
			diags.AddError("Invalid TLS Value", err.Error())
			return operations.CreateNewLogForwarderLogForwarderSetting{}, operations.UpdateLogForwarderLogForwarderSetting{}, "", "", "", diags
		}
		value := parsed
		tlsPointer = &value
		config["tls"] = strconv.FormatBool(parsed)
	}

	logTypeValue, hasLogType := lookupConfigValue(config, "logtype")
	if !hasLogType {
		if v, ok := lookupConfigValue(config, "mode"); ok {
			logTypeValue = v
		}
	}
	var createLogType *operations.CreateNewLogForwarderLogtype
	var updateLogType *operations.UpdateLogForwarderLogtype
	if logTypeValue != "" {
		enumValue, enumErr := syslogLogTypeFromString(logTypeValue)
		if enumErr != nil {
			diags.AddError("Invalid Syslog Log Type", enumErr.Error())
			return operations.CreateNewLogForwarderLogForwarderSetting{}, operations.UpdateLogForwarderLogForwarderSetting{}, "", "", "", diags
		}
		createLogType = enumValue.create
		updateLogType = enumValue.update
		config["logtype"] = enumValue.canonical
	}

	sampleRateValue, _ := lookupConfigValue(config, "sample_rate")
	var sampleRatePointer *int64
	if sampleRateValue != "" {
		val, err := strconv.ParseInt(sampleRateValue, 10, 64)
		if err != nil {
			diags.AddError(
				"Invalid Sample Rate",
				fmt.Sprintf("Unable to parse sample rate %q: %v", sampleRateValue, err),
			)
			return operations.CreateNewLogForwarderLogForwarderSetting{}, operations.UpdateLogForwarderLogForwarderSetting{}, "", "", "", diags
		}
		config["sample_rate"] = strconv.FormatInt(val, 10)
		sampleRatePointer = vergecloud.Int64(val)
	}

	retryTimeValue, _ := lookupConfigValue(config, "retry_time")
	var retryTimePointer *int64
	if retryTimeValue != "" {
		val, err := strconv.ParseInt(retryTimeValue, 10, 64)
		if err != nil {
			diags.AddError(
				"Invalid Retry Time",
				fmt.Sprintf("Unable to parse retry_time %q: %v", retryTimeValue, err),
			)
			return operations.CreateNewLogForwarderLogForwarderSetting{}, operations.UpdateLogForwarderLogForwarderSetting{}, "", "", "", diags
		}
		config["retry_time"] = strconv.FormatInt(val, 10)
		retryTimePointer = vergecloud.Int64(val)
	}

	certValue, _ := lookupConfigValue(config, "cert")

	createPayload := operations.CreateNewLogForwarderLogForwarderSyslogConnectionType{
		Host: vergecloud.Pointer(host),
		Port: vergecloud.Int64(port),
	}
	updatePayload := operations.UpdateLogForwarderLogForwarderSyslogConnectionType{
		Host: vergecloud.Pointer(host),
		Port: vergecloud.Int64(port),
	}

	if tlsPointer != nil {
		createPayload.TLS = tlsPointer
		updatePayload.TLS = tlsPointer
	}
	if createLogType != nil && updateLogType != nil {
		createPayload.Logtype = createLogType
		updatePayload.Logtype = updateLogType
	}
	if sampleRatePointer != nil {
		createPayload.SampleRate = sampleRatePointer
		updatePayload.SampleRate = sampleRatePointer
	}
	if retryTimePointer != nil {
		createPayload.RetryTime = retryTimePointer
		updatePayload.RetryTime = retryTimePointer
	}
	if certValue != "" {
		createPayload.Cert = vergecloud.Pointer(certValue)
		updatePayload.Cert = vergecloud.Pointer(certValue)
	}

	return operations.CreateCreateNewLogForwarderLogForwarderSettingCreateNewLogForwarderLogForwarderSyslogConnectionType(
			createPayload,
		),
		operations.CreateUpdateLogForwarderLogForwarderSettingUpdateLogForwarderLogForwarderSyslogConnectionType(
			updatePayload,
		),
		operations.CreateNewLogForwarderConnectionTypeSyslog,
		operations.UpdateLogForwarderConnectionTypeSyslog,
		fmt.Sprintf(
			"%s:%d",
			host,
			port,
		),
		diags
}

func buildS3Settings(
	destination string,
	config map[string]string,
) (operations.CreateNewLogForwarderLogForwarderSetting, operations.UpdateLogForwarderLogForwarderSetting, operations.CreateNewLogForwarderConnectionType, operations.UpdateLogForwarderConnectionType, string, diag.Diagnostics) {
	var diags diag.Diagnostics

	bucketName, prefix := parseS3Destination(destination)
	if cfgBucket, ok := lookupConfigValue(config, "bucket_name"); ok && cfgBucket != "" {
		bucketName = cfgBucket
	}
	if cfgBucket, ok := lookupConfigValue(config, "bucket"); ok && cfgBucket != "" {
		bucketName = cfgBucket
	}
	if bucketName == "" {
		diags.AddError(
			"Missing Bucket Name",
			"S3 log forwarders require a bucket name provided either via `destination` or `config.bucket_name`.",
		)
		return operations.CreateNewLogForwarderLogForwarderSetting{}, operations.UpdateLogForwarderLogForwarderSetting{}, "", "", "", diags
	}
	config["bucket_name"] = bucketName

	if prefix != "" {
		config["prefix"] = prefix
	}

	accessKey, _ := lookupConfigValue(config, "access_key")
	if accessKey == "" {
		if value, ok := lookupConfigValue(config, "access_key_id"); ok {
			accessKey = value
		}
	}
	if accessKey != "" {
		config["access_key"] = accessKey
	}

	secretKey, _ := lookupConfigValue(config, "secret_key")
	if secretKey == "" {
		if value, ok := lookupConfigValue(config, "secret_access_key"); ok {
			secretKey = value
		}
	}
	if secretKey != "" {
		config["secret_key"] = secretKey
	}

	s3Endpoint, _ := lookupConfigValue(config, "s3_endpoint")
	if s3Endpoint == "" {
		if value, ok := lookupConfigValue(config, "endpoint"); ok {
			s3Endpoint = value
		}
	}
	if s3Endpoint != "" {
		config["s3_endpoint"] = s3Endpoint
	}

	var flushIntervalPointer *int64
	if value, ok := lookupConfigValue(config, "flush_interval"); ok && value != "" {
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			diags.AddError(
				"Invalid Flush Interval",
				fmt.Sprintf("Unable to parse flush_interval %q: %v", value, err),
			)
			return operations.CreateNewLogForwarderLogForwarderSetting{}, operations.UpdateLogForwarderLogForwarderSetting{}, "", "", "", diags
		}
		config["flush_interval"] = strconv.FormatInt(parsed, 10)
		flushIntervalPointer = vergecloud.Int64(parsed)
	}

	var objectSizePointer *int64
	if value, ok := lookupConfigValue(config, "object_size"); ok && value != "" {
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			diags.AddError(
				"Invalid Object Size",
				fmt.Sprintf("Unable to parse object_size %q: %v", value, err),
			)
			return operations.CreateNewLogForwarderLogForwarderSetting{}, operations.UpdateLogForwarderLogForwarderSetting{}, "", "", "", diags
		}
		config["object_size"] = strconv.FormatInt(parsed, 10)
		objectSizePointer = vergecloud.Int64(parsed)
	}

	var sampleRatePointer *int64
	if value, ok := lookupConfigValue(config, "sample_rate"); ok && value != "" {
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			diags.AddError(
				"Invalid Sample Rate",
				fmt.Sprintf("Unable to parse sample_rate %q: %v", value, err),
			)
			return operations.CreateNewLogForwarderLogForwarderSetting{}, operations.UpdateLogForwarderLogForwarderSetting{}, "", "", "", diags
		}
		config["sample_rate"] = strconv.FormatInt(parsed, 10)
		sampleRatePointer = vergecloud.Int64(parsed)
	}

	createPayload := operations.CreateNewLogForwarderLogForwarderS3ConnectionType{
		BucketName: vergecloud.Pointer(bucketName),
	}
	updatePayload := operations.UpdateLogForwarderLogForwarderS3ConnectionType{
		BucketName: vergecloud.Pointer(bucketName),
	}

	if accessKey != "" {
		createPayload.AccessKey = vergecloud.Pointer(accessKey)
		updatePayload.AccessKey = vergecloud.Pointer(accessKey)
	}
	if secretKey != "" {
		createPayload.SecretKey = vergecloud.Pointer(secretKey)
		updatePayload.SecretKey = vergecloud.Pointer(secretKey)
	}
	if s3Endpoint != "" {
		createPayload.S3Endpoint = vergecloud.Pointer(s3Endpoint)
		updatePayload.S3Endpoint = vergecloud.Pointer(s3Endpoint)
	}
	if flushIntervalPointer != nil {
		createPayload.FlushInterval = flushIntervalPointer
		updatePayload.FlushInterval = flushIntervalPointer
	}
	if objectSizePointer != nil {
		createPayload.ObjectSize = objectSizePointer
		updatePayload.ObjectSize = objectSizePointer
	}
	if sampleRatePointer != nil {
		createPayload.SampleRate = sampleRatePointer
		updatePayload.SampleRate = sampleRatePointer
	}

	providerRaw, _ := lookupConfigValue(config, "provider")
	if providerRaw == "" {
		if value, ok := lookupConfigValue(config, "connection_type"); ok {
			providerRaw = value
		}
	}
	provider := strings.ToLower(strings.TrimSpace(providerRaw))
	switch provider {
	case "custom", "custom_s3":
		config["provider"] = "custom_s3"
		return operations.CreateCreateNewLogForwarderLogForwarderSettingCreateNewLogForwarderLogForwarderS3ConnectionType(
				createPayload,
			),
			operations.CreateUpdateLogForwarderLogForwarderSettingUpdateLogForwarderLogForwarderS3ConnectionType(
				updatePayload,
			),
			operations.CreateNewLogForwarderConnectionTypeCustomS3,
			operations.UpdateLogForwarderConnectionTypeCustomS3,
			buildS3Destination(
				bucketName,
				prefix,
			),
			diags
	case "alibaba", "aliyun", "alibaba_s3":
		config["provider"] = "alibaba_s3"
		return operations.CreateCreateNewLogForwarderLogForwarderSettingCreateNewLogForwarderLogForwarderS3ConnectionType(
				createPayload,
			),
			operations.CreateUpdateLogForwarderLogForwarderSettingUpdateLogForwarderLogForwarderS3ConnectionType(
				updatePayload,
			),
			operations.CreateNewLogForwarderConnectionTypeAlibabaS3,
			operations.UpdateLogForwarderConnectionTypeAlibabaS3,
			buildS3Destination(
				bucketName,
				prefix,
			),
			diags
	default:
		config["provider"] = "amazon_s3"
		return operations.CreateCreateNewLogForwarderLogForwarderSettingCreateNewLogForwarderLogForwarderS3ConnectionType(
				createPayload,
			),
			operations.CreateUpdateLogForwarderLogForwarderSettingUpdateLogForwarderLogForwarderS3ConnectionType(
				updatePayload,
			),
			operations.CreateNewLogForwarderConnectionTypeAmazonS3,
			operations.UpdateLogForwarderConnectionTypeAmazonS3,
			buildS3Destination(
				bucketName,
				prefix,
			),
			diags
	}
}

func (r *LogForwarderResource) mapLogForwarderGenericToModel(
	ctx context.Context,
	data *components.LogForwarderGeneric,
	state *LogForwarderResourceModel,
	diagnostics *diag.Diagnostics,
) {
	if data == nil {
		return
	}

	if id := data.GetID(); id != nil {
		state.ID = types.StringValue(*id)
	}
	if name := data.GetName(); name != nil {
		state.Name = types.StringValue(*name)
	}
	if status := data.GetStatus(); status != nil {
		state.Enabled = types.BoolValue(*status)
	}
	if desc := data.GetDescription(); desc != nil {
		state.Description = types.StringValue(*desc)
	} else {
		state.Description = types.StringNull()
	}

	connectionType := ""
	if ct := data.GetConnectionType(); ct != nil {
		connectionType = strings.ToLower(*ct)
	}
	if connectionType == "" {
		if t := data.GetType(); t != nil {
			connectionType = strings.ToLower(*t)
		}
	}
	state.Type = types.StringValue(canonicalConnectionType(connectionType))

	settings := data.GetSettings()
	configMap := stringifySettings(settings)
	if expr := data.GetDataFormatExpr(); expr != nil && *expr != "" {
		configMap["data_format_expr"] = *expr
	}

	if len(configMap) > 0 {
		value, mapDiags := types.MapValueFrom(ctx, types.StringType, configMap)
		diagnostics.Append(mapDiags...)
		if !mapDiags.HasError() {
			state.Config = value
		}
	} else {
		state.Config = types.MapNull(types.StringType)
	}

	state.Destination = types.StringValue(deriveDestination(connectionType, settings))
}

func lfExtractStringMap(
	ctx context.Context,
	value types.Map,
) (map[string]string, diag.Diagnostics) {
	if value.IsNull() || value.IsUnknown() {
		return map[string]string{}, nil
	}

	result := make(map[string]string)
	diags := value.ElementsAs(ctx, &result, false)
	return result, diags
}

func determineLogCategory(config map[string]string) string {
	if category, ok := lookupConfigValue(config, "log_category"); ok && category != "" {
		config["log_category"] = strings.ToLower(category)
		return strings.ToLower(category)
	}
	if category, ok := lookupConfigValue(config, "category"); ok && category != "" {
		config["category"] = strings.ToLower(category)
		return strings.ToLower(category)
	}
	return defaultLogForwarderCategory
}

func createCategoryFromString(value string) (operations.CreateNewLogForwarderType, bool) {
	switch strings.ToLower(value) {
	case "access", "":
		return operations.CreateNewLogForwarderTypeAccess, true
	case "waf":
		return operations.CreateNewLogForwarderTypeWaf, true
	case "dns":
		return operations.CreateNewLogForwarderTypeDNS, true
	case "error":
		return operations.CreateNewLogForwarderTypeError, true
	case "event":
		return operations.CreateNewLogForwarderTypeEvent, true
	default:
		return operations.CreateNewLogForwarderType(""), false
	}
}

func updateCategoryFromString(value string) operations.UpdateLogForwarderType {
	switch strings.ToLower(value) {
	case "access", "":
		return operations.UpdateLogForwarderTypeAccess
	case "waf":
		return operations.UpdateLogForwarderTypeWaf
	case "dns":
		return operations.UpdateLogForwarderTypeDNS
	case "error":
		return operations.UpdateLogForwarderTypeError
	case "event":
		return operations.UpdateLogForwarderTypeEvent
	default:
		return operations.UpdateLogForwarderTypeAccess
	}
}

type syslogLogType struct {
	create    *operations.CreateNewLogForwarderLogtype
	update    *operations.UpdateLogForwarderLogtype
	canonical string
}

func syslogLogTypeFromString(value string) (syslogLogType, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "tcp", "syslogtcp":
		createEnum := operations.CreateNewLogForwarderLogtypeSyslogtcp
		updateEnum := operations.UpdateLogForwarderLogtypeSyslogtcp
		return syslogLogType{
			create:    &createEnum,
			update:    &updateEnum,
			canonical: "syslogtcp",
		}, nil
	case "udp", "syslogudp":
		createEnum := operations.CreateNewLogForwarderLogtypeSyslogudp
		updateEnum := operations.UpdateLogForwarderLogtypeSyslogudp
		return syslogLogType{
			create:    &createEnum,
			update:    &updateEnum,
			canonical: "syslogudp",
		}, nil
	default:
		return syslogLogType{}, fmt.Errorf(
			"unsupported syslog logtype %q. Supported values are syslogtcp and syslogudp",
			value,
		)
	}
}

func parseSyslogDestination(destination string) (string, int64, error) {
	value := strings.TrimSpace(destination)
	if value == "" {
		return "", 0, nil
	}

	if strings.Contains(value, "://") {
		value = strings.SplitN(value, "://", 2)[1]
	}

	if strings.Contains(value, "@") {
		value = strings.SplitN(value, "@", 2)[1]
	}

	host, portStr, err := net.SplitHostPort(value)
	if err != nil {
		// No port provided; treat as host only
		return value, 0, nil
	}

	if portStr == "" {
		return host, 0, nil
	}

	port, err := strconv.ParseInt(portStr, 10, 64)
	if err != nil {
		return "", 0, fmt.Errorf("unable to parse syslog destination port %q: %w", portStr, err)
	}

	return host, port, nil
}

func parseS3Destination(destination string) (bucket string, prefix string) {
	value := strings.TrimSpace(destination)
	if value == "" {
		return "", ""
	}

	if strings.Contains(value, "://") {
		value = strings.SplitN(value, "://", 2)[1]
	}

	value = strings.TrimLeft(value, "/")
	if value == "" {
		return "", ""
	}

	parts := strings.SplitN(value, "/", 2)
	if len(parts) == 1 {
		return parts[0], ""
	}
	return parts[0], parts[1]
}

func buildS3Destination(bucket, prefix string) string {
	if prefix == "" {
		return fmt.Sprintf("s3://%s", bucket)
	}
	return fmt.Sprintf("s3://%s/%s", bucket, strings.TrimLeft(prefix, "/"))
}

func canonicalConnectionType(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "amazon_s3", "alibaba_s3", "custom_s3":
		return "s3"
	case "syslog":
		return "syslog"
	default:
		return strings.ToLower(strings.TrimSpace(value))
	}
}

func deriveDestination(connectionType string, settings map[string]any) string {
	switch strings.ToLower(connectionType) {
	case "syslog":
		host := fmt.Sprintf("%v", settings["host"])
		port := fmt.Sprintf("%v", settings["port"])
		if host == "" || host == "<nil>" {
			return ""
		}
		if port == "" || port == "<nil>" {
			return host
		}
		return fmt.Sprintf("%s:%s", host, port)
	case "amazon_s3", "alibaba_s3", "custom_s3", "s3":
		bucket := fmt.Sprintf("%v", settings["bucket_name"])
		if bucket == "" || bucket == "<nil>" {
			return ""
		}
		prefix := fmt.Sprintf("%v", settings["prefix"])
		if prefix != "" && prefix != "<nil>" {
			return fmt.Sprintf("s3://%s/%s", bucket, strings.TrimLeft(prefix, "/"))
		}
		return fmt.Sprintf("s3://%s", bucket)
	default:
		return ""
	}
}

func stringifySettings(settings map[string]any) map[string]string {
	if len(settings) == 0 {
		return map[string]string{}
	}

	result := make(map[string]string, len(settings))
	for key, value := range settings {
		switch v := value.(type) {
		case nil:
			continue
		case string:
			result[key] = v
		case fmt.Stringer:
			result[key] = v.String()
		case bool:
			result[key] = strconv.FormatBool(v)
		case int:
			result[key] = strconv.Itoa(v)
		case int64:
			result[key] = strconv.FormatInt(v, 10)
		case float64:
			// API often returns numbers as float64
			if v == float64(int64(v)) {
				result[key] = strconv.FormatInt(int64(v), 10)
			} else {
				result[key] = fmt.Sprintf("%f", v)
			}
		case []any:
			items := make([]string, 0, len(v))
			for _, item := range v {
				items = append(items, fmt.Sprintf("%v", item))
			}
			result[key] = strings.Join(items, ",")
		default:
			result[key] = fmt.Sprintf("%v", v)
		}
	}
	return result
}

func cloneStringMap(in map[string]string) map[string]string {
	if len(in) == 0 {
		return map[string]string{}
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func lookupConfigValue(config map[string]string, key string) (string, bool) {
	value, ok := config[key]
	if ok {
		return value, true
	}
	return "", false
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func lfParseBool(value string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "true", "1", "yes", "y", "on":
		return true, nil
	case "false", "0", "no", "n", "off":
		return false, nil
	default:
		return false, fmt.Errorf("unable to parse boolean value %q", value)
	}
}

func isLogForwarderNotFound(err error) bool {
	var apiErr *apierrors.ErrorModel
	if errors.As(err, &apiErr) {
		if apiErr.Status != nil && *apiErr.Status == 404 {
			return true
		}
	}
	return IsNotFoundError(err)
}
