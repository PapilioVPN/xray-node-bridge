package xraynode

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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
	return getStats[BackendStats](ctx, c, http.MethodGet, "/stats/runtime", 16<<10)
}

func (c *Client) ReadTraffic(ctx context.Context, s TrafficSelection) (TrafficStats, error) {
	return getStats[TrafficStats](ctx, c, http.MethodGet, "/stats/traffic?"+s.query(), maxStatsReply)
}

// ResetTraffic obtains and zeroes the selected native counters. Do not retry
// on an interrupted or unconfirmed result: the original reset may have executed.
func (c *Client) ResetTraffic(ctx context.Context, s TrafficSelection) (TrafficStats, error) {
	return getStats[TrafficStats](ctx, c, http.MethodPost, "/stats/traffic/reset?"+s.query(), maxStatsReply)
}

func (c *Client) UserOnlineCount(ctx context.Context, email string) (OnlineCount, error) {
	path := "/stats/online/count?" + url.Values{"email": {email}}.Encode()
	return getStats[OnlineCount](ctx, c, http.MethodGet, path, 16<<10)
}

func (c *Client) UserOnlineIPs(ctx context.Context, email string) (OnlineIPs, error) {
	path := "/stats/online/ips?" + url.Values{"email": {email}}.Encode()
	return getStats[OnlineIPs](ctx, c, http.MethodGet, path, maxStatsReply)
}

func (s TrafficSelection) query() string {
	q := url.Values{"scope": {string(s.Scope)}}
	if s.Name != nil {
		q.Set("name", *s.Name)
	}
	return q.Encode()
}

// Native protobuf responses are limited to 64 MiB. JSON may be larger
// after escaping and after expanding records into named fields.
const maxStatsReply = 512 << 20

func getStats[T any](ctx context.Context, c *Client, method, path string, limit int64) (T, error) {
	var result T
	r, err := c.call(ctx, method, path, nil, http.StatusOK)
	if err != nil {
		return result, err
	}
	defer r.Body.Close()
	reader := &io.LimitedReader{R: r.Body, N: limit + 1}
	dec := json.NewDecoder(reader)
	if err := dec.Decode(&result); err != nil {
		return result, fmt.Errorf("decode Xray Node statistics: %w", err)
	}
	if err := dec.Decode(new(json.RawMessage)); err != io.EOF || reader.N == 0 {
		return result, errors.New("invalid or oversized Xray Node stats reply")
	}
	return result, nil
}
