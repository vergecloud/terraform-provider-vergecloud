package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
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
	Token      string
	Username   string
	Password   string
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
	req.Header.Set("Accept", "application/json")

	// Authentication
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	} else if c.ApiKey != "" {
		req.Header.Set("X-API-Key", c.ApiKey)
	} else if c.Username != "" {
		req.SetBasicAuth(c.Username, c.Password)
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

// DecodeObject decodes an (optionally enveloped) response body into a JSON object.
// An array response must hold at most one object, which is returned. An empty
// body, null or empty array yields a nil map, so the caller decides whether
// absence is acceptable.
func DecodeObject(body []byte) (map[string]interface{}, error) {
	body = Unwrap(body)
	if len(bytes.TrimSpace(body)) == 0 {
		return nil, nil
	}
	var v interface{}
	if err := json.Unmarshal(body, &v); err != nil {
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
