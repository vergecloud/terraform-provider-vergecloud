package client

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestDefaultRetryConfig(t *testing.T) {
	config := DefaultRetryConfig()

	if config.MaxRetries != 3 {
		t.Errorf("expected MaxRetries 3, got %d", config.MaxRetries)
	}

	if config.BaseDelay != 1*time.Second {
		t.Errorf("expected BaseDelay 1s, got %v", config.BaseDelay)
	}

	if config.MaxDelay != 30*time.Second {
		t.Errorf("expected MaxDelay 30s, got %v", config.MaxDelay)
	}

	if config.BackoffFactor != 2.0 {
		t.Errorf("expected BackoffFactor 2.0, got %f", config.BackoffFactor)
	}

	if config.JitterFactor != 0.1 {
		t.Errorf("expected JitterFactor 0.1, got %f", config.JitterFactor)
	}

	expectedRetryableErrors := []int{429, 500, 502, 503, 504}
	if len(config.RetryableErrors) != len(expectedRetryableErrors) {
		t.Errorf("expected %d retryable errors, got %d", len(expectedRetryableErrors), len(config.RetryableErrors))
	}

	for i, expected := range expectedRetryableErrors {
		if config.RetryableErrors[i] != expected {
			t.Errorf("expected retryable error %d, got %d", expected, config.RetryableErrors[i])
		}
	}
}

func TestClient_WithRetry_Success(t *testing.T) {
	client, err := NewClient("https://api.example.com", "test-token")
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	callCount := 0
	fn := func() error {
		callCount++
		return nil
	}

	err = client.WithRetry(context.Background(), "test-operation", fn)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if callCount != 1 {
		t.Errorf("expected 1 call, got %d", callCount)
	}
}

func TestClient_WithRetry_SuccessAfterRetries(t *testing.T) {
	client, err := NewClient("https://api.example.com", "test-token")
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	callCount := 0
	fn := func() error {
		callCount++
		if callCount < 3 {
			return &APIError{StatusCode: 500, Message: "Internal Server Error"}
		}
		return nil
	}

	err = client.WithRetry(context.Background(), "test-operation", fn)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if callCount != 3 {
		t.Errorf("expected 3 calls, got %d", callCount)
	}
}

func TestClient_WithRetry_NonRetryableError(t *testing.T) {
	client, err := NewClient("https://api.example.com", "test-token")
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	callCount := 0
	expectedErr := &APIError{StatusCode: 400, Message: "Bad Request"}
	fn := func() error {
		callCount++
		return expectedErr
	}

	err = client.WithRetry(context.Background(), "test-operation", fn)
	if err != expectedErr {
		t.Errorf("expected error %v, got %v", expectedErr, err)
	}

	if callCount != 1 {
		t.Errorf("expected 1 call, got %d", callCount)
	}
}

func TestClient_WithRetry_MaxRetriesExceeded(t *testing.T) {
	client, err := NewClient("https://api.example.com", "test-token")
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	callCount := 0
	expectedErr := &APIError{StatusCode: 500, Message: "Internal Server Error"}
	fn := func() error {
		callCount++
		return expectedErr
	}

	err = client.WithRetry(context.Background(), "test-operation", fn)
	if err != expectedErr {
		t.Errorf("expected error %v, got %v", expectedErr, err)
	}

	// Should be called 4 times: initial call + 3 retries
	if callCount != 4 {
		t.Errorf("expected 4 calls, got %d", callCount)
	}
}

func TestClient_WithRetry_ContextCancellation(t *testing.T) {
	client, err := NewClient("https://api.example.com", "test-token")
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())

	callCount := 0
	fn := func() error {
		callCount++
		if callCount == 1 {
			// Cancel context after first call
			cancel()
			return &APIError{StatusCode: 500, Message: "Internal Server Error"}
		}
		return nil
	}

	err = client.WithRetry(ctx, "test-operation", fn)
	if err != context.Canceled {
		t.Errorf("expected context.Canceled, got %v", err)
	}

	if callCount != 1 {
		t.Errorf("expected 1 call, got %d", callCount)
	}
}

func TestClient_calculateDelay(t *testing.T) {
	client, err := NewClient("https://api.example.com", "test-token")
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
		t.Run(tt.name, func(t *testing.T) {
			delay := client.calculateDelay(config, tt.attempt)

			if delay < tt.minDelay || delay > tt.maxDelay {
				t.Errorf("delay %v not in expected range [%v, %v]", delay, tt.minDelay, tt.maxDelay)
			}
		})
	}
}

func TestClient_calculateDelay_MaxDelay(t *testing.T) {
	client, err := NewClient("https://api.example.com", "test-token")
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	config := DefaultRetryConfig()

	// Test with a high attempt number that would exceed max delay
	delay := client.calculateDelay(config, 10)

	if delay > config.MaxDelay {
		t.Errorf("delay %v exceeds max delay %v", delay, config.MaxDelay)
	}
}

func TestClient_isRetryableError(t *testing.T) {
	client, err := NewClient("https://api.example.com", "test-token")
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	config := DefaultRetryConfig()

	tests := []struct {
		name     string
		err      error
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
		t.Run(tt.name, func(t *testing.T) {
			result := client.isRetryableError(tt.err, config)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestExponentialBackoff(t *testing.T) {
	tests := []struct {
		name      string
		attempt   int
		baseDelay time.Duration
		maxDelay  time.Duration
		minDelay  time.Duration
		maxResult time.Duration
	}{
		{
			name:      "zero attempt",
			attempt:   0,
			baseDelay: 1 * time.Second,
			maxDelay:  30 * time.Second,
			minDelay:  0,
			maxResult: 0,
		},
		{
			name:      "first attempt",
			attempt:   1,
			baseDelay: 1 * time.Second,
			maxDelay:  30 * time.Second,
			minDelay:  750 * time.Millisecond,
			maxResult: 1250 * time.Millisecond,
		},
		{
			name:      "second attempt",
			attempt:   2,
			baseDelay: 1 * time.Second,
			maxDelay:  30 * time.Second,
			minDelay:  1500 * time.Millisecond,
			maxResult: 2500 * time.Millisecond,
		},
		{
			name:      "max delay exceeded",
			attempt:   10,
			baseDelay: 1 * time.Second,
			maxDelay:  5 * time.Second,
			minDelay:  0,
			maxResult: 5 * time.Second,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ExponentialBackoff(tt.attempt, tt.baseDelay, tt.maxDelay)

			if tt.attempt == 0 {
				if result != 0 {
					t.Errorf("expected 0 for zero attempt, got %v", result)
				}
				return
			}

			if result < tt.minDelay || result > tt.maxResult {
				t.Errorf("result %v not in expected range [%v, %v]", result, tt.minDelay, tt.maxResult)
			}
		})
	}
}
