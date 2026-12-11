package xraynode

import (
	"context"
	"net/http"
	"net/url"
)

type BackendStats struct {
	ExecutionID string `json:"execution_id"`
	Goroutines  uint32 `json:"num_goroutine"`
	GC          uint32 `json:"num_gc"`
	Alloc       uint64 `json:"alloc,string"`
	TotalAlloc  uint64 `json:"total_alloc,string"`
	Sys         uint64 `json:"sys,string"`
	Mallocs     uint64 `json:"mallocs,string"`
	Frees       uint64 `json:"frees,string"`
	LiveObjects uint64 `json:"live_objects,string"`
	PauseNS     uint64 `json:"pause_total_ns,string"`
	Uptime      uint32 `json:"uptime"`
}

type TrafficScope string

const (
	UserTraffic     TrafficScope = "user"
	InboundTraffic  TrafficScope = "inbound"
	OutboundTraffic TrafficScope = "outbound"
)

// A nil name selects the entire scope. A non-nil name selects one user or tag.
type TrafficSelection struct {
	Scope TrafficScope
	Name  *string
}

type Counter struct {
	Name  string `json:"name"`
	Link  string `json:"link"`
	Type  string `json:"type"`
	Value int64  `json:"value,string"`
}

type TrafficStats struct {
	ExecutionID string    `json:"execution_id"`
	Stats       []Counter `json:"stats"`
}

type OnlineCount struct {
	ExecutionID string `json:"execution_id"`
	Name        string `json:"name"`
	Value       int64  `json:"value,string"`
}

type OnlineIPs struct {
	ExecutionID string           `json:"execution_id"`
	Name        string           `json:"name"`
	IPs         map[string]int64 `json:"ips"`
}

func (c *Client) BackendStats(ctx context.Context) (BackendStats, error) {
	return fetch[BackendStats](ctx, c, http.MethodGet, "/stats/runtime", nil, 16<<10)
}

func (c *Client) ReadTraffic(ctx context.Context, s TrafficSelection) (TrafficStats, error) {
	return fetch[TrafficStats](ctx, c, http.MethodGet, "/stats/traffic?"+s.query(), nil, maxNativeJSONReply)
}

// ResetTraffic obtains and zeroes the selected native counters. Do not retry
// on an interrupted or unconfirmed result: the original reset may have executed.
func (c *Client) ResetTraffic(ctx context.Context, s TrafficSelection) (TrafficStats, error) {
	return fetch[TrafficStats](ctx, c, http.MethodPost, "/stats/traffic/reset?"+s.query(), nil, maxNativeJSONReply)
}

func (c *Client) UserOnlineCount(ctx context.Context, email string) (OnlineCount, error) {
	path := "/stats/online/count?" + url.Values{"email": {email}}.Encode()
	return fetch[OnlineCount](ctx, c, http.MethodGet, path, nil, 16<<10)
}

func (c *Client) UserOnlineIPs(ctx context.Context, email string) (OnlineIPs, error) {
	path := "/stats/online/ips?" + url.Values{"email": {email}}.Encode()
	return fetch[OnlineIPs](ctx, c, http.MethodGet, path, nil, maxNativeJSONReply)
}

func (s TrafficSelection) query() string {
	q := url.Values{"scope": {string(s.Scope)}}
	if s.Name != nil {
		q.Set("name", *s.Name)
	}
	return q.Encode()
}
