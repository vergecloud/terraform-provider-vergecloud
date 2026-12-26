package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"reflect"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// APIError is a non-2xx HTTP response returned by DoRequest.
type APIError struct {
	StatusCode int
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("API error (status %d): %s", e.StatusCode, e.Body)
}

// Client is the API client used to interact with the API.
type Client struct {
	BaseURL    string
	HTTPClient *http.Client
	ApiKey     string
}

// NewClient creates a new API client with the given base URL.
func NewClient(baseURL string) *Client {
	return &Client{
		BaseURL:    baseURL,
		HTTPClient: &http.Client{},
	}
}

// ProviderConfig is the contract this source needs from the provider's
// ProviderData. internal/provider/provider.go (hand-maintained) passes a value
// implementing it, so each source builds its own client without the provider
// importing any source package.
type ProviderConfig interface {
	ProviderEndpoint() string
	ProviderAPIKey() string
}

// FromProviderData builds a Client from the provider data Terraform passes to
// every resource and data source Configure method.
func FromProviderData(providerData interface{}) (*Client, error) {
	cfg, ok := providerData.(ProviderConfig)
	if !ok {
		return nil, fmt.Errorf("expected client.ProviderConfig, got: %T", providerData)
	}

	c := NewClient(cfg.ProviderEndpoint())
	c.ApiKey = cfg.ProviderAPIKey()

	return c, nil
}

// DoRequest executes an HTTP request and returns the response body.
func (c *Client) DoRequest(ctx context.Context, method, path string, body interface{}) ([]byte, error) {
	var reqBody io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("error marshaling request body: %w", err)
		}
		reqBody = bytes.NewBuffer(jsonBody)
	}

	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(c.BaseURL, "/")+"/cdn/v1"+path, reqBody)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return c.do(req)
}

// DoMultipart sends fields as multipart/form-data. Keys listed in files are sent
// as file parts whose content is the (string) value; the rest are form fields.
func (c *Client) DoMultipart(ctx context.Context, method, path string, fields map[string]interface{}, files ...string) ([]byte, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for k, v := range fields {
		if slices.Contains(files, k) {
			content := []byte(fmt.Sprint(v))
			h := make(textproto.MIMEHeader)
			h.Set("Content-Disposition", fmt.Sprintf(`form-data; name=%q; filename=%q`, k, k))
			h.Set("Content-Type", http.DetectContentType(content))
			part, err := w.CreatePart(h)
			if err != nil {
				return nil, err
			}
			if _, err := part.Write(content); err != nil {
				return nil, err
			}
			continue
		}
		switch reflect.ValueOf(v).Kind() {
		case reflect.Map, reflect.Slice, reflect.Array, reflect.Struct:
			// Objects/arrays go as JSON parts.
			b, err := json.Marshal(v)
			if err != nil {
				return nil, fmt.Errorf("error marshaling form field %s: %w", k, err)
			}
			h := make(textproto.MIMEHeader)
			h.Set("Content-Disposition", fmt.Sprintf(`form-data; name=%q`, k))
			h.Set("Content-Type", "application/json")
			part, err := w.CreatePart(h)
			if err != nil {
				return nil, err
			}
			if _, err := part.Write(b); err != nil {
				return nil, err
			}
		default:
			if err := w.WriteField(k, fmt.Sprint(v)); err != nil {
				return nil, err
			}
		}
	}
	if err := w.Close(); err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(c.BaseURL, "/")+"/cdn/v1"+path, &buf)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	return c.do(req)
}

func (c *Client) do(req *http.Request) ([]byte, error) {
	req.Header.Set("Accept", "application/json")

	// Authentication: the provider configures an API key.
	if c.ApiKey != "" {
		req.Header.Set("X-API-Key", c.ApiKey)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error making request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &APIError{StatusCode: resp.StatusCode, Body: string(respBody)}
	}

	return respBody, nil
}

// IsNotFound reports whether err is an HTTP 404 returned by DoRequest.
func IsNotFound(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound
}

// Unwrap returns the "data" member of a {"data": ..., "message": ...} envelope,
// or the body unchanged when it has no such member.
func Unwrap(body []byte) []byte {
	var env struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(body, &env); err != nil || len(env.Data) == 0 {
		return body
	}
	return env.Data
}

// Int64 reads a number decoded by DecodeObject without going through float64.
func Int64(v interface{}) (int64, bool) {
	switch n := v.(type) {
	case json.Number:
		if i, err := n.Int64(); err == nil {
			return i, true
		}
		if f, err := n.Float64(); err == nil {
			return int64(f), true
		}
	case float64:
		return int64(n), true
	}
	return 0, false
}

// Float64 reads a number decoded by DecodeObject.
func Float64(v interface{}) (float64, bool) {
	switch n := v.(type) {
	case json.Number:
		if f, err := n.Float64(); err == nil {
			return f, true
		}
	case float64:
		return n, true
	}
	return 0, false
}

// DecodeObject decodes a response body into a JSON object, first unwrapping a
// {"data": ...} envelope when unwrap is set. An array response must hold at most
// one object, which is returned. An empty body, null or empty array yields a nil
// map, so the caller decides whether absence is acceptable.
func DecodeObject(body []byte, unwrap bool) (map[string]interface{}, error) {
	if unwrap {
		body = Unwrap(body)
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return nil, nil
	}
	// UseNumber keeps integers beyond 2^53 exact; read them with Int64/Float64.
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	var v interface{}
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	if arr, ok := v.([]interface{}); ok {
		if len(arr) > 1 {
			return nil, fmt.Errorf("expected a single object, the API returned %d", len(arr))
		}
		if len(arr) == 0 {
			return nil, nil
		}
		v = arr[0]
	}
	if v == nil {
		return nil, nil
	}
	obj, ok := v.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("expected a JSON object, got %T", v)
	}
	return obj, nil
}

// JSONString maps an API value to a jsonencode-style string attribute. The current
// value is kept when it encodes the same JSON (only formatting or key order differ),
// so a configured value shows no permanent diff; a nil value is null.
func JSONString(cur types.String, v interface{}) types.String {
	b, err := json.Marshal(v)
	if err != nil || string(b) == "null" {
		return types.StringNull()
	}
	if !cur.IsNull() && !cur.IsUnknown() {
		dec := json.NewDecoder(strings.NewReader(cur.ValueString()))
		dec.UseNumber()
		var c interface{}
		if dec.Decode(&c) == nil {
			if cb, _ := json.Marshal(c); string(cb) == string(b) {
				return cur
			}
		}
	}
	return types.StringValue(string(b))
}

// KeepKnown returns planned where it is known, so applied values equal planned
// ones, with each unknown descendant taken from got (the applied value) at the
// same place, or null when got has none: no unknown may reach state. An unknown
// planned value itself is replaced by got.
func KeepKnown(planned, got attr.Value) attr.Value {
	if planned.IsUnknown() {
		return got
	}
	return keepKnown(planned, got)
}

func keepKnown(planned, got attr.Value) attr.Value {
	ctx := context.Background()
	if planned.IsUnknown() {
		if got == nil || got.IsUnknown() {
			return fromAPI(planned.Type(ctx), nil, nil, false, "", Paths{})
		}
		return got
	}
	switch p := planned.(type) {
	case types.List:
		if p.IsNull() {
			return p
		}
		var ge []attr.Value
		if g, ok := got.(types.List); ok {
			ge = g.Elements()
		}
		elems := make([]attr.Value, len(p.Elements()))
		for i, e := range p.Elements() {
			var g attr.Value
			if i < len(ge) {
				g = ge[i]
			}
			elems[i] = keepKnown(e, g)
		}
		return types.ListValueMust(p.ElementType(ctx), elems)
	case types.Object:
		if p.IsNull() {
			return p
		}
		var ga map[string]attr.Value
		if g, ok := got.(types.Object); ok {
			ga = g.Attributes()
		}
		attrs := make(map[string]attr.Value, len(p.Attributes()))
		for k, e := range p.Attributes() {
			attrs[k] = keepKnown(e, ga[k])
		}
		return types.ObjectValueMust(p.AttributeTypes(ctx), attrs)
	}
	return planned
}

// Paths names typed-value children by dotted path (list levels skipped).
type Paths struct {
	JSON      []string // jsonencode text, sent as the JSON it encodes
	WriteOnly []string // never returned by a read; state keeps the configured value
}

// ToAPI converts a typed (list/object) attribute value into its JSON request form.
// Null and unknown object children are omitted, so the API applies its defaults.
func ToAPI(v attr.Value, p Paths) (interface{}, error) {
	return toAPI(v, "", p.JSON)
}

func toAPI(v attr.Value, path string, jsonPaths []string) (interface{}, error) {
	if v.IsNull() || v.IsUnknown() {
		return nil, nil
	}
	switch x := v.(type) {
	case types.String:
		if slices.Contains(jsonPaths, path) {
			var raw json.RawMessage
			if err := json.Unmarshal([]byte(x.ValueString()), &raw); err != nil {
				return nil, fmt.Errorf("%s: invalid JSON: %w", path, err)
			}
			return raw, nil
		}
		return x.ValueString(), nil
	case types.Int64:
		return x.ValueInt64(), nil
	case types.Float64:
		return x.ValueFloat64(), nil
	case types.Bool:
		return x.ValueBool(), nil
	case types.List:
		out := make([]interface{}, 0, len(x.Elements()))
		for _, e := range x.Elements() {
			ev, err := toAPI(e, path, jsonPaths)
			if err != nil {
				return nil, err
			}
			out = append(out, ev)
		}
		return out, nil
	case types.Object:
		out := map[string]interface{}{}
		for k, e := range x.Attributes() {
			if e.IsNull() || e.IsUnknown() {
				continue
			}
			ev, err := toAPI(e, joinPath(path, k), jsonPaths)
			if err != nil {
				return nil, err
			}
			out[k] = ev
		}
		return out, nil
	}
	return nil, fmt.Errorf("unsupported value type %T", v)
}

// FromAPI maps an API value (as decoded by DecodeObject) to a value of type t,
// taking only the children t declares: keys the server adds (ids, timestamps)
// cannot cause drift. A missing or null value is null, unless keep is set and cur
// holds a known value at that place, which is then kept (see FromReadMap's
// keepConfigured). Strings at p.JSON keep cur when it encodes the same JSON;
// p.WriteOnly values always keep cur.
func FromAPI(t attr.Type, cur attr.Value, v interface{}, keep bool, p Paths) attr.Value {
	return fromAPI(t, cur, v, keep, "", p)
}

func fromAPI(t attr.Type, cur attr.Value, v interface{}, keep bool, path string, p Paths) attr.Value {
	jsonPaths := p.JSON
	known := cur != nil && !cur.IsNull() && !cur.IsUnknown()
	if known && slices.Contains(p.WriteOnly, path) {
		return cur
	}
	if keep && known {
		// Kept values may still hold unknown children (unset Optional+Computed
		// ones); they are resolved below instead of reaching state.
		switch c := cur.(type) {
		case types.List:
			// A response list of another length (defaulted or dropped elements)
			// must not replace the known planned one: match it element by element.
			// Response elements fill the planned positions they reach; extras are dropped.
			if vs, ok := v.([]interface{}); !ok || len(vs) != len(c.Elements()) {
				out := make([]interface{}, len(c.Elements()))
				copy(out, vs)
				v = out
			}
		case types.Object:
			if v == nil {
				v = map[string]interface{}{}
			}
		default:
			// A known scalar was set by config: keep it, the server may normalize it.
			return cur
		}
	}
	switch tt := t.(type) {
	case types.ListType:
		vs, ok := v.([]interface{})
		if !ok {
			return types.ListNull(tt.ElemType)
		}
		var curElems []attr.Value
		if c, ok := cur.(types.List); ok {
			curElems = c.Elements()
		}
		// On a read, writeOnly children are carried over only from the prior element
		// that reads back identically apart from them, not from the one at the same
		// index: a reordered or shortened list must not move a secret to another element.
		matchWO := !keep && slices.ContainsFunc(p.WriteOnly, func(w string) bool {
			return path == "" || strings.HasPrefix(w, path+".")
		})
		elems := make([]attr.Value, len(vs))
		used := make([]bool, len(curElems)) // each prior element is matched at most once
		for i, e := range vs {
			var ce attr.Value
			if matchWO {
				for j, c := range curElems {
					if !used[j] && fromAPI(tt.ElemType, c, e, false, path, p).Equal(c) {
						ce, used[j] = c, true
						break
					}
				}
			} else if i < len(curElems) {
				ce = curElems[i]
			}
			elems[i] = fromAPI(tt.ElemType, ce, e, keep, path, p)
		}
		return types.ListValueMust(tt.ElemType, elems)
	case types.ObjectType:
		obj, ok := v.(map[string]interface{})
		if !ok {
			return types.ObjectNull(tt.AttrTypes)
		}
		var curAttrs map[string]attr.Value
		if c, ok := cur.(types.Object); ok {
			curAttrs = c.Attributes()
		}
		attrs := make(map[string]attr.Value, len(tt.AttrTypes))
		for k, ct := range tt.AttrTypes {
			attrs[k] = fromAPI(ct, curAttrs[k], obj[k], keep, joinPath(path, k), p)
		}
		return types.ObjectValueMust(tt.AttrTypes, attrs)
	}
	switch {
	case t.Equal(types.Int64Type):
		if n, ok := Int64(v); ok {
			return types.Int64Value(n)
		}
		return types.Int64Null()
	case t.Equal(types.Float64Type):
		if n, ok := Float64(v); ok {
			return types.Float64Value(n)
		}
		return types.Float64Null()
	case t.Equal(types.BoolType):
		if b, ok := v.(bool); ok {
			return types.BoolValue(b)
		}
		return types.BoolNull()
	}
	if slices.Contains(jsonPaths, path) {
		c, _ := cur.(types.String)
		return JSONString(c, v)
	}
	switch s := v.(type) {
	case string:
		return types.StringValue(s)
	case json.Number:
		return types.StringValue(s.String())
	}
	return types.StringNull()
}

// Variant returns the `value` of an API object whose `type` is typ, or nil, so that
// only the attribute of the object's own type reads it.
func Variant(c map[string]interface{}, typ string) interface{} {
	if t, _ := c["type"].(string); t != typ {
		return nil
	}
	return c["value"]
}

// CheckVariant reports a config whose variant attributes (values, by `type` value)
// do not match typ: exactly the attribute named names[typ] must be set. Unknown
// values are not checked yet.
func CheckVariant(typ types.String, values map[string]attr.Value, names map[string]string) error {
	for t, v := range values {
		if !v.IsNull() && !v.IsUnknown() && !typ.IsUnknown() && t != typ.ValueString() {
			return fmt.Errorf("%s is set but type is %q", names[t], typ.ValueString())
		}
	}
	if typ.IsNull() || typ.IsUnknown() {
		return nil
	}
	v, ok := values[typ.ValueString()]
	if !ok {
		return fmt.Errorf("unsupported type %q", typ.ValueString())
	}
	if v.IsNull() {
		return fmt.Errorf("type %q requires %s", typ.ValueString(), names[typ.ValueString()])
	}
	return nil
}

// UpgradeVariantState converts a state saved while a variant body's `value` was a
// jsonencode string (schema version 0) to schema t: the value moves to the attribute
// names[type], its children at paths[type].JSON re-encoded as the jsonencode text they
// are stored as. Keys t lacks (the old `value`, server-added children) are dropped.
func UpgradeVariantState(raw []byte, t tftypes.Type, names map[string]string, paths map[string]Paths) (tftypes.Value, error) {
	var s map[string]json.RawMessage
	if err := json.Unmarshal(raw, &s); err != nil {
		return tftypes.Value{}, err
	}
	var typ, val string
	_ = json.Unmarshal(s["type"], &typ)
	_ = json.Unmarshal(s["value"], &val)
	if name, ok := names[typ]; ok && val != "" {
		dec := json.NewDecoder(strings.NewReader(val))
		dec.UseNumber()
		var v interface{}
		if err := dec.Decode(&v); err != nil {
			return tftypes.Value{}, fmt.Errorf("value: invalid JSON: %w", err)
		}
		if _, err := dec.Token(); err != io.EOF {
			return tftypes.Value{}, fmt.Errorf("value: invalid JSON: trailing content")
		}
		b, err := json.Marshal(encodeJSONPaths(v, "", paths[typ].JSON))
		if err != nil {
			return tftypes.Value{}, err
		}
		s[name] = b
	}
	b, err := json.Marshal(s)
	if err != nil {
		return tftypes.Value{}, err
	}
	return tftypes.ValueFromJSONWithOpts(b, t, tftypes.ValueFromJSONOpts{IgnoreUndefinedAttributes: true})
}

// encodeJSONPaths replaces each value at jsonPaths (dotted, list levels skipped, as in
// Paths) with its JSON text, the form a jsonencode string attribute holds.
func encodeJSONPaths(v interface{}, path string, jsonPaths []string) interface{} {
	if path != "" && slices.Contains(jsonPaths, path) {
		if v == nil {
			return nil
		}
		b, _ := json.Marshal(v)
		return string(b)
	}
	switch x := v.(type) {
	case []interface{}:
		for i, e := range x {
			x[i] = encodeJSONPaths(e, path, jsonPaths)
		}
	case map[string]interface{}:
		for k, e := range x {
			x[k] = encodeJSONPaths(e, joinPath(path, k), jsonPaths)
		}
	}
	return v
}

func joinPath(path, k string) string {
	if path == "" {
		return k
	}
	return path + "." + k
}

// DecodeOne decodes a response holding one object, or an array of exactly one,
// into out, first unwrapping a {"data": ...} envelope when unwrap is set. found is
// false for an empty body, null or an empty array, leaving out untouched.
func DecodeOne(body []byte, unwrap bool, out interface{}) (found bool, err error) {
	if unwrap {
		body = Unwrap(body)
	}
	body = bytes.TrimSpace(body)
	if len(body) == 0 || bytes.Equal(body, []byte("null")) {
		return false, nil
	}
	if body[0] == '[' {
		var items []json.RawMessage
		if err := json.Unmarshal(body, &items); err != nil {
			return false, err
		}
		if len(items) > 1 {
			return false, fmt.Errorf("expected a single object, the API returned %d", len(items))
		}
		if len(items) == 0 {
			return false, nil
		}
		body = bytes.TrimSpace(items[0])
		if bytes.Equal(body, []byte("null")) {
			return false, nil
		}
	}
	return true, json.Unmarshal(body, out)
}
