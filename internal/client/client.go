// Package client provides HTTP client functionality for the VergeCloud API.
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Client represents the VergeCloud API client
type Client struct {
	BaseURL    *url.URL
	Token      string
	HTTPClient *http.Client
}

// NewClient creates a new VergeCloud API client
func NewClient(endpoint, token string) (*Client, error) {
	if endpoint == "" {
		return nil, fmt.Errorf("endpoint cannot be empty")
	}
	if token == "" {
		return nil, fmt.Errorf("token cannot be empty")
	}

	baseURL, err := url.Parse(endpoint)
	if err != nil {
		return nil, fmt.Errorf("invalid endpoint URL: %w", err)
	}

	return &Client{
		BaseURL: baseURL,
		Token:   token,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}, nil
}

// makeRequest performs an HTTP request to the VergeCloud API
func (c *Client) makeRequest(ctx context.Context, method, path string, body interface{}) (*http.Response, error) {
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
func (c *Client) prepareRequestBody(ctx context.Context, method, path string, body interface{}) (io.Reader, error) {
	if body == nil {
		return nil, nil
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request body: %w", err)
	}

	// Log request body for debugging (without sensitive data)
	tflog.Debug(ctx, "API request body", map[string]interface{}{
		"method": method,
		"path":   path,
		"body":   string(jsonBody),
	})

	return bytes.NewBuffer(jsonBody), nil
}

// createRequest creates and configures an HTTP request with proper headers.
func (c *Client) createRequest(ctx context.Context, method, url string, body io.Reader) (*http.Request, error) {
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
func (c *Client) executeRequest(ctx context.Context, req *http.Request, url string) (*http.Response, error) {
	// Log request details
	tflog.Debug(ctx, "Making API request", map[string]interface{}{
		"method": req.Method,
		"url":    url,
	})

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		tflog.Error(ctx, "API request failed", map[string]interface{}{
			"error": err.Error(),
			"url":   url,
		})
		return nil, fmt.Errorf("request failed: %w", err)
	}

	// Log response details
	tflog.Debug(ctx, "API response received", map[string]interface{}{
		"status_code": resp.StatusCode,
		"status":      resp.Status,
	})

	// Check for API errors
	if resp.StatusCode >= 400 {
		return nil, c.handleErrorResponse(ctx, resp)
	}

	return resp, nil
}

// handleErrorResponse processes error responses from the API.
func (c *Client) handleErrorResponse(ctx context.Context, resp *http.Response) error {
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			tflog.Warn(ctx, "Failed to close response body", map[string]interface{}{
				"error": closeErr.Error(),
			})
		}
	}()

	var apiErr APIError
	if err := json.NewDecoder(resp.Body).Decode(&apiErr); err != nil {
		// If we can't decode the error, create a generic one
		apiErr = APIError{
			StatusCode: resp.StatusCode,
			Message:    resp.Status,
		}
	}
	apiErr.StatusCode = resp.StatusCode

	tflog.Error(ctx, "API error response", map[string]interface{}{
		"status_code": apiErr.StatusCode,
		"message":     apiErr.Message,
		"detail":      apiErr.Detail,
	})

	return &apiErr
}

// Get performs a GET request
func (c *Client) Get(ctx context.Context, path string, result interface{}) error {
	resp, err := c.makeRequest(ctx, "GET", path, nil)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			tflog.Warn(ctx, "Failed to close response body", map[string]interface{}{
				"error": closeErr.Error(),
			})
		}
	}()

	if result != nil {
		if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}
	}

	return nil
}

// Post performs a POST request
func (c *Client) Post(ctx context.Context, path string, body interface{}, result interface{}) error {
	resp, err := c.makeRequest(ctx, "POST", path, body)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			tflog.Warn(ctx, "Failed to close response body", map[string]interface{}{
				"error": closeErr.Error(),
			})
		}
	}()

	if result != nil {
		if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}
	}

	return nil
}

// Put performs a PUT request
func (c *Client) Put(ctx context.Context, path string, body interface{}, result interface{}) error {
	resp, err := c.makeRequest(ctx, "PUT", path, body)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			tflog.Warn(ctx, "Failed to close response body", map[string]interface{}{
				"error": closeErr.Error(),
			})
		}
	}()

	if result != nil {
		if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}
	}

	return nil
}

// Delete performs a DELETE request
func (c *Client) Delete(ctx context.Context, path string) error {
	resp, err := c.makeRequest(ctx, "DELETE", path, nil)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			tflog.Warn(ctx, "Failed to close response body", map[string]interface{}{
				"error": closeErr.Error(),
			})
		}
	}()

	return nil
}

// BuildPath builds a path with parameters replaced
func (c *Client) BuildPath(pathTemplate string, params map[string]string) string {
	path := pathTemplate
	for key, value := range params {
		path = strings.ReplaceAll(path, "{"+key+"}", value)
	}
	return path
}

// IsNotFoundError checks if an error is a 404 Not Found error
func (c *Client) IsNotFoundError(err error) bool {
	if apiErr, ok := err.(*APIError); ok {
		return apiErr.StatusCode == 404
	}
	return false
}
