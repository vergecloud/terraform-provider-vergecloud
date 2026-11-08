package client

import (
	"context"
	"errors"
	"net/http"

	cdn "github.com/vergecloud/cdn-go-sdk"
)

// AuthContext returns a context carrying the API key used by generated SDK calls.
func (c *Client) AuthContext(ctx context.Context) context.Context {
	return c.withAuth(ctx)
}

// SDKError converts generated SDK errors into *APIError so callers can use
// IsNotFoundError and consistent diagnostics.
func SDKError(err error, response *http.Response) error {
	if err == nil {
		return nil
	}

	statusCode := 0
	if response != nil {
		statusCode = response.StatusCode
	}

	var openAPIError cdn.GenericOpenAPIError
	if errors.As(err, &openAPIError) || statusCode >= http.StatusBadRequest {
		if statusCode == 0 {
			statusCode = http.StatusBadGateway
		}

		return &APIError{
			StatusCode: statusCode,
			Message:    err.Error(),
		}
	}

	return err
}
