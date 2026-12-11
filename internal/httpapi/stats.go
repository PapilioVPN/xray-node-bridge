package httpapi

import (
	"context"
	"net/http"
	"net/url"
)

// A nil name selects the entire scope. A non-nil name selects one user or tag.

func (c *Client) Runtime(ctx context.Context) (Runtime, error) {
	return Fetch[Runtime](ctx, c.http, http.MethodGet, "/stats/runtime", nil, 16<<10)
}

func (c *Client) ReadTraffic(ctx context.Context, s TrafficSelection) (TrafficStats, error) {
	return Fetch[TrafficStats](ctx, c.http, http.MethodGet, "/stats/traffic?"+trafficQuery(s), nil, NativeReplyLimit)
}

// ResetTraffic obtains and zeroes the selected native counters. Do not retry
// on an interrupted or unconfirmed result: the original reset may have executed.
func (c *Client) ResetTraffic(ctx context.Context, s TrafficSelection) (TrafficStats, error) {
	return Fetch[TrafficStats](ctx, c.http, http.MethodPost, "/stats/traffic/reset?"+trafficQuery(s), nil, NativeReplyLimit)
}

func (c *Client) OnlineCount(ctx context.Context, email string) (OnlineCount, error) {
	path := "/stats/online/count?" + url.Values{"email": {email}}.Encode()
	return Fetch[OnlineCount](ctx, c.http, http.MethodGet, path, nil, 16<<10)
}

func (c *Client) OnlineIPs(ctx context.Context, email string) (OnlineIPs, error) {
	path := "/stats/online/ips?" + url.Values{"email": {email}}.Encode()
	return Fetch[OnlineIPs](ctx, c.http, http.MethodGet, path, nil, NativeReplyLimit)
}

func trafficQuery(s TrafficSelection) string {
	q := url.Values{"scope": {string(s.Scope)}}
	if s.Name != nil {
		q.Set("name", *s.Name)
	}
	return q.Encode()
}
