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

	var reqBody io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewBuffer(jsonBody)

		// Log request body for debugging (without sensitive data)
		tflog.Debug(ctx, "API request body", map[string]interface{}{
			"method": method,
			"path":   path,
			"body":   string(jsonBody),
		})
	}

	req, err := http.NewRequestWithContext(ctx, method, u.String(), reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "terraform-provider-vergecloud")

	// Log request details
	tflog.Debug(ctx, "Making API request", map[string]interface{}{
		"method": method,
		"url":    u.String(),
	})

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		tflog.Error(ctx, "API request failed", map[string]interface{}{
			"error": err.Error(),
			"url":   u.String(),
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
		defer resp.Body.Close()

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

		return nil, &apiErr
	}

	return resp, nil
}

// Get performs a GET request
func (c *Client) Get(ctx context.Context, path string, result interface{}) error {
	resp, err := c.makeRequest(ctx, "GET", path, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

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
	defer resp.Body.Close()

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
	defer resp.Body.Close()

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
	defer resp.Body.Close()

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
