package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/models"
)

var ipFilterModeAttrTypes = map[string]attr.Type{
	"count":      types.StringType,
	"geo_filter": types.StringType,
	"order":      types.StringType,
}

// DNS record configuration constants.
const (
	// DefaultDNSTTL is the default TTL for DNS records.
	DefaultDNSTTL = 300
)

// Ensure provider defined types fully satisfy framework interfaces.
var (
	_ resource.Resource                = &dnsRecordResource{}
	_ resource.ResourceWithImportState = &dnsRecordResource{}
)

func DNSRecordResource() resource.Resource {
	return &dnsRecordResource{}
}

type dnsRecordResource struct {
	client *client.Client
}

// DNSRecordResourceModel describes the resource data model.
type DNSRecordResourceModel struct {
	ID            types.String `tfsdk:"id"`
	DomainName    types.String `tfsdk:"domain_name"`
	Name          types.String `tfsdk:"name"`
	Type          types.String `tfsdk:"type"`
	Content       types.String `tfsdk:"content"`
	TTL           types.Int64  `tfsdk:"ttl"`
	Priority      types.Int64  `tfsdk:"priority"`
	Port          types.Int64  `tfsdk:"port"`
	Weight        types.Int64  `tfsdk:"weight"`
	Country       types.String `tfsdk:"country"`
	Cloud         types.Bool   `tfsdk:"cloud"`
	UpstreamHTTPS types.String `tfsdk:"upstream_https"`
	IPFilterMode  types.Object `tfsdk:"ip_filter_mode"`
}

type IPFilterModeModel struct {
	Count     types.String `tfsdk:"count"`
	GeoFilter types.String `tfsdk:"geo_filter"`
	Order     types.String `tfsdk:"order"`
}

// Metadata sets the resource type name.
func (r *dnsRecordResource) Metadata(
	_ context.Context,
	req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_dns_record"
}

// Schema defines the schema for the DNS record resource.
func (r *dnsRecordResource) Schema(
	_ context.Context,
	_ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "DNS record resource for VergeCloud CDN",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "DNS record identifier",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"domain_name": schema.StringAttribute{
				MarkdownDescription: "Domain name for the DNS record",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "DNS record name",
				Required:            true,
			},
			"type": schema.StringAttribute{
				MarkdownDescription: "DNS record type (A, AAAA, CNAME, MX, TXT, etc.)",
				Required:            true,
			},
			"content": schema.StringAttribute{
				MarkdownDescription: "DNS record content/value",
				Required:            true,
			},
			"ttl": schema.Int64Attribute{
				MarkdownDescription: "Time to live for the DNS record",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(DefaultDNSTTL),
			},
			"priority": schema.Int64Attribute{
				MarkdownDescription: "Priority for MX records",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(0),
			},
			"port": schema.Int64Attribute{
				MarkdownDescription: "Port for the record (relevant for A, AAAA, SRV)",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(1),
			},
			"weight": schema.Int64Attribute{
				MarkdownDescription: "Weight for the record",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(0),
			},
			"country": schema.StringAttribute{
				MarkdownDescription: "Country code for the record",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("US"),
			},
			"cloud": schema.BoolAttribute{
				MarkdownDescription: "Whether the record is cloud proxied",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"upstream_https": schema.StringAttribute{
				MarkdownDescription: "Upstream HTTPS setting (default, auto, http, https)",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("default"),
			},
			"ip_filter_mode": schema.SingleNestedAttribute{
				MarkdownDescription: "IP filter mode configuration",
				Optional:            true,
				Computed:            true,
				Attributes: map[string]schema.Attribute{
					"count": schema.StringAttribute{
						MarkdownDescription: "Filter count (single, multi)",
						Optional:            true,
						Computed:            true,
						Default:             stringdefault.StaticString("single"),
					},
					"geo_filter": schema.StringAttribute{
						MarkdownDescription: "Geographic filter (none, location, country)",
						Optional:            true,
						Computed:            true,
						Default:             stringdefault.StaticString("none"),
					},
					"order": schema.StringAttribute{
						MarkdownDescription: "Filter order (none, weighted, rr)",
						Optional:            true,
						Computed:            true,
						Default:             stringdefault.StaticString("none"),
					},
				},
			},
		},
	}
}

// Configure sets up the DNS record resource with the provider client.
func (r *dnsRecordResource) Configure(_ context.Context, req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			CreateClientTypeErrorMessage(req.ProviderData),
		)

		return
	}

	r.client = client
}

// Create creates a new DNS record resource.
func (r *dnsRecordResource) Create(
	ctx context.Context,
	req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data DNSRecordResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	recordType := strings.ToLower(data.Type.ValueString())
	var value any

	switch recordType {
	case "a", "aaaa":
		value = []map[string]any{
			{
				"ip":      data.Content.ValueString(),
				"port":    int(data.Port.ValueInt64()),
				"weight":  int(data.Weight.ValueInt64()),
				"country": data.Country.ValueString(),
			},
		}
	case "cname", "aname", "ns":
		value = map[string]any{
			"host":        data.Content.ValueString(),
			"host_header": "source", // Default from OpenAPI if needed
		}
	case "txt", "spf", "dkim":
		value = map[string]any{
			"text": data.Content.ValueString(),
		}
	case "mx":
		value = map[string]any{
			"host":     data.Content.ValueString(),
			"priority": int(data.Priority.ValueInt64()),
		}
	default:
		resp.Diagnostics.AddError(
			"Unsupported Record Type",
			fmt.Sprintf("Record type %s is not currently supported for creation.", recordType),
		)
		return
	}

	var ipFilterMode models.DNSRecordIPFilterMode
	if !data.IPFilterMode.IsNull() && !data.IPFilterMode.IsUnknown() {
		var ipFilterModel IPFilterModeModel
		resp.Diagnostics.Append(data.IPFilterMode.As(ctx, &ipFilterModel, basetypes.ObjectAsOptions{})...)
		if resp.Diagnostics.HasError() {
			return
		}
		ipFilterMode = models.DNSRecordIPFilterMode{
			Count:     ipFilterModel.Count.ValueString(),
			GeoFilter: ipFilterModel.GeoFilter.ValueString(),
			Order:     ipFilterModel.Order.ValueString(),
		}
	} else {
		// Defaults matching the curl example
		ipFilterMode = models.DNSRecordIPFilterMode{
			Count:     "single",
			GeoFilter: "none",
			Order:     "none",
		}
	}

	createReq := models.CreateDNSRecordRequest{
		Name:          data.Name.ValueString(),
		Type:          recordType,
		Ttl:           int(data.TTL.ValueInt64()),
		Value:         value,
		Cloud:         data.Cloud.ValueBool(),
		UpstreamHTTPS: data.UpstreamHTTPS.ValueString(),
		IPFilterMode:  ipFilterMode,
	}

	var record models.DNSRecord

	path := r.client.BuildPath(
		"/cdn/v1/dns/{domain}/records", map[string]string{
			"domain": data.DomainName.ValueString(),
		},
	)

	err := r.client.Post(ctx, path, createReq, &record)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to create DNS record, got error: %s", err),
		)

		return
	}

	// Map response back to schema
	data.ID = types.StringValue(record.ID)
	data.Name = types.StringValue(record.Name)
	data.Type = types.StringValue(record.Type)
	data.Content = types.StringValue(record.Content)
	data.TTL = types.Int64Value(int64(record.Ttl))
	data.Priority = types.Int64Value(int64(record.Priority))
	data.Port = types.Int64Value(int64(record.Port))
	data.Weight = types.Int64Value(int64(record.Weight))
	data.Country = types.StringValue(record.Country)
	data.Cloud = types.BoolValue(record.Cloud)
	data.UpstreamHTTPS = types.StringValue(record.UpstreamHTTPS)

	if record.IPFilterMode.Count != "" {
		data.IPFilterMode, _ = types.ObjectValue(ipFilterModeAttrTypes, map[string]attr.Value{
			"count":      types.StringValue(record.IPFilterMode.Count),
			"geo_filter": types.StringValue(record.IPFilterMode.GeoFilter),
			"order":      types.StringValue(record.IPFilterMode.Order),
		})
	} else {
		data.IPFilterMode = types.ObjectNull(ipFilterModeAttrTypes)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *dnsRecordResource) Read(
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var data DNSRecordResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	var record models.DNSRecord

	path := r.client.BuildPath(
		"/cdn/v1/dns/{domain}/records/{id}", map[string]string{
			"domain": data.DomainName.ValueString(),
			"id":     data.ID.ValueString(),
		},
	)

	err := r.client.Get(ctx, path, &record)
	if err != nil {
		if client.IsNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to read DNS record, got error: %s", err),
		)

		return
	}

	// Map response back to schema
	data.Name = types.StringValue(record.Name)
	data.Type = types.StringValue(record.Type)
	data.Content = types.StringValue(record.Content)
	data.TTL = types.Int64Value(int64(record.Ttl))
	data.Priority = types.Int64Value(int64(record.Priority))
	data.Port = types.Int64Value(int64(record.Port))
	data.Weight = types.Int64Value(int64(record.Weight))
	data.Country = types.StringValue(record.Country)
	data.Cloud = types.BoolValue(record.Cloud)
	data.UpstreamHTTPS = types.StringValue(record.UpstreamHTTPS)

	if record.IPFilterMode.Count != "" {
		data.IPFilterMode, _ = types.ObjectValue(ipFilterModeAttrTypes, map[string]attr.Value{
			"count":      types.StringValue(record.IPFilterMode.Count),
			"geo_filter": types.StringValue(record.IPFilterMode.GeoFilter),
			"order":      types.StringValue(record.IPFilterMode.Order),
		})
	} else {
		data.IPFilterMode = types.ObjectNull(ipFilterModeAttrTypes)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Update updates an existing DNS record resource.
func (r *dnsRecordResource) Update(
	ctx context.Context,
	req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var data DNSRecordResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	recordType := strings.ToLower(data.Type.ValueString())
	var value any

	switch recordType {
	case "a", "aaaa":
		value = []map[string]any{
			{
				"ip":      data.Content.ValueString(),
				"port":    int(data.Port.ValueInt64()),
				"weight":  int(data.Weight.ValueInt64()),
				"country": data.Country.ValueString(),
			},
		}
	case "cname", "aname", "ns":
		value = map[string]any{
			"host":        data.Content.ValueString(),
			"host_header": "source", // Default from OpenAPI if needed
		}
	case "txt", "spf", "dkim":
		value = map[string]any{
			"text": data.Content.ValueString(),
		}
	case "mx":
		value = map[string]any{
			"host":     data.Content.ValueString(),
			"priority": int(data.Priority.ValueInt64()),
		}
	default:
		resp.Diagnostics.AddError(
			"Unsupported Record Type",
			fmt.Sprintf("Record type %s is not currently supported for update.", recordType),
		)
		return
	}

	var ipFilterMode models.DNSRecordIPFilterMode
	if !data.IPFilterMode.IsNull() && !data.IPFilterMode.IsUnknown() {
		var ipFilterModel IPFilterModeModel
		resp.Diagnostics.Append(data.IPFilterMode.As(ctx, &ipFilterModel, basetypes.ObjectAsOptions{})...)
		if resp.Diagnostics.HasError() {
			return
		}
		ipFilterMode = models.DNSRecordIPFilterMode{
			Count:     ipFilterModel.Count.ValueString(),
			GeoFilter: ipFilterModel.GeoFilter.ValueString(),
			Order:     ipFilterModel.Order.ValueString(),
		}
	} else {
		// Defaults matching the curl example
		ipFilterMode = models.DNSRecordIPFilterMode{
			Count:     "single",
			GeoFilter: "none",
			Order:     "none",
		}
	}

	updateReq := models.UpdateDNSRecordRequest{
		Name:          data.Name.ValueString(),
		Type:          recordType,
		Ttl:           int(data.TTL.ValueInt64()),
		Value:         value,
		Cloud:         data.Cloud.ValueBool(),
		UpstreamHTTPS: data.UpstreamHTTPS.ValueString(),
		IPFilterMode:  ipFilterMode,
	}

	var record models.DNSRecord

	path := r.client.BuildPath(
		"/cdn/v1/dns/{domain}/records/{id}", map[string]string{
			"domain": data.DomainName.ValueString(),
			"id":     data.ID.ValueString(),
		},
	)

	err := r.client.Put(ctx, path, updateReq, &record)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to update DNS record, got error: %s", err),
		)

		return
	}

	// Map response back to schema
	data.Name = types.StringValue(record.Name)
	data.Type = types.StringValue(record.Type)
	data.Content = types.StringValue(record.Content)
	data.TTL = types.Int64Value(int64(record.Ttl))
	data.Priority = types.Int64Value(int64(record.Priority))
	data.Port = types.Int64Value(int64(record.Port))
	data.Weight = types.Int64Value(int64(record.Weight))
	data.Country = types.StringValue(record.Country)
	data.Cloud = types.BoolValue(record.Cloud)
	data.UpstreamHTTPS = types.StringValue(record.UpstreamHTTPS)

	if record.IPFilterMode.Count != "" {
		data.IPFilterMode, _ = types.ObjectValue(ipFilterModeAttrTypes, map[string]attr.Value{
			"count":      types.StringValue(record.IPFilterMode.Count),
			"geo_filter": types.StringValue(record.IPFilterMode.GeoFilter),
			"order":      types.StringValue(record.IPFilterMode.Order),
		})
	} else {
		data.IPFilterMode = types.ObjectNull(ipFilterModeAttrTypes)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Delete deletes a DNS record resource.
func (r *dnsRecordResource) Delete(
	ctx context.Context,
	req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var data DNSRecordResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	path := r.client.BuildPath(
		"/cdn/v1/dns/{domain}/records/{id}", map[string]string{
			"domain": data.DomainName.ValueString(),
			"id":     data.ID.ValueString(),
		},
	)

	err := r.client.Delete(ctx, path)
	if err != nil {
		resp.Diagnostics.AddError(
			"Client Error",
			fmt.Sprintf("Unable to delete DNS record, got error: %s", err),
		)

		return
	}
}

// ImportState imports an existing DNS record resource.
func (r *dnsRecordResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
