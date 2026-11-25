package ssl

import (
	"encoding/json"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// SslModel is the Terraform model for ssl.
type SslModel struct {
	FingerprintStatus  types.Bool   `tfsdk:"fingerprint_status"`
	SslStatus          types.Bool   `tfsdk:"ssl_status"`
	CertificateMode    types.String `tfsdk:"certificate_mode"`
	TlsVersion         types.String `tfsdk:"tls_version"`
	HstsStatus         types.Bool   `tfsdk:"hsts_status"`
	QuicStatus         types.Bool   `tfsdk:"quic_status"`
	VerifySni          types.Bool   `tfsdk:"verify_sni"`
	HstsMaxAge         types.String `tfsdk:"hsts_max_age"`
	HstsSubdomain      types.Bool   `tfsdk:"hsts_subdomain"`
	HstsPreload        types.Bool   `tfsdk:"hsts_preload"`
	HttpsRedirect      types.Bool   `tfsdk:"https_redirect"`
	ReplaceHttp        types.Bool   `tfsdk:"replace_http"`
	CertificateKeyType types.String `tfsdk:"certificate_key_type"`
	Certificates       types.String `tfsdk:"certificates"`
	Orders             types.String `tfsdk:"orders"`
	Certificate        types.String `tfsdk:"certificate"`
	Domain             types.String `tfsdk:"domain"`
}

// ToBody builds the JSON request body; `value` is decoded from its JSON string.
// Invalid JSON in a jsonencode attribute is an error, never silently dropped.
func (m *SslModel) ToBody() (map[string]interface{}, error) {
	out := map[string]interface{}{}
	if !m.FingerprintStatus.IsNull() && !m.FingerprintStatus.IsUnknown() {
		out["fingerprint_status"] = m.FingerprintStatus.ValueBool()
	}
	if !m.SslStatus.IsNull() && !m.SslStatus.IsUnknown() {
		out["ssl_status"] = m.SslStatus.ValueBool()
	}
	if !m.TlsVersion.IsNull() && !m.TlsVersion.IsUnknown() {
		out["tls_version"] = m.TlsVersion.ValueString()
	}
	if !m.HstsStatus.IsNull() && !m.HstsStatus.IsUnknown() {
		out["hsts_status"] = m.HstsStatus.ValueBool()
	}
	if !m.QuicStatus.IsNull() && !m.QuicStatus.IsUnknown() {
		out["quic_status"] = m.QuicStatus.ValueBool()
	}
	if !m.VerifySni.IsNull() && !m.VerifySni.IsUnknown() {
		out["verify_sni"] = m.VerifySni.ValueBool()
	}
	if !m.HstsMaxAge.IsNull() && !m.HstsMaxAge.IsUnknown() {
		out["hsts_max_age"] = m.HstsMaxAge.ValueString()
	}
	if !m.HstsSubdomain.IsNull() && !m.HstsSubdomain.IsUnknown() {
		out["hsts_subdomain"] = m.HstsSubdomain.ValueBool()
	}
	if !m.HstsPreload.IsNull() && !m.HstsPreload.IsUnknown() {
		out["hsts_preload"] = m.HstsPreload.ValueBool()
	}
	if !m.HttpsRedirect.IsNull() && !m.HttpsRedirect.IsUnknown() {
		out["https_redirect"] = m.HttpsRedirect.ValueBool()
	}
	if !m.ReplaceHttp.IsNull() && !m.ReplaceHttp.IsUnknown() {
		out["replace_http"] = m.ReplaceHttp.ValueBool()
	}
	if !m.CertificateKeyType.IsNull() && !m.CertificateKeyType.IsUnknown() {
		out["certificate_key_type"] = m.CertificateKeyType.ValueString()
	}
	if !m.Certificate.IsNull() && !m.Certificate.IsUnknown() {
		out["certificate"] = m.Certificate.ValueString()
	}
	return out, nil
}

// FromMap merges a write (create/update) response into the model. Write responses
// may be partial, so a configured `value` is kept rather than replaced by the
// server's normalized form; keys the response omits leave the model untouched.
func (m *SslModel) FromMap(c map[string]interface{}) {
	if v, ok := c["fingerprint_status"].(bool); ok {
		m.FingerprintStatus = types.BoolValue(v)
	} else if m.FingerprintStatus.IsUnknown() {
		m.FingerprintStatus = types.BoolNull()
	}
	if v, ok := c["ssl_status"].(bool); ok {
		m.SslStatus = types.BoolValue(v)
	} else if m.SslStatus.IsUnknown() {
		m.SslStatus = types.BoolNull()
	}
	if v, ok := c["certificate_mode"].(string); ok {
		m.CertificateMode = types.StringValue(v)
	} else if m.CertificateMode.IsUnknown() {
		m.CertificateMode = types.StringNull()
	}
	if v, ok := c["tls_version"].(string); ok {
		m.TlsVersion = types.StringValue(v)
	} else if m.TlsVersion.IsUnknown() {
		m.TlsVersion = types.StringNull()
	}
	if v, ok := c["hsts_status"].(bool); ok {
		m.HstsStatus = types.BoolValue(v)
	} else if m.HstsStatus.IsUnknown() {
		m.HstsStatus = types.BoolNull()
	}
	if v, ok := c["quic_status"].(bool); ok {
		m.QuicStatus = types.BoolValue(v)
	} else if m.QuicStatus.IsUnknown() {
		m.QuicStatus = types.BoolNull()
	}
	if v, ok := c["verify_sni"].(bool); ok {
		m.VerifySni = types.BoolValue(v)
	} else if m.VerifySni.IsUnknown() {
		m.VerifySni = types.BoolNull()
	}
	if v, ok := c["hsts_max_age"].(string); ok {
		m.HstsMaxAge = types.StringValue(v)
	} else if m.HstsMaxAge.IsUnknown() {
		m.HstsMaxAge = types.StringNull()
	}
	if v, ok := c["hsts_subdomain"].(bool); ok {
		m.HstsSubdomain = types.BoolValue(v)
	} else if m.HstsSubdomain.IsUnknown() {
		m.HstsSubdomain = types.BoolNull()
	}
	if v, ok := c["hsts_preload"].(bool); ok {
		m.HstsPreload = types.BoolValue(v)
	} else if m.HstsPreload.IsUnknown() {
		m.HstsPreload = types.BoolNull()
	}
	if v, ok := c["https_redirect"].(bool); ok {
		m.HttpsRedirect = types.BoolValue(v)
	} else if m.HttpsRedirect.IsUnknown() {
		m.HttpsRedirect = types.BoolNull()
	}
	if v, ok := c["replace_http"].(bool); ok {
		m.ReplaceHttp = types.BoolValue(v)
	} else if m.ReplaceHttp.IsUnknown() {
		m.ReplaceHttp = types.BoolNull()
	}
	if v, ok := c["certificate_key_type"].(string); ok {
		m.CertificateKeyType = types.StringValue(v)
	} else if m.CertificateKeyType.IsUnknown() {
		m.CertificateKeyType = types.StringNull()
	}
	if v, ok := c["certificates"]; ok {
		if m.Certificates.IsNull() || m.Certificates.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.Certificates = types.StringValue(string(b))
			}
		}
	} else if m.Certificates.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.Certificates = types.StringNull()
	}
	if v, ok := c["orders"]; ok {
		if m.Orders.IsNull() || m.Orders.IsUnknown() {
			if b, err := json.Marshal(v); err == nil {
				m.Orders = types.StringValue(string(b))
			}
		}
	} else if m.Orders.IsUnknown() {
		// No value can be derived for a computed attribute the response omits;
		// leaving it unknown would fail the apply if no read refresh follows.
		m.Orders = types.StringNull()
	}
	if v, ok := c["certificate"].(string); ok {
		m.Certificate = types.StringValue(v)
	} else if m.Certificate.IsUnknown() {
		m.Certificate = types.StringNull()
	}
}

// FromReadMap applies an authoritative GET response: every attribute the API
// owns is replaced by the response value, and an omitted or null key clears the
// attribute so drift is reported instead of hidden behind stale state.
//
// keepConfiguredJSON is set by the refresh that follows a create/update, where a
// JSON attribute the practitioner configured must survive the server's
// normalisation; a plain read passes false so drift stays visible.
func (m *SslModel) FromReadMap(c map[string]interface{}, keepConfiguredJSON bool) {
	if v, ok := c["fingerprint_status"].(bool); ok {
		m.FingerprintStatus = types.BoolValue(v)
	} else {
		m.FingerprintStatus = types.BoolNull()
	}
	if v, ok := c["ssl_status"].(bool); ok {
		m.SslStatus = types.BoolValue(v)
	} else {
		m.SslStatus = types.BoolNull()
	}
	if v, ok := c["certificate_mode"].(string); ok {
		m.CertificateMode = types.StringValue(v)
	} else {
		m.CertificateMode = types.StringNull()
	}
	if v, ok := c["tls_version"].(string); ok {
		m.TlsVersion = types.StringValue(v)
	} else {
		m.TlsVersion = types.StringNull()
	}
	if v, ok := c["hsts_status"].(bool); ok {
		m.HstsStatus = types.BoolValue(v)
	} else {
		m.HstsStatus = types.BoolNull()
	}
	if v, ok := c["quic_status"].(bool); ok {
		m.QuicStatus = types.BoolValue(v)
	} else {
		m.QuicStatus = types.BoolNull()
	}
	if v, ok := c["verify_sni"].(bool); ok {
		m.VerifySni = types.BoolValue(v)
	} else {
		m.VerifySni = types.BoolNull()
	}
	if v, ok := c["hsts_max_age"].(string); ok {
		m.HstsMaxAge = types.StringValue(v)
	} else {
		m.HstsMaxAge = types.StringNull()
	}
	if v, ok := c["hsts_subdomain"].(bool); ok {
		m.HstsSubdomain = types.BoolValue(v)
	} else {
		m.HstsSubdomain = types.BoolNull()
	}
	if v, ok := c["hsts_preload"].(bool); ok {
		m.HstsPreload = types.BoolValue(v)
	} else {
		m.HstsPreload = types.BoolNull()
	}
	if v, ok := c["https_redirect"].(bool); ok {
		m.HttpsRedirect = types.BoolValue(v)
	} else {
		m.HttpsRedirect = types.BoolNull()
	}
	if v, ok := c["replace_http"].(bool); ok {
		m.ReplaceHttp = types.BoolValue(v)
	} else {
		m.ReplaceHttp = types.BoolNull()
	}
	if v, ok := c["certificate_key_type"].(string); ok {
		m.CertificateKeyType = types.StringValue(v)
	} else {
		m.CertificateKeyType = types.StringNull()
	}
	if keepConfiguredJSON && !m.Certificates.IsNull() && !m.Certificates.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else if v, ok := c["certificates"]; ok && v != nil {
		if b, err := json.Marshal(v); err == nil {
			// Keep the current value when it is the same JSON written differently
			// (whitespace, key order); a genuinely different value shows as drift.
			var cur interface{}
			same := !m.Certificates.IsNull() && !m.Certificates.IsUnknown() &&
				json.Unmarshal([]byte(m.Certificates.ValueString()), &cur) == nil
			if same {
				cb, _ := json.Marshal(cur)
				same = string(cb) == string(b)
			}
			if !same {
				m.Certificates = types.StringValue(string(b))
			}
		}
	} else {
		m.Certificates = types.StringNull()
	}
	if keepConfiguredJSON && !m.Orders.IsNull() && !m.Orders.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else if v, ok := c["orders"]; ok && v != nil {
		if b, err := json.Marshal(v); err == nil {
			// Keep the current value when it is the same JSON written differently
			// (whitespace, key order); a genuinely different value shows as drift.
			var cur interface{}
			same := !m.Orders.IsNull() && !m.Orders.IsUnknown() &&
				json.Unmarshal([]byte(m.Orders.ValueString()), &cur) == nil
			if same {
				cb, _ := json.Marshal(cur)
				same = string(cb) == string(b)
			}
			if !same {
				m.Orders = types.StringValue(string(b))
			}
		}
	} else {
		m.Orders = types.StringNull()
	}
	if v, ok := c["certificate"].(string); ok {
		m.Certificate = types.StringValue(v)
	} else {
		m.Certificate = types.StringNull()
	}
}
