package client_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
)

func TestAPIError_Error(t *testing.T) {
	tests := []struct {
		name     string
		expected string
		apiError client.APIError
	}{
		{
			name: "error with detail",
			apiError: client.APIError{
				StatusCode: 400,
				Message:    "Bad Request",
				Detail:     "Invalid parameter",
			},
			expected: "API error 400: Bad Request - Invalid parameter",
		},
		{
			name: "error without detail",
			apiError: client.APIError{
				StatusCode: 404,
				Message:    "Not Found",
			},
			expected: "API error 404: Not Found",
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				result := tt.apiError.Error()
				if result != tt.expected {
					t.Errorf("expected %s, got %s", tt.expected, result)
				}
			},
		)
	}
}

func TestAPIError_IsNotFound(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		expected   bool
	}{
		{"404 is not found", 404, true},
		{"400 is not not found", 400, false},
		{"500 is not not found", 500, false},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				apiErr := &client.APIError{StatusCode: tt.statusCode}

				result := apiErr.IsNotFound()
				if result != tt.expected {
					t.Errorf("expected %v, got %v", tt.expected, result)
				}
			},
		)
	}
}

func TestAPIError_IsUnauthorized(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		expected   bool
	}{
		{"401 is unauthorized", 401, true},
		{"403 is not unauthorized", 403, false},
		{"404 is not unauthorized", 404, false},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				apiErr := &client.APIError{StatusCode: tt.statusCode}

				result := apiErr.IsUnauthorized()
				if result != tt.expected {
					t.Errorf("expected %v, got %v", tt.expected, result)
				}
			},
		)
	}
}

func TestAPIError_IsForbidden(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		expected   bool
	}{
		{"403 is forbidden", 403, true},
		{"401 is not forbidden", 401, false},
		{"404 is not forbidden", 404, false},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				apiErr := &client.APIError{StatusCode: tt.statusCode}

				result := apiErr.IsForbidden()
				if result != tt.expected {
					t.Errorf("expected %v, got %v", tt.expected, result)
				}
			},
		)
	}
}

func TestAPIError_IsRateLimited(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		expected   bool
	}{
		{"429 is rate limited", 429, true},
		{"400 is not rate limited", 400, false},
		{"500 is not rate limited", 500, false},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				apiErr := &client.APIError{StatusCode: tt.statusCode}

				result := apiErr.IsRateLimited()
				if result != tt.expected {
					t.Errorf("expected %v, got %v", tt.expected, result)
				}
			},
		)
	}
}

func TestAPIError_IsServerError(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		expected   bool
	}{
		{"500 is server error", 500, true},
		{"502 is server error", 502, true},
		{"599 is server error", 599, true},
		{"400 is not server error", 400, false},
		{"600 is not server error", 600, false},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				apiErr := &client.APIError{StatusCode: tt.statusCode}

				result := apiErr.IsServerError()
				if result != tt.expected {
					t.Errorf("expected %v, got %v", tt.expected, result)
				}
			},
		)
	}
}

func TestAPIError_IsClientError(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		expected   bool
	}{
		{"400 is client error", 400, true},
		{"404 is client error", 404, true},
		{"499 is client error", 499, true},
		{"500 is not client error", 500, false},
		{"399 is not client error", 399, false},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				apiErr := &client.APIError{StatusCode: tt.statusCode}

				result := apiErr.IsClientError()
				if result != tt.expected {
					t.Errorf("expected %v, got %v", tt.expected, result)
				}
			},
		)
	}
}

func TestAPIError_IsRetryable(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		expected   bool
	}{
		{"429 is retryable", 429, true},
		{"500 is retryable", 500, true},
		{"502 is retryable", 502, true},
		{"408 is retryable", http.StatusRequestTimeout, true},
		{"400 is not retryable", 400, false},
		{"404 is not retryable", 404, false},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				apiErr := &client.APIError{StatusCode: tt.statusCode}

				result := apiErr.IsRetryable()
				if result != tt.expected {
					t.Errorf("expected %v, got %v", tt.expected, result)
				}
			},
		)
	}
}

func TestValidationError_Error(t *testing.T) {
	validationErr := &client.ValidationError{
		Field:   "email",
		Message: "must be a valid email address",
		Code:    "invalid_format",
	}

	expected := "validation error for field 'email': must be a valid email address"

	result := validationErr.Error()
	if result != expected {
		t.Errorf("expected %s, got %s", expected, result)
	}
}

func TestMultiValidationError_Error(t *testing.T) {
	tests := []struct {
		name     string
		expected string
		errors   client.MultiValidationError
	}{
		{
			name: "single error",
			errors: client.MultiValidationError{
				Errors: []client.ValidationError{
					{Field: "email", Message: "required"},
				},
			},
			expected: "validation error for field 'email': required",
		},
		{
			name: "multiple errors",
			errors: client.MultiValidationError{
				Errors: []client.ValidationError{
					{Field: "email", Message: "required"},
					{Field: "name", Message: "too short"},
				},
			},
			expected: "validation failed with 2 errors",
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				result := tt.errors.Error()
				if result != tt.expected {
					t.Errorf("expected %s, got %s", tt.expected, result)
				}
			},
		)
	}
}

func TestNetworkError_Error(t *testing.T) {
	originalErr := errors.New("connection refused")
	networkErr := &client.NetworkError{
		Operation: "GET",
		URL:       "https://api.example.com/test",
		Err:       originalErr,
	}

	expected := "network error during GET to https://api.example.com/test: connection refused"

	result := networkErr.Error()
	if result != expected {
		t.Errorf("expected %s, got %s", expected, result)
	}
}

func TestNetworkError_Unwrap(t *testing.T) {
	originalErr := errors.New("connection refused")
	networkErr := &client.NetworkError{
		Operation: "GET",
		URL:       "https://api.example.com/test",
		Err:       originalErr,
	}

	unwrapped := networkErr.Unwrap()
	if !errors.Is(unwrapped, originalErr) {
		t.Errorf("expected %v, got %v", originalErr, unwrapped)
	}
}

func TestIsRetryableError(t *testing.T) {
	tests := []struct {
		err      error
		name     string
		expected bool
	}{
		{
			name:     "retryable API error",
			err:      &client.APIError{StatusCode: 500},
			expected: true,
		},
		{
			name:     "non-retryable API error",
			err:      &client.APIError{StatusCode: 400},
			expected: false,
		},
		{
			name:     "network error",
			err:      &client.NetworkError{},
			expected: true,
		},
		{
			name:     "timeout error",
			err:      &client.TimeoutError{},
			expected: true,
		},
		{
			name:     "authentication error",
			err:      &client.AuthenticationError{},
			expected: false,
		},
		{
			name:     "configuration error",
			err:      &client.ConfigurationError{},
			expected: false,
		},
		{
			name:     "unknown error",
			err:      errors.New("unknown"),
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				result := client.IsRetryableError(tt.err)
				if result != tt.expected {
					t.Errorf("expected %v, got %v", tt.expected, result)
				}
			},
		)
	}
}

func TestIsNotFoundError(t *testing.T) {
	tests := []struct {
		err      error
		name     string
		expected bool
	}{
		{
			name:     "404 API error",
			err:      &client.APIError{StatusCode: 404},
			expected: true,
		},
		{
			name:     "400 API error",
			err:      &client.APIError{StatusCode: 400},
			expected: false,
		},
		{
			name:     "non-API error",
			err:      errors.New("unknown"),
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				result := client.IsNotFoundError(tt.err)
				if result != tt.expected {
					t.Errorf("expected %v, got %v", tt.expected, result)
				}
			},
		)
	}
}

func TestIsAuthenticationError(t *testing.T) {
	tests := []struct {
		err      error
		name     string
		expected bool
	}{
		{
			name:     "authentication error",
			err:      &client.AuthenticationError{},
			expected: true,
		},
		{
			name:     "401 API error",
			err:      &client.APIError{StatusCode: 401},
			expected: true,
		},
		{
			name:     "403 API error",
			err:      &client.APIError{StatusCode: 403},
			expected: true,
		},
		{
			name:     "400 API error",
			err:      &client.APIError{StatusCode: 400},
			expected: false,
		},
		{
			name:     "non-auth error",
			err:      errors.New("unknown"),
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				result := client.IsAuthenticationError(tt.err)
				if result != tt.expected {
					t.Errorf("expected %v, got %v", tt.expected, result)
				}
			},
		)
	}
}

func TestDecodeAPIErrorResponse_LaravelErrors(t *testing.T) {
	body := []byte(
		`{"message":"The given data was invalid.","errors":{"domain":["The domain has already been taken."]}}`,
	)
	e := client.DecodeAPIErrorResponse(body, 422)
	if !strings.Contains(e.Error(), "domain:") ||
		!strings.Contains(e.Error(), "already been taken") {
		t.Fatalf("unexpected error string: %s", e.Error())
	}
}

func TestDecodeAPIErrorResponse_OpenAPIDetails(t *testing.T) {
	body := []byte(`{"message":"Invalid","details":["domain: must be a hostname"]}`)
	e := client.DecodeAPIErrorResponse(body, 422)
	if !strings.Contains(e.Error(), "hostname") {
		t.Fatalf("unexpected error string: %s", e.Error())
	}
}
