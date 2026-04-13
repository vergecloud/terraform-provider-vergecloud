package client

import (
	"errors"
	"testing"
	"time"
)

func TestClient_calculateDelay(t *testing.T) {
	c, err := NewClient("https://api.example.com", "test-api-key")
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	config := DefaultRetryConfig()

	tests := []struct {
		name     string
		attempt  int
		minDelay time.Duration
		maxDelay time.Duration
	}{
		{
			name:     "first retry",
			attempt:  1,
			minDelay: 500 * time.Millisecond,  // Base delay with jitter
			maxDelay: 1500 * time.Millisecond, // Base delay with jitter
		},
		{
			name:     "second retry",
			attempt:  2,
			minDelay: 1500 * time.Millisecond, // 2 * base delay with jitter
			maxDelay: 2500 * time.Millisecond, // 2 * base delay with jitter
		},
		{
			name:     "third retry",
			attempt:  3,
			minDelay: 3500 * time.Millisecond, // 4 * base delay with jitter
			maxDelay: 4500 * time.Millisecond, // 4 * base delay with jitter
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				delay := c.calculateDelay(config, tt.attempt)

				if delay < tt.minDelay || delay > tt.maxDelay {
					t.Errorf(
						"delay %v not in expected range [%v, %v]",
						delay,
						tt.minDelay,
						tt.maxDelay,
					)
				}
			},
		)
	}
}

func TestClient_calculateDelay_MaxDelay(t *testing.T) {
	c, err := NewClient("https://api.example.com", "test-api-key")
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	config := DefaultRetryConfig()

	// Test with a high attempt number that would exceed max delay
	delay := c.calculateDelay(config, 10)

	if delay > config.MaxDelay {
		t.Errorf("delay %v exceeds max delay %v", delay, config.MaxDelay)
	}
}

func TestClient_isRetryableError(t *testing.T) {
	c, err := NewClient("https://api.example.com", "test-api-key")
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	config := DefaultRetryConfig()

	tests := []struct {
		err      error
		name     string
		expected bool
	}{
		{
			name:     "429 API error",
			err:      &APIError{StatusCode: 429},
			expected: true,
		},
		{
			name:     "500 API error",
			err:      &APIError{StatusCode: 500},
			expected: true,
		},
		{
			name:     "400 API error",
			err:      &APIError{StatusCode: 400},
			expected: false,
		},
		{
			name:     "network error",
			err:      &NetworkError{},
			expected: true,
		},
		{
			name:     "timeout error",
			err:      &TimeoutError{},
			expected: true,
		},
		{
			name:     "authentication error",
			err:      &AuthenticationError{},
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
				result := c.isRetryableError(tt.err, config)
				if result != tt.expected {
					t.Errorf("expected %v, got %v", tt.expected, result)
				}
			},
		)
	}
}
