package httpapi

import (
	"context"
	"net/http"
	"net/url"
)

// Latency returns existing Xray observations. Empty name selects
// all eligible outbounds. The call does not trigger a new probe.
func (c *Client) Latency(ctx context.Context, name string) (OutboundLatency, error) {
	return Fetch[OutboundLatency](ctx, c.http, http.MethodGet,
		"/stats/latency?"+url.Values{"name": {name}}.Encode(), nil, NativeReplyLimit)
}
