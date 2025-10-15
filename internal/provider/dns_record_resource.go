package provider

import (
	"context"
	"errors"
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
	"github.com/vergecloud/vergecloud-go"
	"github.com/vergecloud/vergecloud-go/models/apierrors"
	"github.com/vergecloud/vergecloud-go/models/components"
	"github.com/vergecloud/vergecloud-go/models/operations"
)

var (
	_ resource.Resource                = &DNSRecordResource{}
	_ resource.ResourceWithImportState = &DNSRecordResource{}
)

func NewDNSRecordResource() resource.Resource {
	return &DNSRecordResource{}
}

type DNSRecordResource struct {
	client *vergecloud.VergeCloud
}

type DNSRecordResourceModel struct {
	ID         types.String `tfsdk:"id"`
	DomainName types.String `tfsdk:"domain_name"`
	Name       types.String `tfsdk:"name"`
	Type       types.String `tfsdk:"type"`
	Content    types.String `tfsdk:"content"`
	TTL        types.Int64  `tfsdk:"ttl"`
	Priority   types.Int64  `tfsdk:"priority"`
	Proxied    types.Bool   `tfsdk:"proxied"`
}

func (r *DNSRecordResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_dns_record"
}

func (r *DNSRecordResource) Schema(
	_ context.Context,
	_ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages VergeCloud DNS records.",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "DNS record identifier.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"domain_name": schema.StringAttribute{
				MarkdownDescription: "Domain name the record belongs to.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "DNS record name.",
				Required:            true,
			},
			"type": schema.StringAttribute{
				MarkdownDescription: "DNS record type (A, AAAA, CNAME, MX, TXT).",
				Required:            true,
			},
			"content": schema.StringAttribute{
				MarkdownDescription: "DNS record content/value.",
				Required:            true,
			},
			"ttl": schema.Int64Attribute{
				MarkdownDescription: "TTL for the DNS record.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(300),
			},
			"priority": schema.Int64Attribute{
				MarkdownDescription: "Priority for MX records.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(0),
			},
			"proxied": schema.BoolAttribute{
				MarkdownDescription: "Whether the record is proxied through VergeCloud.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
		},
	}
}

func (r *DNSRecordResource) Configure(_ context.Context, req resource.ConfigureRequest,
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

func (r *DNSRecordResource) Create(
	ctx context.Context,
	req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data DNSRecordResourceModel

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

	domain := data.DomainName.ValueString()

	payload, payloadDiags := buildCreateDNSRecordPayload(&data)
	resp.Diagnostics.Append(payloadDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	apiResp, err := r.client.DNS.CreateRecord(
		ctx,
		domain,
		*payload,
	)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to create DNS record: %v", err),
		)
		return
	}

	if apiResp == nil || apiResp.HumaResponseDNSRecordResponseBody == nil {
		resp.Diagnostics.AddError(
			"Client Error",
			"Unable to create DNS record: empty response payload.",
		)
		return
	}

	record := apiResp.HumaResponseDNSRecordResponseBody.Data
	r.applyAPIDNSRecord(ctx, &record, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	data.DomainName = types.StringValue(domain)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *DNSRecordResource) Read(
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var data DNSRecordResourceModel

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

	apiResp, err := r.client.DNS.GetRecord(
		ctx,
		id,
		domain,
	)
	if err != nil {
		if isDNSRecordNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read DNS record: %v", err),
		)
		return
	}

	if apiResp == nil || apiResp.HumaResponseDNSRecordResponseBody == nil {
		resp.Diagnostics.AddError(
			"Client Error",
			"Unable to read DNS record: empty response payload.",
		)
		return
	}

	record := apiResp.HumaResponseDNSRecordResponseBody.Data
	r.applyAPIDNSRecord(ctx, &record, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *DNSRecordResource) Update(
	ctx context.Context,
	req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var data DNSRecordResourceModel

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

	domain := data.DomainName.ValueString()
	id := data.ID.ValueString()

	payload, payloadDiags := buildUpdateDNSRecordPayload(&data)
	resp.Diagnostics.Append(payloadDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	apiResp, err := r.client.DNS.UpdateRecord(
		ctx,
		id,
		domain,
		*payload,
	)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to update DNS record: %v", err),
		)
		return
	}

	if apiResp == nil || apiResp.HumaResponseDNSRecordResponseBody == nil {
		resp.Diagnostics.AddError(
			"Client Error",
			"Unable to update DNS record: empty response payload.",
		)
		return
	}

	record := apiResp.HumaResponseDNSRecordResponseBody.Data
	r.applyAPIDNSRecord(ctx, &record, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *DNSRecordResource) Delete(
	ctx context.Context,
	req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var data DNSRecordResourceModel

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

	_, err := r.client.DNS.DeleteRecord(
		ctx,
		data.ID.ValueString(),
		data.DomainName.ValueString(),
	)
	if err != nil && !isDNSRecordNotFound(err) {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to delete DNS record: %v", err),
		)
	}
}

func (r *DNSRecordResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	// Import format: domain_name:dns_record_id
	parts := strings.Split(req.ID, ":")
	if len(parts) != ImportIDPartsCount {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			"Import ID must be in the format: domain_name:dns_record_id",
		)

		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}

// Helper functions -----------------------------------------------------------

type dnsRecordKind string

const (
	dnsRecordKindA     dnsRecordKind = "A"
	dnsRecordKindAAAA  dnsRecordKind = "AAAA"
	dnsRecordKindCNAME dnsRecordKind = "CNAME"
	dnsRecordKindMX    dnsRecordKind = "MX"
	dnsRecordKindTXT   dnsRecordKind = "TXT"
)

var ttlAllowedValues = map[int64]struct{}{
	120: {}, 180: {}, 300: {}, 600: {}, 900: {},
	1800: {}, 3600: {}, 7200: {}, 18000: {}, 43200: {},
	86400: {}, 172800: {}, 432000: {},
}

func buildCreateDNSRecordPayload(data *DNSRecordResourceModel) (*operations.CreateNewDNSRecordDNSRecord, diag.Diagnostics) {
	var diags diag.Diagnostics

	kind, err := normalizeDNSRecordKind(data.Type.ValueString())
	if err != nil {
		diags.AddError("Unsupported DNS Record Type", err.Error())
		return nil, diags
	}

	content := data.Content.ValueString()
	if content == "" {
		diags.AddError("Missing Content", "DNS record content must be provided.")
		return nil, diags
	}

	name := data.Name.ValueString()
	proxiedSet := !data.Proxied.IsNull() && !data.Proxied.IsUnknown()
	var proxied bool
	if proxiedSet {
		proxied = data.Proxied.ValueBool()
	}

	ttlSet := !data.TTL.IsNull() && !data.TTL.IsUnknown()
	var ttlValue int64
	if ttlSet {
		ttlValue = data.TTL.ValueInt64()
		if _, ok := ttlAllowedValues[ttlValue]; !ok {
			diags.AddError("Invalid TTL", fmt.Sprintf("TTL value %d is not supported by the VergeCloud API.", ttlValue))
			return nil, diags
		}
	}

	switch kind {
	case dnsRecordKindA:
		payload := operations.CreateNewDNSRecordARecord{}

		if name != "" {
			payload.Name = vergecloud.Pointer(name)
		}

		if proxiedSet {
			payload.Cloud = vergecloud.Pointer(proxied)
		}

		if ttlSet {
			val := operations.CreateNewDNSRecordTTL3(ttlValue)
			payload.TTL = &val
		}

		payload.Value = []operations.CreateNewDNSRecordARecordValue{
			{IP: content},
		}

		union := operations.CreateCreateNewDNSRecordDNSRecordCreateNewDNSRecordARecord(payload)
		return &union, diags

	case dnsRecordKindAAAA:
		payload := operations.CreateNewDNSRecordAAAARecord{}

		if name != "" {
			payload.Name = vergecloud.Pointer(name)
		}

		if proxiedSet {
			payload.Cloud = vergecloud.Pointer(proxied)
		}

		if ttlSet {
			val := operations.CreateNewDNSRecordTTL1(ttlValue)
			payload.TTL = &val
		}

		payload.Value = []operations.CreateNewDNSRecordAAAARecordValue{
			{IP: content},
		}

		union := operations.CreateCreateNewDNSRecordDNSRecordCreateNewDNSRecordAAAARecord(payload)
		return &union, diags

	case dnsRecordKindCNAME:
		payload := operations.CreateNewDNSRecordCNAMERecord{}

		if name != "" {
			payload.Name = vergecloud.Pointer(name)
		}

		if proxiedSet {
			payload.Cloud = vergecloud.Pointer(proxied)
		}

		if ttlSet {
			val := operations.CreateNewDNSRecordTTL5(ttlValue)
			payload.TTL = &val
		}

		value := operations.CreateNewDNSRecordCNAMERecordValue{
			Host:       content,
			HostHeader: nil,
		}
		payload.Value = &value

		union := operations.CreateCreateNewDNSRecordDNSRecordCreateNewDNSRecordCNAMERecord(payload)
		return &union, diags

	case dnsRecordKindTXT:
		payload := operations.CreateNewDNSRecordTXTRecord{}

		if name != "" {
			payload.Name = vergecloud.Pointer(name)
		}

		// TXT records ignore proxied flag.

		if ttlSet {
			val := operations.CreateNewDNSRecordTTL13(ttlValue)
			payload.TTL = &val
		}

		value := operations.CreateNewDNSRecordTXTRecordValue{
			Text: content,
		}
		payload.Value = &value

		union := operations.CreateCreateNewDNSRecordDNSRecordCreateNewDNSRecordTXTRecord(payload)
		return &union, diags

	case dnsRecordKindMX:
		payload := operations.CreateNewDNSRecordMXRecord{}

		if name != "" {
			payload.Name = vergecloud.Pointer(name)
		}

		if ttlSet {
			val := operations.CreateNewDNSRecordTTL7(ttlValue)
			payload.TTL = &val
		}

		value := operations.CreateNewDNSRecordMXRecordValue{
			Host: content,
		}

		if !data.Priority.IsNull() && !data.Priority.IsUnknown() {
			priority := data.Priority.ValueInt64()
			value.Priority = vergecloud.Pointer(priority)
		}

		payload.Value = &value

		union := operations.CreateCreateNewDNSRecordDNSRecordCreateNewDNSRecordMXRecord(payload)
		return &union, diags

	default:
		diags.AddError("Unsupported DNS Record Type", fmt.Sprintf("DNS record type %q is not supported.", kind))
		return nil, diags
	}
}

func buildUpdateDNSRecordPayload(data *DNSRecordResourceModel) (*operations.UpdateSingleDNSRecordDNSRecord, diag.Diagnostics) {
	var diags diag.Diagnostics

	kind, err := normalizeDNSRecordKind(data.Type.ValueString())
	if err != nil {
		diags.AddError("Unsupported DNS Record Type", err.Error())
		return nil, diags
	}

	content := data.Content.ValueString()
	if content == "" {
		diags.AddError("Missing Content", "DNS record content must be provided.")
		return nil, diags
	}

	name := data.Name.ValueString()
	proxiedSet := !data.Proxied.IsNull() && !data.Proxied.IsUnknown()
	var proxied bool
	if proxiedSet {
		proxied = data.Proxied.ValueBool()
	}

	ttlSet := !data.TTL.IsNull() && !data.TTL.IsUnknown()
	var ttlValue int64
	if ttlSet {
		ttlValue = data.TTL.ValueInt64()
		if _, ok := ttlAllowedValues[ttlValue]; !ok {
			diags.AddError("Invalid TTL", fmt.Sprintf("TTL value %d is not supported by the VergeCloud API.", ttlValue))
			return nil, diags
		}
	}

	switch kind {
	case dnsRecordKindA:
		payload := operations.UpdateSingleDNSRecordARecord{}

		if name != "" {
			payload.Name = vergecloud.Pointer(name)
		}

		if proxiedSet {
			payload.Cloud = vergecloud.Pointer(proxied)
		}

		if ttlSet {
			val := operations.UpdateSingleDNSRecordTTL3(ttlValue)
			payload.TTL = &val
		}

		payload.Value = []operations.UpdateSingleDNSRecordARecordValue{
			{IP: content},
		}

		union := operations.CreateUpdateSingleDNSRecordDNSRecordUpdateSingleDNSRecordARecord(payload)
		return &union, diags

	case dnsRecordKindAAAA:
		payload := operations.UpdateSingleDNSRecordAAAARecord{}

		if name != "" {
			payload.Name = vergecloud.Pointer(name)
		}

		if proxiedSet {
			payload.Cloud = vergecloud.Pointer(proxied)
		}

		if ttlSet {
			val := operations.UpdateSingleDNSRecordTTL1(ttlValue)
			payload.TTL = &val
		}

		payload.Value = []operations.UpdateSingleDNSRecordAAAARecordValue{
			{IP: content},
		}

		union := operations.CreateUpdateSingleDNSRecordDNSRecordUpdateSingleDNSRecordAAAARecord(payload)
		return &union, diags

	case dnsRecordKindCNAME:
		payload := operations.UpdateSingleDNSRecordCNAMERecord{}

		if name != "" {
			payload.Name = vergecloud.Pointer(name)
		}

		if proxiedSet {
			payload.Cloud = vergecloud.Pointer(proxied)
		}

		if ttlSet {
			val := operations.UpdateSingleDNSRecordTTL5(ttlValue)
			payload.TTL = &val
		}

		value := operations.UpdateSingleDNSRecordCNAMERecordValue{
			Host:       content,
			HostHeader: nil,
		}
		payload.Value = &value

		union := operations.CreateUpdateSingleDNSRecordDNSRecordUpdateSingleDNSRecordCNAMERecord(payload)
		return &union, diags

	case dnsRecordKindTXT:
		payload := operations.UpdateSingleDNSRecordTXTRecord{}

		if name != "" {
			payload.Name = vergecloud.Pointer(name)
		}

		if ttlSet {
			val := operations.UpdateSingleDNSRecordTTL13(ttlValue)
			payload.TTL = &val
		}

		value := operations.UpdateSingleDNSRecordTXTRecordValue{
			Text: content,
		}
		payload.Value = &value

		union := operations.CreateUpdateSingleDNSRecordDNSRecordUpdateSingleDNSRecordTXTRecord(payload)
		return &union, diags

	case dnsRecordKindMX:
		payload := operations.UpdateSingleDNSRecordMXRecord{}

		if name != "" {
			payload.Name = vergecloud.Pointer(name)
		}

		if ttlSet {
			val := operations.UpdateSingleDNSRecordTTL7(ttlValue)
			payload.TTL = &val
		}

		value := operations.UpdateSingleDNSRecordMXRecordValue{
			Host: content,
		}

		if !data.Priority.IsNull() && !data.Priority.IsUnknown() {
			priority := data.Priority.ValueInt64()
			value.Priority = vergecloud.Pointer(priority)
		}

		payload.Value = &value

		union := operations.CreateUpdateSingleDNSRecordDNSRecordUpdateSingleDNSRecordMXRecord(payload)
		return &union, diags

	default:
		diags.AddError("Unsupported DNS Record Type", fmt.Sprintf("DNS record type %q is not supported.", kind))
		return nil, diags
	}
}

func (r *DNSRecordResource) applyAPIDNSRecord(
	ctx context.Context,
	record *components.DNSRecordResponse,
	data *DNSRecordResourceModel,
	diags *diag.Diagnostics,
) {
	if record == nil {
		return
	}

	if id := record.GetID(); id != nil {
		data.ID = types.StringValue(*id)
	} else {
		data.ID = types.StringNull()
	}

	if name := record.GetName(); name != nil {
		data.Name = types.StringValue(*name)
	} else {
		data.Name = types.StringNull()
	}

	if typ := record.GetType(); typ != nil {
		data.Type = types.StringValue(strings.ToUpper(*typ))
	} else {
		data.Type = types.StringNull()
	}

	if ttl := record.GetTTL(); ttl != nil {
		data.TTL = types.Int64Value(int64(*ttl))
	} else {
		data.TTL = types.Int64Null()
	}

	data.Proxied = types.BoolValue(record.GetCloud())

	kind, err := normalizeDNSRecordKind(data.Type.ValueString())
	if err != nil {
		diags.AddError("Unsupported DNS Record Type", err.Error())
		return
	}

	content, priority, valueDiags := extractDNSRecordContent(kind, record.GetValue())
	diags.Append(valueDiags...)
	if diags.HasError() {
		return
	}

	data.Content = types.StringValue(content)

	if priority != nil {
		data.Priority = types.Int64Value(*priority)
	} else {
		data.Priority = types.Int64Value(0)
	}
}

func normalizeDNSRecordKind(typeValue string) (dnsRecordKind, error) {
	switch strings.ToUpper(typeValue) {
	case string(dnsRecordKindA):
		return dnsRecordKindA, nil
	case string(dnsRecordKindAAAA):
		return dnsRecordKindAAAA, nil
	case string(dnsRecordKindCNAME):
		return dnsRecordKindCNAME, nil
	case string(dnsRecordKindMX):
		return dnsRecordKindMX, nil
	case string(dnsRecordKindTXT):
		return dnsRecordKindTXT, nil
	default:
		return "", fmt.Errorf("record type %q is not supported", typeValue)
	}
}

func extractDNSRecordContent(kind dnsRecordKind, rawValue any) (string, *int64, diag.Diagnostics) {
	var diags diag.Diagnostics

	if rawValue == nil {
		diags.AddError("Missing DNS Record Value", "DNS record value is missing from the API response.")
		return "", nil, diags
	}

	switch kind {
	case dnsRecordKindA, dnsRecordKindAAAA:
		entries := normalizeInterfaceSlice(rawValue)
		if len(entries) == 0 {
			diags.AddError("Missing DNS Record Value", "Expected at least one value entry for the DNS record.")
			return "", nil, diags
		}

		first := entries[0]
		entryMap, ok := first.(map[string]any)
		if !ok {
			diags.AddError("Unexpected DNS Record Value", "Unable to parse DNS record value payload.")
			return "", nil, diags
		}

		ip, ok := entryMap["ip"].(string)
		if !ok || ip == "" {
			diags.AddError("Unexpected DNS Record Value", "DNS record value does not contain an IP address.")
			return "", nil, diags
		}

		return ip, nil, diags

	case dnsRecordKindCNAME:
		entryMap := normalizeToMap(rawValue)
		if entryMap == nil {
			diags.AddError("Unexpected DNS Record Value", "Unable to parse DNS record value payload.")
			return "", nil, diags
		}

		host, ok := entryMap["host"].(string)
		if !ok || host == "" {
			diags.AddError("Unexpected DNS Record Value", "DNS record value does not contain a host.")
			return "", nil, diags
		}

		return host, nil, diags

	case dnsRecordKindTXT:
		entryMap := normalizeToMap(rawValue)
		if entryMap == nil {
			diags.AddError("Unexpected DNS Record Value", "Unable to parse DNS record value payload.")
			return "", nil, diags
		}

		text, ok := entryMap["text"].(string)
		if !ok {
			// Some responses may use "value" for TXT.
			if fallback, ok := entryMap["value"].(string); ok {
				text = fallback
			}
		}

		if text == "" {
			diags.AddError("Unexpected DNS Record Value", "DNS record value does not contain text content.")
			return "", nil, diags
		}

		return text, nil, diags

	case dnsRecordKindMX:
		entryMap := normalizeToMap(rawValue)
		if entryMap == nil {
			diags.AddError("Unexpected DNS Record Value", "Unable to parse DNS record value payload.")
			return "", nil, diags
		}

		host, ok := entryMap["host"].(string)
		if !ok || host == "" {
			diags.AddError("Unexpected DNS Record Value", "DNS record value does not contain a host.")
			return "", nil, diags
		}

		var priorityPtr *int64
		if priorityVal, ok := entryMap["priority"]; ok {
			switch v := priorityVal.(type) {
			case float64:
				priority := int64(v)
				priorityPtr = vergecloud.Pointer(priority)
			case int64:
				priority := v
				priorityPtr = vergecloud.Pointer(priority)
			case int:
				priority := int64(v)
				priorityPtr = vergecloud.Pointer(priority)
			}
		}

		return host, priorityPtr, diags

	default:
		diags.AddError("Unsupported DNS Record Type", fmt.Sprintf("DNS record type %q is not supported.", kind))
		return "", nil, diags
	}
}

func normalizeInterfaceSlice(value any) []interface{} {
	switch v := value.(type) {
	case []interface{}:
		return v
	case []map[string]any:
		result := make([]interface{}, len(v))
		for i := range v {
			result[i] = v[i]
		}
		return result
	default:
		return nil
	}
}

func normalizeToMap(value any) map[string]any {
	switch v := value.(type) {
	case map[string]any:
		return v
	case []interface{}:
		if len(v) == 0 {
			return nil
		}
		if entry, ok := v[0].(map[string]any); ok {
			return entry
		}
	}
	return nil
}

func isDNSRecordNotFound(err error) bool {
	var apiErr *apierrors.ErrorModel
	if errors.As(err, &apiErr) {
		if apiErr.Status != nil && *apiErr.Status == 404 {
			return true
		}
	}

	return IsNotFoundError(err)
}
