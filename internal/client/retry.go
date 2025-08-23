package client

import (
	"context"
	"crypto/rand"
	"errors"
	"math"
	"math/big"
	"net/http"
	"strconv"
	"time"

	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Retry configuration constants.
const (
	// DefaultMaxRetries is the default maximum number of retry attempts.
	DefaultMaxRetries = 3
	// DefaultMaxDelay is the default maximum delay between retries.
	DefaultMaxDelay = 30 * time.Second
	// DefaultBackoffFactor is the default exponential backoff factor.
	DefaultBackoffFactor = 2.0
	// DefaultJitterFactor is the default jitter factor for randomizing delays.
	DefaultJitterFactor = 0.1
	// ExponentialBackoffBase is the base for exponential backoff calculation.
	ExponentialBackoffBase = 2
	// JitterMultiplier is the multiplier for jitter calculation.
	JitterMultiplier = 0.25
	// CryptoRandBits is the number of bits for crypto random generation.
	CryptoRandBits = 53
	// DefaultRandomFloat is the default random float when crypto/rand fails.
	DefaultRandomFloat = 0.5
)

// RetryConfig holds configuration for retry logic.
type RetryConfig struct {
	RetryableErrors []int
	MaxRetries      int
	BaseDelay       time.Duration
	MaxDelay        time.Duration
	BackoffFactor   float64
	JitterFactor    float64
}

// DefaultRetryConfig returns a default retry configuration.
func DefaultRetryConfig() *RetryConfig {
	return &RetryConfig{
		MaxRetries:    DefaultMaxRetries,
		BaseDelay:     1 * time.Second,
		MaxDelay:      DefaultMaxDelay,
		BackoffFactor: DefaultBackoffFactor,
		JitterFactor:  DefaultJitterFactor,
		RetryableErrors: []int{
			429, // Too Many Requests
			500, // Internal Server Error
			502, // Bad Gateway
			503, // Service Unavailable
			504, // Gateway Timeout
		},
	}
}

// RetryableFunc is a function that can be retried.
type RetryableFunc func() error

// WithRetry executes a function with retry logic.
func (c *Client) WithRetry(ctx context.Context, operation string, fn RetryableFunc) error {
	config := DefaultRetryConfig()

	var lastErr error

	for attempt := 0; attempt <= config.MaxRetries; attempt++ {
		if attempt > 0 {
			delay := c.calculateDelay(config, attempt)

			tflog.Debug(
				ctx, "Retrying operation", map[string]any{
					"operation": operation,
					"attempt":   attempt,
					"delay":     delay.String(),
				},
			)

			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay):
				// Continue with retry
			}
		}

		err := fn()
		if err == nil {
			if attempt > 0 {
				tflog.Info(
					ctx, "Operation succeeded after retry", map[string]any{
						"operation": operation,
						"attempts":  attempt + 1,
					},
				)
			}

			return nil
		}

		lastErr = err

		// Check if error is retryable
		if !c.isRetryableError(err, config) {
			tflog.Debug(
				ctx, "Error is not retryable", map[string]any{
					"operation": operation,
					"error":     err.Error(),
				},
			)

			return err
		}

		// Handle rate limiting with special delay
		if c.isRateLimitError(err) {
			rateLimitDelay := c.calculateRateLimitDelay(err)
			if rateLimitDelay > 0 {
				tflog.Debug(
					ctx, "Rate limit detected, using custom delay", map[string]any{
						"operation": operation,
						"delay":     rateLimitDelay.String(),
					},
				)

				select {
				case <-time.After(rateLimitDelay):
					continue
				case <-ctx.Done():
					return ctx.Err()
				}
			}
		}

		tflog.Debug(
			ctx, "Operation failed, will retry", map[string]any{
				"operation": operation,
				"attempt":   attempt + 1,
				"error":     err.Error(),
			},
		)
	}

	tflog.Error(
		ctx, "Operation failed after all retries", map[string]any{
			"operation":   operation,
			"max_retries": config.MaxRetries,
			"error":       lastErr.Error(),
		},
	)

	return lastErr
}

// calculateDelay calculates the delay for the next retry attempt.
func (c *Client) calculateDelay(config *RetryConfig, attempt int) time.Duration {
	// Exponential backoff
	delay := float64(config.BaseDelay) * math.Pow(config.BackoffFactor, float64(attempt-1))

	// Add jitter to avoid thundering herd
	randomFloat := secureRandomFloat()
	jitter := delay * config.JitterFactor * (randomFloat*2 - 1) // Random value between -jitterFactor and +jitterFactor
	delay += jitter

	// Ensure delay doesn't exceed maximum
	if delay > float64(config.MaxDelay) {
		delay = float64(config.MaxDelay)
	}

	// Ensure delay is not negative
	if delay < 0 {
		delay = float64(config.BaseDelay)
	}

	return time.Duration(delay)
}

// isRateLimitError checks if an error is a rate limit error (429).
func (c *Client) isRateLimitError(err error) bool {
	apiErr := &APIError{}
	if errors.As(err, &apiErr) {
		return apiErr.StatusCode == http.StatusTooManyRequests
	}
	return false
}

// calculateRateLimitDelay calculates delay based on Retry-After header.
func (c *Client) calculateRateLimitDelay(err error) time.Duration {
	apiErr := &APIError{}
	if !errors.As(err, &apiErr) {
		return 0
	}

	// Check for Retry-After header in the response
	if retryAfter := apiErr.Headers.Get("Retry-After"); retryAfter != "" {
		// Try to parse as seconds
		if seconds, parseErr := strconv.Atoi(retryAfter); parseErr == nil {
			return time.Duration(seconds) * time.Second
		}

		// Try to parse as HTTP date
		if retryTime, parseErr := time.Parse(time.RFC1123, retryAfter); parseErr == nil {
			delay := time.Until(retryTime)
			if delay > 0 {
				return delay
			}
		}
	}

	// Default rate limit delay if no Retry-After header
	return 60 * time.Second
}

// isRetryableError checks if an error should be retried.
func (c *Client) isRetryableError(err error, config *RetryConfig) bool {
	// Check if it's an API error with a retryable status code
	apiErr := &APIError{}
	if errors.As(err, &apiErr) {
		for _, code := range config.RetryableErrors {
			if apiErr.StatusCode == code {
				return true
			}
		}

		return false
	}

	// Check using the error interface
	return IsRetryableError(err)
}

// RetryableHTTPFunc is a function that makes an HTTP request and can be retried.
type RetryableHTTPFunc func() (*APIResponse, error)

// APIResponse represents a response from the API.
type APIResponse struct {
	Headers    map[string]string
	Body       []byte
	StatusCode int
}

// WithHTTPRetry executes an HTTP function with retry logic.
func (c *Client) WithHTTPRetry(
	ctx context.Context,
	operation string,
	fn RetryableHTTPFunc,
) (*APIResponse, error) {
	config := DefaultRetryConfig()

	var (
		lastErr  error
		lastResp *APIResponse
	)

	for attempt := 0; attempt <= config.MaxRetries; attempt++ {
		if attempt > 0 {
			delay := c.calculateDelay(config, attempt)

			tflog.Debug(
				ctx, "Retrying HTTP operation", map[string]any{
					"operation": operation,
					"attempt":   attempt,
					"delay":     delay.String(),
				},
			)

			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(delay):
				// Continue with retry
			}
		}

		resp, err := fn()
		if err == nil {
			if attempt > 0 {
				tflog.Info(
					ctx, "HTTP operation succeeded after retry", map[string]any{
						"operation": operation,
						"attempts":  attempt + 1,
					},
				)
			}

			return resp, nil
		}

		lastErr = err
		lastResp = resp

		// Check if error is retryable
		if !c.isRetryableError(err, config) {
			tflog.Debug(
				ctx, "HTTP error is not retryable", map[string]any{
					"operation": operation,
					"error":     err.Error(),
				},
			)

			return lastResp, err
		}

		tflog.Debug(
			ctx, "HTTP operation failed, will retry", map[string]any{
				"operation": operation,
				"attempt":   attempt + 1,
				"error":     err.Error(),
			},
		)
	}

	tflog.Error(
		ctx, "HTTP operation failed after all retries", map[string]any{
			"operation":   operation,
			"max_retries": config.MaxRetries,
			"error":       lastErr.Error(),
		},
	)

	return lastResp, lastErr
}

// ExponentialBackoff implements exponential backoff with jitter.
func ExponentialBackoff(attempt int, baseDelay, maxDelay time.Duration) time.Duration {
	if attempt <= 0 {
		return 0
	}

	delay := float64(baseDelay) * math.Pow(ExponentialBackoffBase, float64(attempt-1))

	// Add jitter (±25%)
	randomFloat := secureRandomFloat()
	jitter := delay * JitterMultiplier * (randomFloat*2 - 1)
	delay += jitter

	if delay > float64(maxDelay) {
		delay = float64(maxDelay)
	}

	if delay < 0 {
		delay = float64(baseDelay)
	}

	return time.Duration(delay)
}

// secureRandomFloat generates a cryptographically secure random float64 between 0 and 1.
func secureRandomFloat() float64 {
	// Generate a random 64-bit integer
	maxVal := big.NewInt(
		1 << CryptoRandBits,
	) // Use 53 bits for precision (same as float64 mantissa)

	n, err := rand.Int(rand.Reader, maxVal)
	if err != nil {
		// Fallback to a simple approach if crypto/rand fails
		// This should never happen in practice
		return DefaultRandomFloat
	}

	// Convert to float64 between 0 and 1
	return float64(n.Int64()) / float64(maxVal.Int64())
}
