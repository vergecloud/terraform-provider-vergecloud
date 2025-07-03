package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

func TestNewClient(t *testing.T) {
	tests := getNewClientTestCases()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := NewClient(tt.endpoint, tt.token)

			if tt.expectError {
				validateExpectedError(t, err)
				return
			}

			validateSuccessfulClient(t, client, err, tt.endpoint, tt.token)
		})
	}
}

// getNewClientTestCases returns test cases for NewClient function.
func getNewClientTestCases() []struct {
	name        string
	endpoint    string
	token       string
	expectError bool
} {
	return []struct {
		name        string
		endpoint    string
		token       string
		expectError bool
	}{
		{
			name:        "valid client creation",
			endpoint:    "https://api.example.com",
			token:       "test-token",
			expectError: false,
		},
		{
			name:        "empty endpoint",
			endpoint:    "",
			token:       "test-token",
			expectError: true,
		},
		{
			name:        "empty token",
			endpoint:    "https://api.example.com",
			token:       "",
			expectError: true,
		},
		{
			name:        "invalid URL",
			endpoint:    "://invalid-url",
			token:       "test-token",
			expectError: true,
		},
	}
}

// validateExpectedError checks that an error occurred when expected.
func validateExpectedError(t *testing.T, err error) {
	if err == nil {
		t.Errorf("expected error but got none")
	}
}

// validateSuccessfulClient validates a successfully created client.
func validateSuccessfulClient(t *testing.T, client *Client, err error, endpoint, token string) {
	if err != nil {
		t.Errorf("unexpected error: %v", err)
		return
	}

	if client == nil {
		t.Errorf("expected client but got nil")
		return
	}

	validateClientProperties(t, client, endpoint, token)
}

// validateClientProperties checks that client properties are set correctly.
func validateClientProperties(t *testing.T, client *Client, endpoint, token string) {
	if client.Token != token {
		t.Errorf("expected token %s, got %s", token, client.Token)
	}

	expectedURL, _ := url.Parse(endpoint)
	if client.BaseURL.String() != expectedURL.String() {
		t.Errorf("expected base URL %s, got %s", expectedURL.String(), client.BaseURL.String())
	}

	if client.HTTPClient.Timeout != 30*time.Second {
		t.Errorf("expected timeout 30s, got %v", client.HTTPClient.Timeout)
	}
}

func TestClient_Get(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check method
		if r.Method != "GET" {
			t.Errorf("expected GET method, got %s", r.Method)
		}

		// Check headers
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Errorf("expected Authorization header 'Bearer test-token', got %s", r.Header.Get("Authorization"))
		}

		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("expected Content-Type 'application/json', got %s", r.Header.Get("Content-Type"))
		}

		// Return test response
		response := map[string]string{"message": "success"}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			t.Errorf("Failed to encode response: %v", err)
		}
	}))
	defer server.Close()

	client, err := NewClient(server.URL, "test-token")
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	var result map[string]string
	err = client.Get(context.Background(), "/test", &result)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if result["message"] != "success" {
		t.Errorf("expected message 'success', got %s", result["message"])
	}
}

func TestClient_Post(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check method
		if r.Method != "POST" {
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
		if err := json.NewEncoder(w).Encode(response); err != nil {
			t.Errorf("Failed to encode response: %v", err)
		}
	}))
	defer server.Close()

	client, err := NewClient(server.URL, "test-token")
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	requestData := map[string]string{"name": "test"}
	var result map[string]string
	err = client.Post(context.Background(), "/test", requestData, &result)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if result["id"] != "123" {
		t.Errorf("expected id '123', got %s", result["id"])
	}
}

func TestClient_Put(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check method
		if r.Method != "PUT" {
			t.Errorf("expected PUT method, got %s", r.Method)
		}

		// Return test response
		response := map[string]string{"updated": "true"}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			t.Errorf("Failed to encode response: %v", err)
		}
	}))
	defer server.Close()

	client, err := NewClient(server.URL, "test-token")
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	requestData := map[string]string{"name": "updated"}
	var result map[string]string
	err = client.Put(context.Background(), "/test", requestData, &result)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if result["updated"] != "true" {
		t.Errorf("expected updated 'true', got %s", result["updated"])
	}
}

func TestClient_Delete(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check method
		if r.Method != "DELETE" {
			t.Errorf("expected DELETE method, got %s", r.Method)
		}

		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	client, err := NewClient(server.URL, "test-token")
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	err = client.Delete(context.Background(), "/test")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestClient_BuildPath(t *testing.T) {
	client, err := NewClient("https://api.example.com", "test-token")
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
			template: "/v1/domains/{domain}",
			params:   map[string]string{"domain": "example.com"},
			expected: "/v1/domains/example.com",
		},
		{
			name:     "multiple replacements",
			template: "/v1/domains/{domain}/records/{id}",
			params:   map[string]string{"domain": "example.com", "id": "123"},
			expected: "/v1/domains/example.com/records/123",
		},
		{
			name:     "no replacements",
			template: "/v1/domains",
			params:   map[string]string{},
			expected: "/v1/domains",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := client.BuildPath(tt.template, tt.params)
			if result != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, result)
			}
		})
	}
}

func TestClient_ErrorHandling(t *testing.T) {
	// Create a test server that returns an error
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		response := APIError{
			StatusCode: 404,
			Message:    "Not Found",
			Detail:     "Resource not found",
		}
		if err := json.NewEncoder(w).Encode(response); err != nil {
			// In test context, we can't access t here, so we'll just log
			http.Error(w, "Failed to encode error response", http.StatusInternalServerError)
		}
	}))
	defer server.Close()

	client, err := NewClient(server.URL, "test-token")
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	var result map[string]string
	err = client.Get(context.Background(), "/test", &result)

	if err == nil {
		t.Errorf("expected error but got none")
		return
	}

	apiErr, ok := err.(*APIError)
	if !ok {
		t.Errorf("expected APIError, got %T", err)
		return
	}

	if apiErr.StatusCode != 404 {
		t.Errorf("expected status code 404, got %d", apiErr.StatusCode)
	}

	if apiErr.Message != "Not Found" {
		t.Errorf("expected message 'Not Found', got %s", apiErr.Message)
	}
}
