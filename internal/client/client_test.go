package client_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
)

func TestNewClient(t *testing.T) {
	tests := getNewClientTestCases()

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				c, err := client.NewClient(tt.endpoint, tt.apiKey)

				if tt.expectError {
					validateExpectedError(t, err)
					return
				}

				validateSuccessfulClient(t, c, err, tt.endpoint, tt.apiKey)
			},
		)
	}
}

// getNewClientTestCases returns test cases for NewClient function.
func getNewClientTestCases() []struct {
	name        string
	endpoint    string
	apiKey      string
	expectError bool
} {
	return []struct {
		name        string
		endpoint    string
		apiKey      string
		expectError bool
	}{
		{
			name:        "valid client creation",
			endpoint:    "https://api.example.com",
			apiKey:      "test-api-key",
			expectError: false,
		},
		{
			name:        "empty endpoint",
			endpoint:    "",
			apiKey:      "test-api-key",
			expectError: true,
		},
		{
			name:        "empty api key",
			endpoint:    "https://api.example.com",
			apiKey:      "",
			expectError: true,
		},
		{
			name:        "invalid URL",
			endpoint:    "://invalid-url",
			apiKey:      "test-api-key",
			expectError: true,
		},
	}
}

// validateExpectedError checks that an error occurred when expected.
func validateExpectedError(t *testing.T, err error) {
	if err == nil {
		t.Error("expected error but got none")
	}
}

// validateSuccessfulClient validates a successfully created client.
func validateSuccessfulClient(t *testing.T, c *client.Client, err error, endpoint, apiKey string) {
	if err != nil {
		t.Errorf("unexpected error: %v", err)
		return
	}

	if c == nil {
		t.Error("expected client but got nil")
		return
	}

	validateClientProperties(t, c, endpoint, apiKey)
}

// validateClientProperties checks that client properties are set correctly.
func validateClientProperties(t *testing.T, client *client.Client, endpoint, apiKey string) {
	if client.APIKey != apiKey {
		t.Errorf("expected API key %s, got %s", apiKey, client.APIKey)
	}

	expectedURL, err := url.Parse(endpoint)
	if err != nil {
		t.Fatalf("failed to parse endpoint URL: %v", err)
	}

	if client.BaseURL.String() != expectedURL.String() {
		t.Errorf("expected base URL %s, got %s", expectedURL.String(), client.BaseURL.String())
	}

	if client.HTTPClient.Timeout != 30*time.Second {
		t.Errorf("expected timeout 30s, got %v", client.HTTPClient.Timeout)
	}
}

func TestClient_Get(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				// Check method
				if r.Method != http.MethodGet {
					t.Errorf("expected GET method, got %s", r.Method)
				}

				// Check headers
				if r.Header.Get("X-API-Key") != "test-api-key" {
					t.Errorf(
						"expected X-API-Key header 'test-api-key', got %s",
						r.Header.Get("X-API-Key"),
					)
				}

				if r.Header.Get("Content-Type") != "application/json" {
					t.Errorf(
						"expected Content-Type 'application/json', got %s",
						r.Header.Get("Content-Type"),
					)
				}

				// Return test response
				response := map[string]string{"message": "success"}

				w.Header().Set("Content-Type", "application/json")

				err := json.NewEncoder(w).Encode(response)
				if err != nil {
					t.Errorf("Failed to encode response: %v", err)
				}
			},
		),
	)
	defer server.Close()

	c, err := client.NewClient(server.URL, "test-api-key")
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	var result map[string]string

	err = c.Get(context.Background(), "/test", &result)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if result["message"] != "success" {
		t.Errorf("expected message 'success', got %s", result["message"])
	}
}

func TestClient_Post(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				// Check method
				if r.Method != http.MethodPost {
					t.Errorf("expected POST method, got %s", r.Method)
				}

				// Check request body
				var requestBody map[string]string

				err := json.NewDecoder(r.Body).Decode(&requestBody)
				if err != nil {
					t.Errorf("failed to decode request body: %v", err)
				}

				if requestBody["name"] != "test" {
					t.Errorf("expected name 'test', got %s", requestBody["name"])
				}

				// Return test response
				response := map[string]string{"id": "123", "name": "test"}

				w.Header().Set("Content-Type", "application/json")

				err = json.NewEncoder(w).Encode(response)
				if err != nil {
					t.Errorf("Failed to encode response: %v", err)
				}
			},
		),
	)
	defer server.Close()

	c, err := client.NewClient(server.URL, "test-api-key")
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	requestData := map[string]string{"name": "test"}

	var result map[string]string

	err = c.Post(context.Background(), "/test", requestData, &result)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if result["id"] != "123" {
		t.Errorf("expected id '123', got %s", result["id"])
	}
}

func TestClient_Put(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				// Check method
				if r.Method != http.MethodPut {
					t.Errorf("expected PUT method, got %s", r.Method)
				}

				// Return test response
				response := map[string]string{"updated": "true"}

				w.Header().Set("Content-Type", "application/json")

				err := json.NewEncoder(w).Encode(response)
				if err != nil {
					t.Errorf("Failed to encode response: %v", err)
				}
			},
		),
	)
	defer server.Close()

	c, err := client.NewClient(server.URL, "test-api-key")
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	requestData := map[string]string{"name": "updated"}

	var result map[string]string

	err = c.Put(context.Background(), "/test", requestData, &result)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if result["updated"] != "true" {
		t.Errorf("expected updated 'true', got %s", result["updated"])
	}
}

func TestClient_Delete(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				// Check method
				if r.Method != http.MethodDelete {
					t.Errorf("expected DELETE method, got %s", r.Method)
				}

				w.WriteHeader(http.StatusNoContent)
			},
		),
	)
	defer server.Close()

	c, err := client.NewClient(server.URL, "test-api-key")
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	err = c.Delete(context.Background(), "/test")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestClient_DeleteError(t *testing.T) {
	// Create a test server that returns an internal server error
	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				// Check method
				if r.Method != http.MethodDelete {
					t.Errorf("expected DELETE method, got %s", r.Method)
				}

				w.WriteHeader(http.StatusInternalServerError)

				response := client.APIError{
					StatusCode: http.StatusInternalServerError,
					Message:    "Internal Server Error",
				}

				err := json.NewEncoder(w).Encode(response)
				if err != nil {
					t.Errorf("Failed to encode response: %v", err)
				}
			},
		),
	)
	defer server.Close()

	c, err := client.NewClient(server.URL, "test-api-key")
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	err = c.Delete(context.Background(), "/test")
	if err == nil {
		t.Error("expected error but got none")
		return
	}

	apiErr := &client.APIError{}

	ok := errors.As(err, &apiErr)
	if !ok {
		t.Errorf("expected APIError, got %T", err)
		return
	}

	if apiErr.StatusCode != http.StatusInternalServerError {
		t.Errorf(
			"expected status code %d, got %d",
			http.StatusInternalServerError,
			apiErr.StatusCode,
		)
	}
}

func TestClient_BuildPath(t *testing.T) {
	c, err := client.NewClient("https://api.example.com", "test-api-key")
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	tests := []struct {
		name     string
		template string
		params   map[string]string
		expected string
	}{
		{
			name:     "simple replacement",
			template: "/cdn/v1/domains/{domain}",
			params:   map[string]string{"domain": "example.com"},
			expected: "/cdn/v1/domains/example.com",
		},
		{
			name:     "multiple replacements",
			template: "/cdn/v1/domains/{domain}/records/{id}",
			params:   map[string]string{"domain": "example.com", "id": "123"},
			expected: "/cdn/v1/domains/example.com/records/123",
		},
		{
			name:     "no replacements",
			template: "/cdn/v1/domains",
			params:   map[string]string{},
			expected: "/cdn/v1/domains",
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				result := c.BuildPath(tt.template, tt.params)
				if result != tt.expected {
					t.Errorf("expected %s, got %s", tt.expected, result)
				}
			},
		)
	}
}

func TestClient_ErrorHandling(t *testing.T) {
	// Create a test server that returns an error
	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNotFound)

				response := client.APIError{
					StatusCode: 404,
					Message:    "Not Found",
					Detail:     "Resource not found",
				}

				err := json.NewEncoder(w).Encode(response)
				if err != nil {
					// In test context, we can't access t here, so we'll just log
					http.Error(w, "Failed to encode error response", http.StatusInternalServerError)
				}
			},
		),
	)
	defer server.Close()

	c, err := client.NewClient(server.URL, "test-api-key")
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	var result map[string]string

	err = c.Get(context.Background(), "/test", &result)
	if err == nil {
		t.Error("expected error but got none")
		return
	}

	apiErr := &client.APIError{}

	ok := errors.As(err, &apiErr)
	if !ok {
		t.Errorf("expected APIError, got %T", err)
		return
	}

	if apiErr.StatusCode != http.StatusNotFound {
		t.Errorf("expected status code 404, got %d", apiErr.StatusCode)
	}

	if apiErr.Message != "Not Found" {
		t.Errorf("expected message 'Not Found', got %s", apiErr.Message)
	}
}
