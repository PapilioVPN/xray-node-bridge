package httpapi

import (
	"context"
	"net/http"
)

// Start awaits native readiness. Once a request has been accepted, caller
// cancellation does not stop it. Read Info after an ambiguous response.
func (c *Client) Start(ctx context.Context, input StartRequest) (Info, error) {
	return RequestInfo(ctx, c.http, http.MethodPost, "/start", input)
}

// Info returns the daemon version and the current execution if running.
func (c *Client) Info(ctx context.Context) (Info, error) {
	return RequestInfo(ctx, c.http, http.MethodGet, "/info", nil)
}

// Stop waits for the current process to exit before acknowledging.
func (c *Client) Stop(ctx context.Context) error {
	return NoContent(ctx, c.http, http.MethodPost, "/stop", nil)
}
