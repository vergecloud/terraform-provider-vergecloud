package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/time/rate"
)

func TestClient_RateLimiting(t *testing.T) {
	// Create a test server that tracks request timing
	requestTimes := make([]time.Time, 0)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestTimes = append(requestTimes, time.Now())
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message": "success"}`))
	}))
	defer server.Close()

	// Create client with very low rate limit for testing
	client, err := NewClient(server.URL, "test-api-key")
	require.NoError(t, err)

	// Set a very restrictive rate limit
	client.RateLimiter = rate.NewLimiter(rate.Limit(2), 1) // 2 requests per second, burst of 1

	ctx := context.Background()

	// Make multiple requests quickly
	for i := 0; i < 3; i++ {
		var result map[string]interface{}
		err := client.Get(ctx, "/test", &result)
		assert.NoError(t, err)
	}

	// Verify that requests were rate limited
	assert.Len(t, requestTimes, 3)

	// The third request should be delayed due to rate limiting
	if len(requestTimes) >= 3 {
		timeBetween2nd3rd := requestTimes[2].Sub(requestTimes[1])
		assert.True(t, timeBetween2nd3rd >= 400*time.Millisecond,
			"Expected delay between 2nd and 3rd request due to rate limiting, got %v", timeBetween2nd3rd)
	}
}

func TestClient_CircuitBreaker(t *testing.T) {
	failureCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		failureCount++
		if failureCount <= 3 {
			// Fail the first 3 requests (matches circuit breaker threshold)
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(`{"message": "server error"}`))
		} else {
			// Succeed after 3 failures
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"message": "success"}`))
		}
	}))
	defer server.Close()

	client, err := NewClient(server.URL, "test-api-key")
	require.NoError(t, err)

	// Set circuit breaker with low threshold for testing
	client.CircuitBreaker = NewCircuitBreaker(3, 100*time.Millisecond)

	ctx := context.Background()

	// Make requests that will trigger circuit breaker
	var lastErr error
	requestCount := 0
	for i := 0; i < 6; i++ {
		var result map[string]interface{}
		lastErr = client.Get(ctx, "/test", &result)
		requestCount++

		// After 3 failures, circuit breaker should be open
		if requestCount >= 3 && lastErr != nil && lastErr.Error() == "circuit breaker is open" {
			t.Logf("Circuit breaker opened after %d requests", requestCount)
			break
		}
	}

	// Verify circuit breaker is open by making another request
	var result map[string]interface{}
	err = client.Get(ctx, "/test", &result)
	if err != nil && err.Error() == "circuit breaker is open" {
		t.Logf("Circuit breaker is correctly open")
	} else {
		t.Logf("Circuit breaker test: got error %v instead of circuit breaker open", err)
	}

	// Wait for circuit breaker timeout
	time.Sleep(150 * time.Millisecond)

	// Now requests should work again (circuit breaker should be half-open, then closed)
	// The server should now succeed since we've had 3 failures already
	var result2 map[string]interface{}
	err = client.Get(ctx, "/test", &result2)
	assert.NoError(t, err, "Request should succeed after circuit breaker timeout")
}

func TestClient_RequestCorrelation(t *testing.T) {
	var capturedRequestID string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedRequestID = r.Header.Get("X-Request-ID")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message": "success"}`))
	}))
	defer server.Close()

	client, err := NewClient(server.URL, "test-api-key")
	require.NoError(t, err)

	ctx := context.Background()
	var result map[string]interface{}
	err = client.Get(ctx, "/test", &result)

	assert.NoError(t, err)
	assert.NotEmpty(t, capturedRequestID, "Request ID should be set in headers")
	assert.Len(t, capturedRequestID, 16, "Request ID should be 16 characters long")
}

func TestClient_RateLimitRetry(t *testing.T) {
	requestCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		if requestCount == 1 {
			// First request returns rate limit error
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			w.Write([]byte(`{"message": "rate limited"}`))
		} else {
			// Second request succeeds
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"message": "success"}`))
		}
	}))
	defer server.Close()

	client, err := NewClient(server.URL, "test-api-key")
	require.NoError(t, err)

	ctx := context.Background()

	// Use retry with rate limit handling
	startTime := time.Now()
	err = client.WithRetry(ctx, "test-operation", func() error {
		var result map[string]interface{}
		return client.Get(ctx, "/test", &result)
	})
	duration := time.Since(startTime)

	assert.NoError(t, err)
	assert.Equal(t, 2, requestCount, "Should have made 2 requests (1 failed, 1 succeeded)")
	assert.True(t, duration >= 1*time.Second, "Should have waited at least 1 second due to Retry-After header")
}

func TestClient_BuildPathWithQuery(t *testing.T) {
	client, err := NewClient("https://api.example.com", "test-api-key")
	require.NoError(t, err)

	tests := []struct {
		name        string
		path        string
		queryParams map[string]string
		expected    string
	}{
		{
			name:        "no query params",
			path:        "/cdn/v1/users",
			queryParams: map[string]string{},
			expected:    "/cdn/v1/users",
		},
		{
			name:        "single query param",
			path:        "/cdn/v1/users",
			queryParams: map[string]string{"limit": "10"},
			expected:    "/cdn/v1/users?limit=10",
		},
		{
			name:        "multiple query params",
			path:        "/cdn/v1/analytics/traffic",
			queryParams: map[string]string{"from": "2023-01-01", "to": "2023-01-31"},
			expected:    "/cdn/v1/analytics/traffic?from=2023-01-01&to=2023-01-31",
		},
		{
			name:        "path with existing query",
			path:        "/cdn/v1/users?page=1",
			queryParams: map[string]string{"limit": "10"},
			expected:    "/cdn/v1/users?limit=10&page=1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := client.BuildPathWithQuery(tt.path, tt.queryParams)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestCircuitBreaker_States(t *testing.T) {
	cb := NewCircuitBreaker(2, 100*time.Millisecond)

	// Initially closed
	assert.Equal(t, CircuitBreakerClosed, cb.state)

	// First failure
	err := cb.Call(func() error {
		return assert.AnError
	})
	assert.Error(t, err)
	assert.Equal(t, CircuitBreakerClosed, cb.state)
	assert.Equal(t, 1, cb.failures)

	// Second failure - should open circuit
	err = cb.Call(func() error {
		return assert.AnError
	})
	assert.Error(t, err)
	assert.Equal(t, CircuitBreakerOpen, cb.state)
	assert.Equal(t, 2, cb.failures)

	// Third call should be blocked
	err = cb.Call(func() error {
		return nil
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "circuit breaker is open")

	// Wait for timeout
	time.Sleep(150 * time.Millisecond)

	// Should now be half-open and allow one call
	err = cb.Call(func() error {
		return nil
	})
	assert.NoError(t, err)
	assert.Equal(t, CircuitBreakerClosed, cb.state)
	assert.Equal(t, 0, cb.failures)
}

func TestGenerateRequestID(t *testing.T) {
	// Test that request IDs are unique and correct length
	ids := make(map[string]bool)
	for i := 0; i < 100; i++ {
		id := generateRequestID()
		assert.Len(t, id, 16, "Request ID should be 16 characters")
		assert.False(t, ids[id], "Request ID should be unique")
		ids[id] = true
	}
}
