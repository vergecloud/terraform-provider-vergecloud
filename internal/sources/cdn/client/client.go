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

	"github.com/hashicorp/terraform-plugin-framework/types"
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
