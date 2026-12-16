package ssl

import (
	"encoding/json"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/sources/cdn/client"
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
// returns is replaced by the response value, and an omitted or null key clears the
// attribute so drift is reported instead of hidden behind stale state. Write-only
// attributes the GET never returns are left alone.
//
// keepConfigured is set by the refresh that follows a create/update, where a value
// the practitioner configured must survive both the server's JSON normalisation
// and a key the response omits; a plain read passes false so drift stays visible.
func (m *SslModel) FromReadMap(c map[string]interface{}, keepConfigured bool) {
	if v, ok := c["fingerprint_status"].(bool); ok {
		m.FingerprintStatus = types.BoolValue(v)
	} else if !keepConfigured || m.FingerprintStatus.IsUnknown() {
		m.FingerprintStatus = types.BoolNull()
	}
	if v, ok := c["ssl_status"].(bool); ok {
		m.SslStatus = types.BoolValue(v)
	} else if !keepConfigured || m.SslStatus.IsUnknown() {
		m.SslStatus = types.BoolNull()
	}
	if v, ok := c["certificate_mode"].(string); ok {
		m.CertificateMode = types.StringValue(v)
	} else if !keepConfigured || m.CertificateMode.IsUnknown() {
		m.CertificateMode = types.StringNull()
	}
	if v, ok := c["tls_version"].(string); ok {
		m.TlsVersion = types.StringValue(v)
	} else if !keepConfigured || m.TlsVersion.IsUnknown() {
		m.TlsVersion = types.StringNull()
	}
	if v, ok := c["hsts_status"].(bool); ok {
		m.HstsStatus = types.BoolValue(v)
	} else if !keepConfigured || m.HstsStatus.IsUnknown() {
		m.HstsStatus = types.BoolNull()
	}
	if v, ok := c["quic_status"].(bool); ok {
		m.QuicStatus = types.BoolValue(v)
	} else if !keepConfigured || m.QuicStatus.IsUnknown() {
		m.QuicStatus = types.BoolNull()
	}
	if v, ok := c["verify_sni"].(bool); ok {
		m.VerifySni = types.BoolValue(v)
	} else if !keepConfigured || m.VerifySni.IsUnknown() {
		m.VerifySni = types.BoolNull()
	}
	if v, ok := c["hsts_max_age"].(string); ok {
		m.HstsMaxAge = types.StringValue(v)
	} else if !keepConfigured || m.HstsMaxAge.IsUnknown() {
		m.HstsMaxAge = types.StringNull()
	}
	if v, ok := c["hsts_subdomain"].(bool); ok {
		m.HstsSubdomain = types.BoolValue(v)
	} else if !keepConfigured || m.HstsSubdomain.IsUnknown() {
		m.HstsSubdomain = types.BoolNull()
	}
	if v, ok := c["hsts_preload"].(bool); ok {
		m.HstsPreload = types.BoolValue(v)
	} else if !keepConfigured || m.HstsPreload.IsUnknown() {
		m.HstsPreload = types.BoolNull()
	}
	if v, ok := c["https_redirect"].(bool); ok {
		m.HttpsRedirect = types.BoolValue(v)
	} else if !keepConfigured || m.HttpsRedirect.IsUnknown() {
		m.HttpsRedirect = types.BoolNull()
	}
	if v, ok := c["replace_http"].(bool); ok {
		m.ReplaceHttp = types.BoolValue(v)
	} else if !keepConfigured || m.ReplaceHttp.IsUnknown() {
		m.ReplaceHttp = types.BoolNull()
	}
	if v, ok := c["certificate_key_type"].(string); ok {
		m.CertificateKeyType = types.StringValue(v)
	} else if !keepConfigured || m.CertificateKeyType.IsUnknown() {
		m.CertificateKeyType = types.StringNull()
	}
	if keepConfigured && !m.Certificates.IsNull() && !m.Certificates.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else {
		// Equivalent JSON keeps the current value; a genuinely different one shows as drift.
		m.Certificates = client.JSONString(m.Certificates, c["certificates"])
	}
	if keepConfigured && !m.Orders.IsNull() && !m.Orders.IsUnknown() {
		// Configured JSON kept verbatim; replacing it with the server's
		// normalised form would produce a permanent diff.
	} else {
		// Equivalent JSON keeps the current value; a genuinely different one shows as drift.
		m.Orders = client.JSONString(m.Orders, c["orders"])
	}
}

// keepPlanned restores every value that was known in the plan after a write and its
// refresh: Terraform requires applied values to equal planned ones. Unknown values,
// nested ones too, take the applied value's (see client.KeepKnown).
func (m *SslModel) keepPlanned(planned *SslModel) {
	m.FingerprintStatus = client.KeepKnown(planned.FingerprintStatus, m.FingerprintStatus).(types.Bool)
	m.SslStatus = client.KeepKnown(planned.SslStatus, m.SslStatus).(types.Bool)
	m.CertificateMode = client.KeepKnown(planned.CertificateMode, m.CertificateMode).(types.String)
	m.TlsVersion = client.KeepKnown(planned.TlsVersion, m.TlsVersion).(types.String)
	m.HstsStatus = client.KeepKnown(planned.HstsStatus, m.HstsStatus).(types.Bool)
	m.QuicStatus = client.KeepKnown(planned.QuicStatus, m.QuicStatus).(types.Bool)
	m.VerifySni = client.KeepKnown(planned.VerifySni, m.VerifySni).(types.Bool)
	m.HstsMaxAge = client.KeepKnown(planned.HstsMaxAge, m.HstsMaxAge).(types.String)
	m.HstsSubdomain = client.KeepKnown(planned.HstsSubdomain, m.HstsSubdomain).(types.Bool)
	m.HstsPreload = client.KeepKnown(planned.HstsPreload, m.HstsPreload).(types.Bool)
	m.HttpsRedirect = client.KeepKnown(planned.HttpsRedirect, m.HttpsRedirect).(types.Bool)
	m.ReplaceHttp = client.KeepKnown(planned.ReplaceHttp, m.ReplaceHttp).(types.Bool)
	m.CertificateKeyType = client.KeepKnown(planned.CertificateKeyType, m.CertificateKeyType).(types.String)
	m.Certificates = client.KeepKnown(planned.Certificates, m.Certificates).(types.String)
	m.Orders = client.KeepKnown(planned.Orders, m.Orders).(types.String)
	m.Certificate = client.KeepKnown(planned.Certificate, m.Certificate).(types.String)
	m.Domain = client.KeepKnown(planned.Domain, m.Domain).(types.String)
}
