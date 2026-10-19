// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package vergecloud

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/stainless-sdks/vergecloud-go/internal/apiform"
	"github.com/stainless-sdks/vergecloud-go/internal/apijson"
	"github.com/stainless-sdks/vergecloud-go/internal/apiquery"
	shimjson "github.com/stainless-sdks/vergecloud-go/internal/encoding/json"
	"github.com/stainless-sdks/vergecloud-go/internal/requestconfig"
	"github.com/stainless-sdks/vergecloud-go/option"
	"github.com/stainless-sdks/vergecloud-go/packages/param"
	"github.com/stainless-sdks/vergecloud-go/packages/respjson"
)

// DNSRecordService contains methods and other services that help with interacting
// with the vergecloud API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewDNSRecordService] method instead.
type DNSRecordService struct {
	options []option.RequestOption
	Sec     DNSRecordSecService
}

// NewDNSRecordService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewDNSRecordService(opts ...option.RequestOption) (r DNSRecordService) {
	r = DNSRecordService{}
	r.options = opts
	r.Sec = NewDNSRecordSecService(opts...)
	return
}

// Create new DNS record
func (r *DNSRecordService) New(ctx context.Context, domain string, body DNSRecordNewParams, opts ...option.RequestOption) (res *DNSRecordResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if domain == "" {
		err = errors.New("missing required domain parameter")
		return nil, err
	}
	path := fmt.Sprintf("cdn/v1/dns/%s/records", domain)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Get information of a record
func (r *DNSRecordService) Get(ctx context.Context, id string, query DNSRecordGetParams, opts ...option.RequestOption) (res *DNSRecordGetResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if query.Domain == "" {
		err = errors.New("missing required domain parameter")
		return nil, err
	}
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("cdn/v1/dns/%s/records/%s", query.Domain, id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Update a DNS record
func (r *DNSRecordService) Update(ctx context.Context, id string, params DNSRecordUpdateParams, opts ...option.RequestOption) (res *DNSRecordResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if params.Domain == "" {
		err = errors.New("missing required domain parameter")
		return nil, err
	}
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("cdn/v1/dns/%s/records/%s", params.Domain, id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, &res, opts...)
	return res, err
}

// Get list of DNS records
func (r *DNSRecordService) List(ctx context.Context, domain string, query DNSRecordListParams, opts ...option.RequestOption) (res *DNSRecordListResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if domain == "" {
		err = errors.New("missing required domain parameter")
		return nil, err
	}
	path := fmt.Sprintf("cdn/v1/dns/%s/records", domain)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Remove a DNS record
func (r *DNSRecordService) Delete(ctx context.Context, id string, body DNSRecordDeleteParams, opts ...option.RequestOption) (res *DNSRecordDeleteResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if body.Domain == "" {
		err = errors.New("missing required domain parameter")
		return nil, err
	}
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("cdn/v1/dns/%s/records/%s", body.Domain, id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Export DNS records using BIND file
func (r *DNSRecordService) Export(ctx context.Context, domain string, opts ...option.RequestOption) (res *io.Reader, err error) {
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "text/plain")}, opts...)
	if domain == "" {
		err = errors.New("missing required domain parameter")
		return nil, err
	}
	path := fmt.Sprintf("cdn/v1/dns/%s/records/export", domain)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Import DNS records using BIND file
func (r *DNSRecordService) Import(ctx context.Context, domain string, body DNSRecordImportParams, opts ...option.RequestOption) (res *DNSRecordImportResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if domain == "" {
		err = errors.New("missing required domain parameter")
		return nil, err
	}
	path := fmt.Sprintf("cdn/v1/dns/%s/records/import", domain)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Toggle cloud status (To proxy or not proxy, that's the question!)
func (r *DNSRecordService) ToggleCloud(ctx context.Context, id string, params DNSRecordToggleCloudParams, opts ...option.RequestOption) (res *DNSRecordResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if params.Domain == "" {
		err = errors.New("missing required domain parameter")
		return nil, err
	}
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("cdn/v1/dns/%s/records/%s/cloud", params.Domain, id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, &res, opts...)
	return res, err
}

type BaseDNSRecord struct {
	ID           string                    `json:"id" format:"uuid"`
	Cloud        bool                      `json:"cloud"`
	CreatedAt    time.Time                 `json:"created_at" format:"date-time"`
	IPFilterMode BaseDNSRecordIPFilterMode `json:"ip_filter_mode"`
	// Protected records cannot be modified or deleted by user.
	IsProtected bool   `json:"is_protected"`
	Name        string `json:"name"`
	// Any of 120, 180, 300, 600, 900, 1800, 3600, 7200, 18000, 43200, 86400,
	// 172800, 432000.
	Ttl       int64     `json:"ttl"`
	UpdatedAt time.Time `json:"updated_at" format:"date-time"`
	// Any of "default", "auto", "http", "https".
	UpstreamHTTPS BaseDNSRecordUpstreamHTTPS `json:"upstream_https"`
	// Any of "transport-layer-proxy", "certificate-issuance".
	Usage []string `json:"usage"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID            respjson.Field
		Cloud         respjson.Field
		CreatedAt     respjson.Field
		IPFilterMode  respjson.Field
		IsProtected   respjson.Field
		Name          respjson.Field
		Ttl           respjson.Field
		UpdatedAt     respjson.Field
		UpstreamHTTPS respjson.Field
		Usage         respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BaseDNSRecord) RawJSON() string { return r.JSON.raw }
func (r *BaseDNSRecord) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BaseDNSRecord to a BaseDNSRecordParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BaseDNSRecordParam.Overrides()
func (r BaseDNSRecord) ToParam() BaseDNSRecordParam {
	return param.Override[BaseDNSRecordParam](json.RawMessage(r.RawJSON()))
}

type BaseDNSRecordIPFilterMode struct {
	// Any of "single", "multi".
	Count string `json:"count"`
	// Any of "none", "location", "country".
	GeoFilter string `json:"geo_filter"`
	// Any of "none", "weighted", "rr".
	Order string `json:"order"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Count       respjson.Field
		GeoFilter   respjson.Field
		Order       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BaseDNSRecordIPFilterMode) RawJSON() string { return r.JSON.raw }
func (r *BaseDNSRecordIPFilterMode) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BaseDNSRecordUpstreamHTTPS string

const (
	BaseDNSRecordUpstreamHTTPSDefault BaseDNSRecordUpstreamHTTPS = "default"
	BaseDNSRecordUpstreamHTTPSAuto    BaseDNSRecordUpstreamHTTPS = "auto"
	BaseDNSRecordUpstreamHTTPSHTTP    BaseDNSRecordUpstreamHTTPS = "http"
	BaseDNSRecordUpstreamHTTPSHTTPS   BaseDNSRecordUpstreamHTTPS = "https"
)

type BaseDNSRecordParam struct {
	Cloud        param.Opt[bool]                `json:"cloud,omitzero"`
	Name         param.Opt[string]              `json:"name,omitzero"`
	IPFilterMode BaseDNSRecordIPFilterModeParam `json:"ip_filter_mode,omitzero"`
	// Any of 120, 180, 300, 600, 900, 1800, 3600, 7200, 18000, 43200, 86400,
	// 172800, 432000.
	Ttl int64 `json:"ttl,omitzero"`
	// Any of "default", "auto", "http", "https".
	UpstreamHTTPS BaseDNSRecordUpstreamHTTPS `json:"upstream_https,omitzero"`
	paramObj
}

func (r BaseDNSRecordParam) MarshalJSON() (data []byte, err error) {
	type shadow BaseDNSRecordParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BaseDNSRecordParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[BaseDNSRecordParam](
		"ttl", 120, 180, 300, 600, 900, 1800, 3600, 7200, 18000, 43200, 86400, 172800, 432000,
	)
}

type BaseDNSRecordIPFilterModeParam struct {
	// Any of "single", "multi".
	Count string `json:"count,omitzero"`
	// Any of "none", "location", "country".
	GeoFilter string `json:"geo_filter,omitzero"`
	// Any of "none", "weighted", "rr".
	Order string `json:"order,omitzero"`
	paramObj
}

func (r BaseDNSRecordIPFilterModeParam) MarshalJSON() (data []byte, err error) {
	type shadow BaseDNSRecordIPFilterModeParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BaseDNSRecordIPFilterModeParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[BaseDNSRecordIPFilterModeParam](
		"count", "single", "multi",
	)
	apijson.RegisterFieldValidator[BaseDNSRecordIPFilterModeParam](
		"geo_filter", "none", "location", "country",
	)
	apijson.RegisterFieldValidator[BaseDNSRecordIPFilterModeParam](
		"order", "none", "weighted", "rr",
	)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type DNSRecordUnionParam struct {
	OfDNSRecordARecord     *DNSRecordARecordParam     `json:",omitzero,inline"`
	OfDNSRecordAaaaRecord  *DNSRecordAaaaRecordParam  `json:",omitzero,inline"`
	OfDNSRecordNsRecord    *DNSRecordNsRecordParam    `json:",omitzero,inline"`
	OfDNSRecordTxtRecord   *DNSRecordTxtRecordParam   `json:",omitzero,inline"`
	OfDNSRecordCnameRecord *DNSRecordCnameRecordParam `json:",omitzero,inline"`
	OfDNSRecordAnameRecord *DNSRecordAnameRecordParam `json:",omitzero,inline"`
	OfDNSRecordMxRecord    *DNSRecordMxRecordParam    `json:",omitzero,inline"`
	OfDNSRecordSrvRecord   *DNSRecordSrvRecordParam   `json:",omitzero,inline"`
	OfDNSRecordSpfRecord   *DNSRecordSpfRecordParam   `json:",omitzero,inline"`
	OfDNSRecordDkimRecord  *DNSRecordDkimRecordParam  `json:",omitzero,inline"`
	OfDNSRecordPtrRecord   *DNSRecordPtrRecordParam   `json:",omitzero,inline"`
	OfDNSRecordTlsaRecord  *DNSRecordTlsaRecordParam  `json:",omitzero,inline"`
	OfDNSRecordCaaRecord   *DNSRecordCaaRecordParam   `json:",omitzero,inline"`
	paramUnion
}

func (u DNSRecordUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfDNSRecordARecord,
		u.OfDNSRecordAaaaRecord,
		u.OfDNSRecordNsRecord,
		u.OfDNSRecordTxtRecord,
		u.OfDNSRecordCnameRecord,
		u.OfDNSRecordAnameRecord,
		u.OfDNSRecordMxRecord,
		u.OfDNSRecordSrvRecord,
		u.OfDNSRecordSpfRecord,
		u.OfDNSRecordDkimRecord,
		u.OfDNSRecordPtrRecord,
		u.OfDNSRecordTlsaRecord,
		u.OfDNSRecordCaaRecord)
}
func (u *DNSRecordUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

type DNSRecordARecordParam struct {
	Type  string                       `json:"type,omitzero"`
	Value []DNSRecordARecordValueParam `json:"value,omitzero"`
	BaseDNSRecordParam
}

func (r DNSRecordARecordParam) MarshalJSON() (data []byte, err error) {
	type shadow struct {
		*DNSRecordARecordParam
		MarshalJSON bool `json:"-"` // Prevent inheriting [json.Marshaler] from the embedded field
	}
	return param.MarshalObject(r, shadow{&r, false})
}

// The property IP is required.
type DNSRecordARecordValueParam struct {
	IP string `json:"ip" api:"required" format:"ipv4"`
	// ISO 3166 alpha-2 country code
	Country param.Opt[string] `json:"country,omitzero"`
	Port    param.Opt[int64]  `json:"port,omitzero"`
	Weight  param.Opt[int64]  `json:"weight,omitzero"`
	paramObj
}

func (r DNSRecordARecordValueParam) MarshalJSON() (data []byte, err error) {
	type shadow DNSRecordARecordValueParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DNSRecordARecordValueParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DNSRecordAaaaRecordParam struct {
	Type  string                          `json:"type,omitzero"`
	Value []DNSRecordAaaaRecordValueParam `json:"value,omitzero"`
	BaseDNSRecordParam
}

func (r DNSRecordAaaaRecordParam) MarshalJSON() (data []byte, err error) {
	type shadow struct {
		*DNSRecordAaaaRecordParam
		MarshalJSON bool `json:"-"` // Prevent inheriting [json.Marshaler] from the embedded field
	}
	return param.MarshalObject(r, shadow{&r, false})
}

// The property IP is required.
type DNSRecordAaaaRecordValueParam struct {
	IP string `json:"ip" api:"required" format:"ipv6"`
	// ISO 3166 alpha-2 country code
	Country param.Opt[string] `json:"country,omitzero"`
	Port    param.Opt[int64]  `json:"port,omitzero"`
	Weight  param.Opt[int64]  `json:"weight,omitzero"`
	paramObj
}

func (r DNSRecordAaaaRecordValueParam) MarshalJSON() (data []byte, err error) {
	type shadow DNSRecordAaaaRecordValueParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DNSRecordAaaaRecordValueParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DNSRecordNsRecordParam struct {
	Type  string                      `json:"type,omitzero"`
	Value DNSRecordNsRecordValueParam `json:"value,omitzero"`
	BaseDNSRecordParam
}

func (r DNSRecordNsRecordParam) MarshalJSON() (data []byte, err error) {
	type shadow struct {
		*DNSRecordNsRecordParam
		MarshalJSON bool `json:"-"` // Prevent inheriting [json.Marshaler] from the embedded field
	}
	return param.MarshalObject(r, shadow{&r, false})
}

// The property Host is required.
type DNSRecordNsRecordValueParam struct {
	Host string `json:"host" api:"required" format:"hostname"`
	paramObj
}

func (r DNSRecordNsRecordValueParam) MarshalJSON() (data []byte, err error) {
	type shadow DNSRecordNsRecordValueParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DNSRecordNsRecordValueParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DNSRecordTxtRecordParam struct {
	Type  string              `json:"type,omitzero"`
	Value TxtRecordValueParam `json:"value,omitzero"`
	BaseDNSRecordParam
}

func (r DNSRecordTxtRecordParam) MarshalJSON() (data []byte, err error) {
	type shadow struct {
		*DNSRecordTxtRecordParam
		MarshalJSON bool `json:"-"` // Prevent inheriting [json.Marshaler] from the embedded field
	}
	return param.MarshalObject(r, shadow{&r, false})
}

type DNSRecordCnameRecordParam struct {
	Type  string                         `json:"type,omitzero"`
	Value DNSRecordCnameRecordValueParam `json:"value,omitzero"`
	BaseDNSRecordParam
}

func (r DNSRecordCnameRecordParam) MarshalJSON() (data []byte, err error) {
	type shadow struct {
		*DNSRecordCnameRecordParam
		MarshalJSON bool `json:"-"` // Prevent inheriting [json.Marshaler] from the embedded field
	}
	return param.MarshalObject(r, shadow{&r, false})
}

// The properties Host, HostHeader are required.
type DNSRecordCnameRecordValueParam struct {
	// Any of "source", "dest".
	HostHeader string `json:"host_header,omitzero" api:"required"`
	// A fully-qualified domain name (FQDN)
	Host string           `json:"host" api:"required" format:"hostname"`
	Port param.Opt[int64] `json:"port,omitzero"`
	paramObj
}

func (r DNSRecordCnameRecordValueParam) MarshalJSON() (data []byte, err error) {
	type shadow DNSRecordCnameRecordValueParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DNSRecordCnameRecordValueParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[DNSRecordCnameRecordValueParam](
		"host_header", "source", "dest",
	)
}

type DNSRecordAnameRecordParam struct {
	Type  string                         `json:"type,omitzero"`
	Value DNSRecordAnameRecordValueParam `json:"value,omitzero"`
	BaseDNSRecordParam
}

func (r DNSRecordAnameRecordParam) MarshalJSON() (data []byte, err error) {
	type shadow struct {
		*DNSRecordAnameRecordParam
		MarshalJSON bool `json:"-"` // Prevent inheriting [json.Marshaler] from the embedded field
	}
	return param.MarshalObject(r, shadow{&r, false})
}

// The properties HostHeader, Location are required.
type DNSRecordAnameRecordValueParam struct {
	// Any of "source", "dest".
	HostHeader string `json:"host_header,omitzero" api:"required"`
	// A fully-qualified domain name (FQDN)
	Location string           `json:"location" api:"required" format:"hostname"`
	Port     param.Opt[int64] `json:"port,omitzero"`
	paramObj
}

func (r DNSRecordAnameRecordValueParam) MarshalJSON() (data []byte, err error) {
	type shadow DNSRecordAnameRecordValueParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DNSRecordAnameRecordValueParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[DNSRecordAnameRecordValueParam](
		"host_header", "source", "dest",
	)
}

type DNSRecordMxRecordParam struct {
	Type  string                      `json:"type,omitzero"`
	Value DNSRecordMxRecordValueParam `json:"value,omitzero"`
	BaseDNSRecordParam
}

func (r DNSRecordMxRecordParam) MarshalJSON() (data []byte, err error) {
	type shadow struct {
		*DNSRecordMxRecordParam
		MarshalJSON bool `json:"-"` // Prevent inheriting [json.Marshaler] from the embedded field
	}
	return param.MarshalObject(r, shadow{&r, false})
}

// The properties Host, Priority are required.
type DNSRecordMxRecordValueParam struct {
	Priority param.Opt[int64] `json:"priority,omitzero" api:"required"`
	Host     string           `json:"host" api:"required" format:"hostname"`
	paramObj
}

func (r DNSRecordMxRecordValueParam) MarshalJSON() (data []byte, err error) {
	type shadow DNSRecordMxRecordValueParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DNSRecordMxRecordValueParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DNSRecordSrvRecordParam struct {
	Type  string                       `json:"type,omitzero"`
	Value DNSRecordSrvRecordValueParam `json:"value,omitzero"`
	BaseDNSRecordParam
}

func (r DNSRecordSrvRecordParam) MarshalJSON() (data []byte, err error) {
	type shadow struct {
		*DNSRecordSrvRecordParam
		MarshalJSON bool `json:"-"` // Prevent inheriting [json.Marshaler] from the embedded field
	}
	return param.MarshalObject(r, shadow{&r, false})
}

// The properties Port, Target are required.
type DNSRecordSrvRecordValueParam struct {
	Port     param.Opt[int64] `json:"port,omitzero" api:"required"`
	Target   string           `json:"target" api:"required" format:"hostname"`
	Priority param.Opt[int64] `json:"priority,omitzero"`
	Weight   param.Opt[int64] `json:"weight,omitzero"`
	paramObj
}

func (r DNSRecordSrvRecordValueParam) MarshalJSON() (data []byte, err error) {
	type shadow DNSRecordSrvRecordValueParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DNSRecordSrvRecordValueParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DNSRecordSpfRecordParam struct {
	Type  string              `json:"type,omitzero"`
	Value TxtRecordValueParam `json:"value,omitzero"`
	BaseDNSRecordParam
}

func (r DNSRecordSpfRecordParam) MarshalJSON() (data []byte, err error) {
	type shadow struct {
		*DNSRecordSpfRecordParam
		MarshalJSON bool `json:"-"` // Prevent inheriting [json.Marshaler] from the embedded field
	}
	return param.MarshalObject(r, shadow{&r, false})
}

type DNSRecordDkimRecordParam struct {
	Type  string              `json:"type,omitzero"`
	Value TxtRecordValueParam `json:"value,omitzero"`
	BaseDNSRecordParam
}

func (r DNSRecordDkimRecordParam) MarshalJSON() (data []byte, err error) {
	type shadow struct {
		*DNSRecordDkimRecordParam
		MarshalJSON bool `json:"-"` // Prevent inheriting [json.Marshaler] from the embedded field
	}
	return param.MarshalObject(r, shadow{&r, false})
}

type DNSRecordPtrRecordParam struct {
	Type  string                       `json:"type,omitzero"`
	Value DNSRecordPtrRecordValueParam `json:"value,omitzero"`
	BaseDNSRecordParam
}

func (r DNSRecordPtrRecordParam) MarshalJSON() (data []byte, err error) {
	type shadow struct {
		*DNSRecordPtrRecordParam
		MarshalJSON bool `json:"-"` // Prevent inheriting [json.Marshaler] from the embedded field
	}
	return param.MarshalObject(r, shadow{&r, false})
}

type DNSRecordPtrRecordValueParam struct {
	Domain param.Opt[string] `json:"domain,omitzero" format:"hostname"`
	paramObj
}

func (r DNSRecordPtrRecordValueParam) MarshalJSON() (data []byte, err error) {
	type shadow DNSRecordPtrRecordValueParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DNSRecordPtrRecordValueParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DNSRecordTlsaRecordParam struct {
	Type  string                        `json:"type,omitzero"`
	Value DNSRecordTlsaRecordValueParam `json:"value,omitzero"`
	BaseDNSRecordParam
}

func (r DNSRecordTlsaRecordParam) MarshalJSON() (data []byte, err error) {
	type shadow struct {
		*DNSRecordTlsaRecordParam
		MarshalJSON bool `json:"-"` // Prevent inheriting [json.Marshaler] from the embedded field
	}
	return param.MarshalObject(r, shadow{&r, false})
}

// The properties Certificate, MatchingType, Selector, Usage are required.
type DNSRecordTlsaRecordValueParam struct {
	Certificate  string `json:"certificate" api:"required"`
	MatchingType string `json:"matching_type" api:"required"`
	Selector     string `json:"selector" api:"required"`
	Usage        string `json:"usage" api:"required"`
	paramObj
}

func (r DNSRecordTlsaRecordValueParam) MarshalJSON() (data []byte, err error) {
	type shadow DNSRecordTlsaRecordValueParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DNSRecordTlsaRecordValueParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DNSRecordCaaRecordParam struct {
	Type  string                       `json:"type,omitzero"`
	Value DNSRecordCaaRecordValueParam `json:"value,omitzero"`
	BaseDNSRecordParam
}

func (r DNSRecordCaaRecordParam) MarshalJSON() (data []byte, err error) {
	type shadow struct {
		*DNSRecordCaaRecordParam
		MarshalJSON bool `json:"-"` // Prevent inheriting [json.Marshaler] from the embedded field
	}
	return param.MarshalObject(r, shadow{&r, false})
}

// The properties Tag, Value are required.
type DNSRecordCaaRecordValueParam struct {
	// Any of "issuewild", "issue", "iodef".
	Tag string `json:"tag,omitzero" api:"required"`
	// Should be a valid domain
	Value string `json:"value" api:"required"`
	paramObj
}

func (r DNSRecordCaaRecordValueParam) MarshalJSON() (data []byte, err error) {
	type shadow DNSRecordCaaRecordValueParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DNSRecordCaaRecordValueParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[DNSRecordCaaRecordValueParam](
		"tag", "issuewild", "issue", "iodef",
	)
}

// DNSRecordGenericUnion contains all possible properties and values from
// [DNSRecordGenericDNSRecordGenericArrayValue],
// [DNSRecordGenericDNSRecordGenericObjectValue].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type DNSRecordGenericUnion struct {
	// This field is from variant [DNSRecordGenericDNSRecordGenericArrayValue],
	// [DNSRecordGenericDNSRecordGenericObjectValue].
	ID string `json:"id"`
	// This field is from variant [DNSRecordGenericDNSRecordGenericArrayValue],
	// [DNSRecordGenericDNSRecordGenericObjectValue].
	Cloud bool `json:"cloud"`
	// This field is from variant [DNSRecordGenericDNSRecordGenericArrayValue],
	// [DNSRecordGenericDNSRecordGenericObjectValue].
	CreatedAt time.Time `json:"created_at"`
	// This field is from variant [DNSRecordGenericDNSRecordGenericArrayValue],
	// [DNSRecordGenericDNSRecordGenericObjectValue].
	IPFilterMode BaseDNSRecordIPFilterMode `json:"ip_filter_mode"`
	// This field is from variant [DNSRecordGenericDNSRecordGenericArrayValue],
	// [DNSRecordGenericDNSRecordGenericObjectValue].
	IsProtected bool `json:"is_protected"`
	// This field is from variant [DNSRecordGenericDNSRecordGenericArrayValue],
	// [DNSRecordGenericDNSRecordGenericObjectValue].
	Name string `json:"name"`
	// This field is from variant [DNSRecordGenericDNSRecordGenericArrayValue],
	// [DNSRecordGenericDNSRecordGenericObjectValue].
	Ttl int64 `json:"ttl"`
	// This field is from variant [DNSRecordGenericDNSRecordGenericArrayValue],
	// [DNSRecordGenericDNSRecordGenericObjectValue].
	UpdatedAt time.Time `json:"updated_at"`
	// This field is from variant [DNSRecordGenericDNSRecordGenericArrayValue],
	// [DNSRecordGenericDNSRecordGenericObjectValue].
	UpstreamHTTPS BaseDNSRecordUpstreamHTTPS `json:"upstream_https"`
	// This field is from variant [DNSRecordGenericDNSRecordGenericArrayValue],
	// [DNSRecordGenericDNSRecordGenericObjectValue].
	Usage []string `json:"usage"`
	Type  string   `json:"type"`
	// This field is a union of [[]any], [any]
	Value DNSRecordGenericUnionValue `json:"value"`
	JSON  struct {
		ID            respjson.Field
		Cloud         respjson.Field
		CreatedAt     respjson.Field
		IPFilterMode  respjson.Field
		IsProtected   respjson.Field
		Name          respjson.Field
		Ttl           respjson.Field
		UpdatedAt     respjson.Field
		UpstreamHTTPS respjson.Field
		Usage         respjson.Field
		Type          respjson.Field
		Value         respjson.Field
		raw           string
	} `json:"-"`
}

func (u DNSRecordGenericUnion) AsDNSRecordGenericDNSRecordGenericArrayValue() (v DNSRecordGenericDNSRecordGenericArrayValue) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u DNSRecordGenericUnion) AsDNSRecordGenericDNSRecordGenericObjectValue() (v DNSRecordGenericDNSRecordGenericObjectValue) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u DNSRecordGenericUnion) RawJSON() string { return u.JSON.raw }

func (r *DNSRecordGenericUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// DNSRecordGenericUnionValue is an implicit subunion of [DNSRecordGenericUnion].
// DNSRecordGenericUnionValue provides convenient access to the sub-properties of
// the union.
//
// For type safety it is recommended to directly use a variant of the
// [DNSRecordGenericUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfAnyArray OfDNSRecordGenericDNSRecordGenericObjectValueValue]
type DNSRecordGenericUnionValue struct {
	// This field will be present if the value is a [[]any] instead of an object.
	OfAnyArray []any `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfDNSRecordGenericDNSRecordGenericObjectValueValue any `json:",inline"`
	JSON                                               struct {
		OfAnyArray                                         respjson.Field
		OfDNSRecordGenericDNSRecordGenericObjectValueValue respjson.Field
		raw                                                string
	} `json:"-"`
}

func (r *DNSRecordGenericUnionValue) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DNSRecordGenericDNSRecordGenericArrayValue struct {
	Type  string `json:"type"`
	Value []any  `json:"value"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	BaseDNSRecord
}

// Returns the unmodified JSON received from the API
func (r DNSRecordGenericDNSRecordGenericArrayValue) RawJSON() string { return r.JSON.raw }
func (r *DNSRecordGenericDNSRecordGenericArrayValue) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DNSRecordGenericDNSRecordGenericObjectValue struct {
	Type  string `json:"type"`
	Value any    `json:"value"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	BaseDNSRecord
}

// Returns the unmodified JSON received from the API
func (r DNSRecordGenericDNSRecordGenericObjectValue) RawJSON() string { return r.JSON.raw }
func (r *DNSRecordGenericDNSRecordGenericObjectValue) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DNSRecordResponse struct {
	Data DNSRecordGenericUnion `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	DataWithMessage
}

// Returns the unmodified JSON received from the API
func (r DNSRecordResponse) RawJSON() string { return r.JSON.raw }
func (r *DNSRecordResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property Text is required.
type TxtRecordValueParam struct {
	Text string `json:"text" api:"required"`
	paramObj
}

func (r TxtRecordValueParam) MarshalJSON() (data []byte, err error) {
	type shadow TxtRecordValueParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TxtRecordValueParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DNSRecordGetResponse struct {
	Data DNSRecordGenericUnion `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	DataResponse
}

// Returns the unmodified JSON received from the API
func (r DNSRecordGetResponse) RawJSON() string { return r.JSON.raw }
func (r *DNSRecordGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DNSRecordListResponse struct {
	Data []DNSRecordGenericUnion `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	Paginated
}

// Returns the unmodified JSON received from the API
func (r DNSRecordListResponse) RawJSON() string { return r.JSON.raw }
func (r *DNSRecordListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DNSRecordDeleteResponse struct {
	Message string `json:"message"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Message     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DNSRecordDeleteResponse) RawJSON() string { return r.JSON.raw }
func (r *DNSRecordDeleteResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DNSRecordImportResponse struct {
	Message string `json:"message"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Message     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DNSRecordImportResponse) RawJSON() string { return r.JSON.raw }
func (r *DNSRecordImportResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DNSRecordNewParams struct {
	DNSRecord DNSRecordUnionParam
	paramObj
}

func (r DNSRecordNewParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.DNSRecord)
}
func (r *DNSRecordNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DNSRecordGetParams struct {
	Domain string `path:"domain" api:"required" format:"hostname" json:"-"`
	paramObj
}

type DNSRecordUpdateParams struct {
	Domain    string `path:"domain" api:"required" format:"hostname" json:"-"`
	DNSRecord DNSRecordUnionParam
	paramObj
}

func (r DNSRecordUpdateParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.DNSRecord)
}
func (r *DNSRecordUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DNSRecordListParams struct {
	// Set the desired page number
	Page param.Opt[int64] `query:"page,omitzero" json:"-"`
	// Set how many items returned per page
	PerPage param.Opt[int64] `query:"per_page,omitzero" json:"-"`
	// Search term
	Search param.Opt[string] `query:"search,omitzero" json:"-"`
	// Type of a dns record. To filter multiple types separate them using a comma
	Type param.Opt[string] `query:"type,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [DNSRecordListParams]'s query parameters as `url.Values`.
func (r DNSRecordListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type DNSRecordDeleteParams struct {
	Domain string `path:"domain" api:"required" format:"hostname" json:"-"`
	paramObj
}

type DNSRecordImportParams struct {
	FZoneFile io.Reader `json:"f_zone_file,omitzero" format:"binary"`
	paramObj
}

func (r DNSRecordImportParams) MarshalMultipart() (data []byte, contentType string, err error) {
	buf := bytes.NewBuffer(nil)
	writer := multipart.NewWriter(buf)
	err = apiform.MarshalRoot(r, writer)
	if err == nil {
		err = apiform.WriteExtras(writer, r.ExtraFields())
	}
	if err != nil {
		writer.Close()
		return nil, "", err
	}
	err = writer.Close()
	if err != nil {
		return nil, "", err
	}
	return buf.Bytes(), writer.FormDataContentType(), nil
}

type DNSRecordToggleCloudParams struct {
	Domain string `path:"domain" api:"required" format:"hostname" json:"-"`
	Cloud  bool   `json:"cloud" api:"required"`
	paramObj
}

func (r DNSRecordToggleCloudParams) MarshalJSON() (data []byte, err error) {
	type shadow DNSRecordToggleCloudParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DNSRecordToggleCloudParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
