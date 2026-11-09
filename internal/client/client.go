// Package client provides HTTP client functionality for the VergeCloud API.
package client

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/hashicorp/terraform-plugin-log/tflog"
	cdn "github.com/vergecloud/cdn-go-sdk"
	"golang.org/x/time/rate"
)

// HTTP client configuration constants.
const (
	// DefaultHTTPTimeout is the default timeout for HTTP requests.
	DefaultHTTPTimeout = 30 * time.Second
	// HTTPErrorStatusThreshold is the minimum status code considered an error.
	HTTPErrorStatusThreshold = 400
	// DefaultRateLimit is the default rate limit (requests per second).
	DefaultRateLimit = 10
	// DefaultBurst is the default burst size for rate limiting.
	DefaultBurst = 20
	// CircuitBreakerFailureThreshold is the number of failures before opening the circuit.
	CircuitBreakerFailureThreshold = 5
	// CircuitBreakerTimeout is how long to wait before trying again after circuit opens.
	CircuitBreakerTimeout = 30 * time.Second
)

// CircuitBreakerState represents the state of the circuit breaker.
type CircuitBreakerState int

const (
	// CircuitBreakerClosed means requests are allowed through.
	CircuitBreakerClosed CircuitBreakerState = iota
	// CircuitBreakerOpen means requests are blocked.
	CircuitBreakerOpen
	// CircuitBreakerHalfOpen means testing if service is back up.
	CircuitBreakerHalfOpen
)

// CircuitBreaker implements the circuit breaker pattern.
type CircuitBreaker struct {
	mu           sync.RWMutex
	state        CircuitBreakerState
	failures     int
	lastFailTime time.Time
	threshold    int
	timeout      time.Duration
}

// NewCircuitBreaker creates a new circuit breaker.
func NewCircuitBreaker(threshold int, timeout time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		threshold: threshold,
		timeout:   timeout,
		state:     CircuitBreakerClosed,
	}
}

// Call executes the given function if the circuit breaker allows it.
func (cb *CircuitBreaker) Call(fn func() error) error {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	if cb.state == CircuitBreakerOpen {
		if time.Since(cb.lastFailTime) <= cb.timeout {
			return errors.New("circuit breaker is open")
		}

		cb.state = CircuitBreakerHalfOpen
	}

	err := fn()
	if err != nil {
		cb.failures++
		cb.lastFailTime = time.Now()
		if cb.failures >= cb.threshold {
			cb.state = CircuitBreakerOpen
		}
		return err
	}

	// Success - reset circuit breaker
	cb.failures = 0
	cb.state = CircuitBreakerClosed
	return nil
}

// Client represents the VergeCloud API client.
type Client struct {
	BaseURL        *url.URL
	HTTPClient     *http.Client
	APIKey         string
	RateLimiter    *rate.Limiter
	CircuitBreaker *CircuitBreaker
	RequestID      func() string
	sdk            *cdn.APIClient
}

// generateRequestID generates a unique request ID for correlation.
func generateRequestID() string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return ""
	}

	for i := range b {
		b[i] = charset[int(b[i])%len(charset)]
	}

	return string(b)
}

// NewClient creates a new VergeCloud API client.
func NewClient(endpoint, apiKey string) (*Client, error) {
	if endpoint == "" {
		return nil, errors.New("endpoint cannot be empty")
	}

	if apiKey == "" {
		return nil, errors.New("api key cannot be empty")
	}

	baseURL, err := url.Parse(endpoint)
	if err != nil {
		return nil, fmt.Errorf("invalid endpoint URL: %w", err)
	}

	httpClient := &http.Client{
		Timeout: DefaultHTTPTimeout,
	}

	return &Client{
		BaseURL:        baseURL,
		APIKey:         apiKey,
		HTTPClient:     httpClient,
		RateLimiter:    rate.NewLimiter(rate.Limit(DefaultRateLimit), DefaultBurst),
		CircuitBreaker: NewCircuitBreaker(CircuitBreakerFailureThreshold, CircuitBreakerTimeout),
		RequestID:      generateRequestID,
		sdk:            newSDKClient(baseURL, apiKey, httpClient),
	}, nil
}

// SDK returns the generated CDN API client.
func (c *Client) SDK() *cdn.APIClient {
	return c.sdk
}

func newSDKClient(baseURL *url.URL, apiKey string, httpClient *http.Client) *cdn.APIClient {
	cfg := cdn.NewConfiguration()
	cfg.HTTPClient = httpClient
	cfg.Servers = cdn.ServerConfigurations{{
		URL:         sdkServerURL(baseURL),
		Description: "Configured VergeCloud CDN API",
	}}
	cfg.AddDefaultHeader("X-API-Key", apiKey)

	return cdn.NewAPIClient(cfg)
}

func sdkServerURL(baseURL *url.URL) string {
	serverURL := strings.TrimRight(baseURL.String(), "/")
	if strings.HasSuffix(serverURL, "/cdn/v1") {
		return serverURL
	}

	return serverURL + "/cdn/v1"
}

func (c *Client) withAuth(ctx context.Context) context.Context {
	return context.WithValue(ctx, cdn.ContextAPIKeys, map[string]cdn.APIKey{
		"ApiKey": {Key: c.APIKey},
	})
}

// Get performs a GET request.
func (c *Client) Get(ctx context.Context, path string, result any) error {
	resp, err := c.makeRequest(ctx, "GET", path, nil)
	if err != nil {
		return err
	}

	defer func() {
		closeErr := resp.Body.Close()
		if closeErr != nil {
			tflog.Warn(
				ctx, "Failed to close response body", map[string]any{
					"error": closeErr.Error(),
				},
			)
		}
	}()

	if result != nil {
		if err := decodeJSONResponseBody(resp.Body, result); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}
	}

	return nil
}

// GetRaw performs a GET request and returns raw JSON bytes (avoids SDK schema parsing).
func (c *Client) GetRaw(ctx context.Context, path string) ([]byte, error) {
	resp, err := c.makeRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, err
	}

	defer func() {
		closeErr := resp.Body.Close()
		if closeErr != nil {
			tflog.Warn(
				ctx, "Failed to close response body", map[string]any{
					"error": closeErr.Error(),
				},
			)
		}
	}()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	return body, nil
}

// Post performs a POST request.
func (c *Client) Post(ctx context.Context, path string, body, result any) error {
	resp, err := c.makeRequest(ctx, "POST", path, body)
	if err != nil {
		return err
	}

	defer func() {
		closeErr := resp.Body.Close()
		if closeErr != nil {
			tflog.Warn(
				ctx, "Failed to close response body", map[string]any{
					"error": closeErr.Error(),
				},
			)
		}
	}()

	if result != nil {
		if err := decodeJSONResponseBody(resp.Body, result); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}
	}

	return nil
}

// Put performs a PUT request.
func (c *Client) Put(ctx context.Context, path string, body, result any) error {
	resp, err := c.makeRequest(ctx, "PUT", path, body)
	if err != nil {
		return err
	}

	defer func() {
		closeErr := resp.Body.Close()
		if closeErr != nil {
			tflog.Warn(
				ctx, "Failed to close response body", map[string]any{
					"error": closeErr.Error(),
				},
			)
		}
	}()

	if result != nil {
		if err := decodeJSONResponseBody(resp.Body, result); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}
	}

	return nil
}

// Patch performs a PATCH request.
func (c *Client) Patch(ctx context.Context, path string, body, result any) error {
	resp, err := c.makeRequest(ctx, "PATCH", path, body)
	if err != nil {
		return err
	}

	defer func() {
		closeErr := resp.Body.Close()
		if closeErr != nil {
			tflog.Warn(
				ctx, "Failed to close response body", map[string]any{
					"error": closeErr.Error(),
				},
			)
		}
	}()

	if result != nil {
		if err = decodeJSONResponseBody(resp.Body, result); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}
	}

	return nil
}

// Delete performs a DELETE request.
func (c *Client) Delete(ctx context.Context, path string) error {
	resp, err := c.makeRequest(ctx, "DELETE", path, nil)
	if err != nil {
		return err
	}

	defer func() {
		closeErr := resp.Body.Close()
		if closeErr != nil {
			tflog.Warn(
				ctx, "Failed to close response body", map[string]any{
					"error": closeErr.Error(),
				},
			)
		}
	}()

	return nil
}

// BuildPath builds a path with parameters replaced.
func (c *Client) BuildPath(pathTemplate string, params map[string]string) string {
	path := pathTemplate
	for key, value := range params {
		path = strings.ReplaceAll(path, "{"+key+"}", value)
	}

	return path
}

// BuildPathWithQuery builds a path with parameters and query string.
func (c *Client) BuildPathWithQuery(path string, queryParams map[string]string) string {
	if len(queryParams) == 0 {
		return path
	}

	u, err := url.Parse(path)
	if err != nil {
		return path
	}

	q := u.Query()
	for key, value := range queryParams {
		q.Set(key, value)
	}
	u.RawQuery = q.Encode()

	return u.String()
}

// IsNotFoundError checks if an error is a 404 Not Found error.
func (c *Client) IsNotFoundError(err error) bool {
	apiErr := &APIError{}
	if errors.As(err, &apiErr) {
		return apiErr.StatusCode == http.StatusNotFound
	}

	return false
}

// makeRequest performs an HTTP request to the VergeCloud API with rate limiting and circuit breaker.
func (c *Client) makeRequest(
	ctx context.Context,
	method, path string,
	body any,
) (*http.Response, error) {
	// Apply rate limiting
	if err := c.RateLimiter.Wait(ctx); err != nil {
		return nil, fmt.Errorf("rate limit wait failed: %w", err)
	}

	// Use circuit breaker pattern
	var resp *http.Response
	err := c.CircuitBreaker.Call(
		func() error {
			var callErr error
			resp, callErr = c.doRequest(ctx, method, path, body)
			return callErr
		},
	)

	return resp, err
}

// doRequest performs the actual HTTP request.
func (c *Client) doRequest(
	ctx context.Context,
	method, path string,
	body any,
) (*http.Response, error) {
	// Construct the full URL
	u, err := c.BaseURL.Parse(path)
	if err != nil {
		return nil, fmt.Errorf("invalid path: %w", err)
	}

	// Prepare request body
	reqBody, err := c.prepareRequestBody(ctx, method, path, body)
	if err != nil {
		return nil, err
	}

	// Create and configure request
	req, err := c.createRequest(ctx, method, u.String(), reqBody)
	if err != nil {
		return nil, err
	}

	// Execute request and handle response
	return c.executeRequest(ctx, req, u.String())
}

// prepareRequestBody marshals the request body and logs it for debugging.
func (c *Client) prepareRequestBody(
	ctx context.Context,
	method, path string,
	body any,
) (io.Reader, error) {
	if body == nil {
		return strings.NewReader(""), nil
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request body: %w", err)
	}

	// Log request body for debugging (without sensitive data)
	tflog.Debug(
		ctx, "API request body", map[string]any{
			"method": method,
			"path":   path,
			"body":   string(jsonBody),
		},
	)

	return bytes.NewBuffer(jsonBody), nil
}

// createRequest creates and configures an HTTP request with proper headers.
func (c *Client) createRequest(
	ctx context.Context,
	method, url string,
	body io.Reader,
) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Generate request ID for correlation
	requestID := c.RequestID()

	// Set headers
	req.Header["x-api-key"] = []string{c.APIKey}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Request-ID", requestID)

	return req, nil
}

// executeRequest performs the HTTP request and handles the response.
func (c *Client) executeRequest(
	ctx context.Context,
	req *http.Request,
	url string,
) (*http.Response, error) {
	requestID := req.Header.Get("X-Request-ID")

	// Log request details with correlation ID
	tflog.Debug(
		ctx, "Making API request", map[string]any{
			"method":     req.Method,
			"url":        url,
			"request_id": requestID,
		},
	)

	// Debug logging for request
	if dump, err := httputil.DumpRequestOut(req, true); err == nil {
		tflog.Debug(ctx, "Outgoing Request", map[string]any{
			"request": string(dump),
		})
	}

	startTime := time.Now()
	resp, err := c.HTTPClient.Do(req)
	duration := time.Since(startTime)

	if err != nil {
		tflog.Error(
			ctx, "API request failed", map[string]any{
				"error":      err.Error(),
				"url":        url,
				"request_id": requestID,
				"duration":   duration.String(),
			},
		)

		return nil, fmt.Errorf("request failed: %w", err)
	}

	// Log response details with timing
	tflog.Debug(
		ctx, "API response received", map[string]any{
			"status_code": resp.StatusCode,
			"request_id":  requestID,
			"duration":    duration.String(),
			"status":      resp.Status,
		},
	)

	// Debug logging for response
	if dump, err := httputil.DumpResponse(resp, true); err == nil {
		tflog.Debug(ctx, "Incoming Response", map[string]any{
			"response": string(dump),
		})
	}

	// Check for API errors
	if resp.StatusCode >= HTTPErrorStatusThreshold {
		return nil, c.handleErrorResponse(ctx, resp)
	}

	return resp, nil
}

// handleErrorResponse processes error responses from the API.
func (c *Client) handleErrorResponse(ctx context.Context, resp *http.Response) error {
	defer func() {
		closeErr := resp.Body.Close()
		if closeErr != nil {
			tflog.Warn(
				ctx, "Failed to close response body", map[string]any{
					"error": closeErr.Error(),
				},
			)
		}
	}()

	bodyBytes, readErr := io.ReadAll(resp.Body)
	if readErr != nil {
		return &APIError{
			StatusCode: resp.StatusCode,
			Message:    resp.Status,
			Detail:     fmt.Sprintf("read error body: %v", readErr),
			Headers:    resp.Header,
		}
	}

	apiErr := DecodeAPIErrorResponse(bodyBytes, resp.StatusCode)
	apiErr.Headers = resp.Header

	tflog.Error(
		ctx, "API error response", map[string]any{
			"status_code": apiErr.StatusCode,
			"message":     apiErr.Message,
			"detail":      apiErr.Detail,
		},
	)

	return &apiErr
}
