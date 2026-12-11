package xraynode

import (
	"context"
	"net/http"
	"net/url"
)

type Latency struct {
	Name         string `json:"name"`
	Alive        bool   `json:"alive"`
	Delay        int64  `json:"delay,string"`
	Link         string `json:"link"`
	LastSeenTime int64  `json:"last_seen_time"`
	LastTryTime  int64  `json:"last_try_time"`
	Source       string `json:"source"`
}

type OutboundLatency struct {
	ExecutionID string    `json:"execution_id"`
	Latencies   []Latency `json:"latencies"`
}

// OutboundLatency returns existing Xray observations. Empty name selects
// all eligible outbounds. The call does not trigger a new probe.
func (c *Client) OutboundLatency(ctx context.Context, name string) (OutboundLatency, error) {
	return fetch[OutboundLatency](ctx, c, http.MethodGet,
		"/stats/latency?"+url.Values{"name": {name}}.Encode(), nil, maxNativeJSONReply)
}
