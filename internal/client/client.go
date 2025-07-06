// Package client provides HTTP client functionality for the VergeCloud API.
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// HTTP client configuration constants.
const (
	// DefaultHTTPTimeout is the default timeout for HTTP requests.
	DefaultHTTPTimeout = 30 * time.Second
	// HTTPErrorStatusThreshold is the minimum status code considered an error.
	HTTPErrorStatusThreshold = 400
)

// Client represents the VergeCloud API client.
type Client struct {
	BaseURL    *url.URL
	HTTPClient *http.Client
	Token      string
}

// NewClient creates a new VergeCloud API client.
func NewClient(endpoint, token string) (*Client, error) {
	if endpoint == "" {
		return nil, errors.New("endpoint cannot be empty")
	}

	if token == "" {
		return nil, errors.New("token cannot be empty")
	}

	baseURL, err := url.Parse(endpoint)
	if err != nil {
		return nil, fmt.Errorf("invalid endpoint URL: %w", err)
	}

	return &Client{
		BaseURL: baseURL,
		Token:   token,
		HTTPClient: &http.Client{
			Timeout: DefaultHTTPTimeout,
		},
	}, nil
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
		err := json.NewDecoder(resp.Body).Decode(result)
		if err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}
	}

	return nil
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
		err := json.NewDecoder(resp.Body).Decode(result)
		if err != nil {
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
		err := json.NewDecoder(resp.Body).Decode(result)
		if err != nil {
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
		escapedValue := url.PathEscape(value)
		path = strings.ReplaceAll(path, "{"+key+"}", escapedValue)
	}

	return path
}

// IsNotFoundError checks if an error is a 404 Not Found error.
func (c *Client) IsNotFoundError(err error) bool {
	apiErr := &APIError{}
	if errors.As(err, &apiErr) {
		return apiErr.StatusCode == http.StatusNotFound
	}

	return false
}

// makeRequest performs an HTTP request to the VergeCloud API.
func (c *Client) makeRequest(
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

	// Set headers
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "terraform-provider-vergecloud")

	return req, nil
}

// executeRequest performs the HTTP request and handles the response.
func (c *Client) executeRequest(
	ctx context.Context,
	req *http.Request,
	url string,
) (*http.Response, error) {
	// Log request details
	tflog.Debug(
		ctx, "Making API request", map[string]any{
			"method": req.Method,
			"url":    url,
		},
	)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		tflog.Error(
			ctx, "API request failed", map[string]any{
				"error": err.Error(),
				"url":   url,
			},
		)

		return nil, fmt.Errorf("request failed: %w", err)
	}

	// Log response details
	tflog.Debug(
		ctx, "API response received", map[string]any{
			"status_code": resp.StatusCode,
			"status":      resp.Status,
		},
	)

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

	var apiErr APIError

	err := json.NewDecoder(resp.Body).Decode(&apiErr)
	if err != nil {
		// If we can't decode the error, create a generic one
		apiErr = APIError{
			StatusCode: resp.StatusCode,
			Message:    resp.Status,
		}
	}

	apiErr.StatusCode = resp.StatusCode

	tflog.Error(
		ctx, "API error response", map[string]any{
			"status_code": apiErr.StatusCode,
			"message":     apiErr.Message,
			"detail":      apiErr.Detail,
		},
	)

	return &apiErr
}
