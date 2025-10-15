package provider

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
)

// ErrorType represents different types of errors that can occur.
type ErrorType string

const (
	ErrorTypeValidation    ErrorType = "validation"
	ErrorTypeNotFound      ErrorType = "not_found"
	ErrorTypeUnauthorized  ErrorType = "unauthorized"
	ErrorTypeForbidden     ErrorType = "forbidden"
	ErrorTypeRateLimit     ErrorType = "rate_limit"
	ErrorTypeQuotaExceeded ErrorType = "quota_exceeded"
	ErrorTypeConflict      ErrorType = "conflict"
	ErrorTypeServerError   ErrorType = "server_error"
	ErrorTypeTimeout       ErrorType = "timeout"
	ErrorTypeNetwork       ErrorType = "network"
	ErrorTypeUnknown       ErrorType = "unknown"
)

// ProviderError represents a structured error with additional context.
type ProviderError struct {
	Type       ErrorType
	Message    string
	Details    string
	StatusCode int
	Retryable  bool
}

// Error implements the error interface.
func (e *ProviderError) Error() string {
	if e.Details != "" {
		return fmt.Sprintf("%s: %s (%s)", e.Type, e.Message, e.Details)
	}
	return fmt.Sprintf("%s: %s", e.Type, e.Message)
}

// IsRetryable returns whether the error is retryable.
func (e *ProviderError) IsRetryable() bool {
	return e.Retryable
}

// NewProviderError creates a new provider error.
func NewProviderError(errorType ErrorType, message string, details string) *ProviderError {
	return &ProviderError{
		Type:      errorType,
		Message:   message,
		Details:   details,
		Retryable: isRetryableErrorType(errorType),
	}
}

// NewProviderErrorFromHTTP creates a provider error from an HTTP response.
func NewProviderErrorFromHTTP(statusCode int, body string) *ProviderError {
	errorType := getErrorTypeFromStatusCode(statusCode)
	message := getMessageFromStatusCode(statusCode)

	return &ProviderError{
		Type:       errorType,
		Message:    message,
		Details:    body,
		StatusCode: statusCode,
		Retryable:  isRetryableStatusCode(statusCode),
	}
}

// getErrorTypeFromStatusCode maps HTTP status codes to error types.
func getErrorTypeFromStatusCode(statusCode int) ErrorType {
	switch statusCode {
	case http.StatusBadRequest:
		return ErrorTypeValidation
	case http.StatusUnauthorized:
		return ErrorTypeUnauthorized
	case http.StatusForbidden:
		return ErrorTypeForbidden
	case http.StatusNotFound:
		return ErrorTypeNotFound
	case http.StatusConflict:
		return ErrorTypeConflict
	case http.StatusTooManyRequests:
		return ErrorTypeRateLimit
	case http.StatusRequestTimeout:
		return ErrorTypeTimeout
	case http.StatusInternalServerError,
		http.StatusBadGateway,
		http.StatusServiceUnavailable,
		http.StatusGatewayTimeout:
		return ErrorTypeServerError
	default:
		if statusCode >= 400 && statusCode < 500 {
			return ErrorTypeValidation
		}
		if statusCode >= 500 {
			return ErrorTypeServerError
		}
		return ErrorTypeUnknown
	}
}

// getMessageFromStatusCode provides user-friendly messages for status codes.
func getMessageFromStatusCode(statusCode int) string {
	switch statusCode {
	case http.StatusBadRequest:
		return "Invalid request parameters"
	case http.StatusUnauthorized:
		return "Authentication required"
	case http.StatusForbidden:
		return "Access denied"
	case http.StatusNotFound:
		return "Resource not found"
	case http.StatusConflict:
		return "Resource conflict"
	case http.StatusTooManyRequests:
		return "Rate limit exceeded"
	case http.StatusRequestTimeout:
		return "Request timeout"
	case http.StatusInternalServerError:
		return "Internal server error"
	case http.StatusBadGateway:
		return "Bad gateway"
	case http.StatusServiceUnavailable:
		return "Service unavailable"
	case http.StatusGatewayTimeout:
		return "Gateway timeout"
	default:
		return fmt.Sprintf("HTTP error %d", statusCode)
	}
}

// isRetryableStatusCode determines if an HTTP status code indicates a retryable error.
func isRetryableStatusCode(statusCode int) bool {
	switch statusCode {
	case http.StatusTooManyRequests, http.StatusRequestTimeout:
		return true
	case http.StatusInternalServerError,
		http.StatusBadGateway,
		http.StatusServiceUnavailable,
		http.StatusGatewayTimeout:
		return true
	default:
		return false
	}
}

// isRetryableErrorType determines if an error type is retryable.
func isRetryableErrorType(errorType ErrorType) bool {
	switch errorType {
	case ErrorTypeRateLimit, ErrorTypeTimeout, ErrorTypeServerError, ErrorTypeNetwork:
		return true
	default:
		return false
	}
}

// FormatValidationError formats validation errors in a user-friendly way.
func FormatValidationError(field string, value interface{}, err error) string {
	return fmt.Sprintf("Invalid value for '%s': %v (%s)", field, value, err.Error())
}

// FormatResourceError formats resource-specific errors.
func FormatResourceError(resourceType string, operation string, err error) string {
	return fmt.Sprintf("Unable to %s %s: %s", operation, resourceType, err.Error())
}

// FormatImportError formats import-specific errors.
func FormatImportError(resourceType string, importID string, expectedFormat string) string {
	return fmt.Sprintf(
		"Invalid import ID for %s: '%s'. Expected format: %s",
		resourceType,
		importID,
		expectedFormat,
	)
}

// IsNotFoundError checks if an error indicates a resource was not found.
func IsNotFoundError(err error) bool {
	if providerErr, ok := err.(*ProviderError); ok {
		return providerErr.Type == ErrorTypeNotFound
	}

	// Fallback to string matching for non-ProviderError types
	errStr := strings.ToLower(err.Error())
	return strings.Contains(errStr, "not found") ||
		strings.Contains(errStr, "404") ||
		strings.Contains(errStr, "does not exist")
}

// IsRateLimitError checks if an error indicates rate limiting.
func IsRateLimitError(err error) bool {
	if providerErr, ok := err.(*ProviderError); ok {
		return providerErr.Type == ErrorTypeRateLimit
	}

	errStr := strings.ToLower(err.Error())
	return strings.Contains(errStr, "rate limit") ||
		strings.Contains(errStr, "too many requests") ||
		strings.Contains(errStr, "429")
}

// IsQuotaExceededError checks if an error indicates quota exceeded.
func IsQuotaExceededError(err error) bool {
	if providerErr, ok := err.(*ProviderError); ok {
		return providerErr.Type == ErrorTypeQuotaExceeded
	}

	errStr := strings.ToLower(err.Error())
	return strings.Contains(errStr, "quota") ||
		strings.Contains(errStr, "limit exceeded") ||
		strings.Contains(errStr, "usage limit")
}

// IsRetryableError checks if an error is retryable.
func IsRetryableError(err error) bool {
	if providerErr, ok := err.(*ProviderError); ok {
		return providerErr.IsRetryable()
	}

	// Fallback logic for non-ProviderError types
	errStr := strings.ToLower(err.Error())
	retryableKeywords := []string{
		"timeout", "rate limit", "too many requests", "service unavailable",
		"bad gateway", "gateway timeout", "internal server error", "connection",
	}

	for _, keyword := range retryableKeywords {
		if strings.Contains(errStr, keyword) {
			return true
		}
	}

	return false
}

// GetRetryDelay returns the recommended retry delay for an error.
func GetRetryDelay(err error, attempt int) int {
	baseDelay := 1 // seconds

	if IsRateLimitError(err) {
		// Exponential backoff for rate limits
		return baseDelay * (1 << attempt) // 1, 2, 4, 8, 16 seconds
	}

	if IsRetryableError(err) {
		// Linear backoff for other retryable errors
		return baseDelay * attempt // 1, 2, 3, 4, 5 seconds
	}

	return 0 // Not retryable
}

// WrapError wraps an existing error with additional context.
func WrapError(err error, context string) error {
	if err == nil {
		return nil
	}

	if providerErr, ok := err.(*ProviderError); ok {
		return &ProviderError{
			Type:       providerErr.Type,
			Message:    fmt.Sprintf("%s: %s", context, providerErr.Message),
			Details:    providerErr.Details,
			StatusCode: providerErr.StatusCode,
			Retryable:  providerErr.Retryable,
		}
	}

	return fmt.Errorf("%s: %w", context, err)
}

// ErrorSummary provides a summary of common error patterns and solutions.
type ErrorSummary struct {
	Pattern  string
	Solution string
}

// GetErrorSummaries returns common error patterns and their solutions.
func GetErrorSummaries() []ErrorSummary {
	return []ErrorSummary{
		{
			Pattern:  "Authentication required",
			Solution: "Check your API token and ensure it has the necessary permissions",
		},
		{
			Pattern:  "Rate limit exceeded",
			Solution: "Reduce the frequency of API calls or implement exponential backoff",
		},
		{
			Pattern:  "Resource not found",
			Solution: "Verify the resource exists and the identifier is correct",
		},
		{
			Pattern:  "Invalid domain name",
			Solution: "Ensure the domain name follows valid hostname format",
		},
		{
			Pattern:  "Invalid IP address",
			Solution: "Provide a valid IPv4 or IPv6 address",
		},
		{
			Pattern:  "Import ID format",
			Solution: "Use the correct import format as specified in the documentation",
		},
	}
}

// AddPendingSDKMigration adds a standardized diagnostic for features pending SDK migration.
// kind should be a lowercase string describing the entity type (e.g., "resource", "data source").
// slug should reference the migration identifier (e.g., "user_resource").
func AddPendingSDKMigration(diags *diag.Diagnostics, kind, slug string) {
	title := fmt.Sprintf("%s Pending SDK Migration", capitalizeFirst(kind))
	message := fmt.Sprintf(
		"This %s is not yet migrated to the vergecloud-go SDK. Please use a provider version that supports %s with the SDK or continue using the legacy client. If you need this feature, open an issue and reference the '%s' migration.",
		kind,
		kind,
		slug,
	)
	diags.AddError(title, message)
}

// capitalizeFirst returns the input string with the first rune uppercased.
func capitalizeFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
