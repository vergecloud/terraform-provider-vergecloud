package client

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// APIError represents an error response from the VergeCloud API.
type APIError struct {
	Message    string      `json:"message"`
	Detail     string      `json:"detail"`
	RequestID  string      `json:"request_id,omitempty"`
	StatusCode int         `json:"status_code"`
	Headers    http.Header `json:"-"`
}

func (e *APIError) Error() string {
	if e.Detail != "" {
		return fmt.Sprintf("API error %d: %s - %s", e.StatusCode, e.Message, e.Detail)
	}

	return fmt.Sprintf("API error %d: %s", e.StatusCode, e.Message)
}

// DecodeAPIErrorResponse parses a JSON error body (OpenAPI UnprocessableEntityError and Laravel-style errors).
func DecodeAPIErrorResponse(body []byte, statusCode int) APIError {
	var wire struct {
		Message string              `json:"message"`
		Detail  string              `json:"detail"`
		Details []string            `json:"details"`
		Errors  map[string][]string `json:"errors"`
		Error   struct {
			Message string `json:"message"`
			Code    int    `json:"code"`
		} `json:"error"`
	}

	//nolint:errcheck // best-effort parse; malformed bodies fall back to the status code
	_ = json.Unmarshal(body, &wire)

	apiErr := APIError{
		StatusCode: statusCode,
		Message:    wire.Message,
		Detail:     wire.Detail,
	}

	if apiErr.Message == "" && wire.Error.Message != "" {
		apiErr.Message = wire.Error.Message
	}

	if apiErr.Message == "" {
		apiErr.Message = http.StatusText(statusCode)
	}

	var parts []string

	if apiErr.Detail != "" {
		parts = append(parts, apiErr.Detail)
	}

	for _, d := range wire.Details {
		if d != "" {
			parts = append(parts, d)
		}
	}

	for field, msgs := range wire.Errors {
		for _, m := range msgs {
			parts = append(parts, field+": "+m)
		}
	}

	apiErr.Detail = strings.Join(parts, "; ")

	// If it's a 422, always include the raw body for debugging
	if statusCode == 422 {
		apiErr.Detail = fmt.Sprintf("%s; Raw Response: %s", apiErr.Detail, string(body))
	}

	return apiErr
}

// IsNotFound returns true if the error is a 404 Not Found error.
func (e *APIError) IsNotFound() bool {
	return e.StatusCode == http.StatusNotFound
}

// IsUnauthorized returns true if the error is a 401 Unauthorized error.
func (e *APIError) IsUnauthorized() bool {
	return e.StatusCode == http.StatusUnauthorized
}

// IsForbidden returns true if the error is a 403 Forbidden error.
func (e *APIError) IsForbidden() bool {
	return e.StatusCode == http.StatusForbidden
}

// IsRateLimited returns true if the error is a 429 Too Many Requests error.
func (e *APIError) IsRateLimited() bool {
	return e.StatusCode == http.StatusTooManyRequests
}

// IsServerError returns true if the error is a 5xx server error.
func (e *APIError) IsServerError() bool {
	return e.StatusCode >= 500 && e.StatusCode < 600
}

// IsClientError returns true if the error is a 4xx client error.
func (e *APIError) IsClientError() bool {
	return e.StatusCode >= 400 && e.StatusCode < 500
}

// IsRetryable returns true if the error is retryable.
func (e *APIError) IsRetryable() bool {
	return e.IsRateLimited() || e.IsServerError() || e.StatusCode == http.StatusRequestTimeout
}

// ValidationError represents a validation error.
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
	Code    string `json:"code"`
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error for field '%s': %s", e.Field, e.Message)
}

// MultiValidationError represents multiple validation errors.
type MultiValidationError struct {
	Errors []ValidationError `json:"errors"`
}

func (e *MultiValidationError) Error() string {
	if len(e.Errors) == 1 {
		return e.Errors[0].Error()
	}

	return fmt.Sprintf("validation failed with %d errors", len(e.Errors))
}

// NetworkError represents a network-related error.
type NetworkError struct {
	Err       error
	Operation string
	URL       string
}

func (e *NetworkError) Error() string {
	return fmt.Sprintf("network error during %s to %s: %v", e.Operation, e.URL, e.Err)
}

func (e *NetworkError) Unwrap() error {
	return e.Err
}

// IsRetryable returns true if the network error is retryable.
func (e *NetworkError) IsRetryable() bool {
	// Most network errors are retryable
	return true
}

// TimeoutError represents a timeout error.
type TimeoutError struct {
	Operation string
	Timeout   string
}

func (e *TimeoutError) Error() string {
	return fmt.Sprintf("timeout during %s after %s", e.Operation, e.Timeout)
}

// IsRetryable returns true if the timeout error is retryable.
func (e *TimeoutError) IsRetryable() bool {
	return true
}

// AuthenticationError represents an authentication error.
type AuthenticationError struct {
	Message string
}

func (e *AuthenticationError) Error() string {
	return "authentication error: " + e.Message
}

// IsRetryable returns false as authentication errors are not retryable.
func (e *AuthenticationError) IsRetryable() bool {
	return false
}

// ConfigurationError represents a configuration error.
type ConfigurationError struct {
	Field   string
	Message string
}

func (e *ConfigurationError) Error() string {
	return fmt.Sprintf("configuration error for field '%s': %s", e.Field, e.Message)
}

// IsRetryable returns false as configuration errors are not retryable.
func (e *ConfigurationError) IsRetryable() bool {
	return false
}

// IsRetryableError checks if an error is retryable.
func IsRetryableError(err error) bool {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.IsRetryable()
	}

	var netErr *NetworkError
	if errors.As(err, &netErr) {
		return netErr.IsRetryable()
	}

	var timeoutErr *TimeoutError
	if errors.As(err, &timeoutErr) {
		return timeoutErr.IsRetryable()
	}

	var authErr *AuthenticationError
	if errors.As(err, &authErr) {
		return authErr.IsRetryable()
	}

	var configErr *ConfigurationError
	if errors.As(err, &configErr) {
		return configErr.IsRetryable()
	}

	// Unknown errors are not retryable by default
	return false
}

// IsNotFoundError checks if an error is a not found error.
func IsNotFoundError(err error) bool {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.IsNotFound()
	}

	return false
}

// IsAuthenticationError checks if an error is an authentication error.
func IsAuthenticationError(err error) bool {
	var authErr *AuthenticationError
	if errors.As(err, &authErr) {
		return true
	}

	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.IsUnauthorized() || apiErr.IsForbidden()
	}

	return false
}
