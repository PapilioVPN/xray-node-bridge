package xraynode

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
)

type TrafficScope string

const (
	UserTraffic     TrafficScope = "user"
	InboundTraffic  TrafficScope = "inbound"
	OutboundTraffic TrafficScope = "outbound"
)

// TrafficSelection addresses a scope as a group when Name is nil,
// or selects the counters of a named entity otherwise.
type TrafficSelection struct {
	Scope TrafficScope
	Name  *string
}

type TrafficCounter struct {
	Name  string `json:"name"`
	Link  string `json:"link"`
	Type  string `json:"type"`
	Value int64  `json:"value,string"`
}

type TrafficSample struct {
	InstanceID  string           `json:"instance_id"`
	ExecutionID string           `json:"execution_id"`
	Counters    []TrafficCounter `json:"counters"`
}

func (c *Client) ReadTraffic(ctx context.Context, selection TrafficSelection) (TrafficSample, error) {
	return c.traffic(ctx, http.MethodGet, "/traffic", selection)
}

// ResetTraffic returns values observed during reset. Do not retry an
// unconfirmed reset automatically, as it may already have taken effect.
func (c *Client) ResetTraffic(ctx context.Context, selection TrafficSelection) (TrafficSample, error) {
	return c.traffic(ctx, http.MethodPost, "/traffic/reset", selection)
}

func (c *Client) traffic(ctx context.Context, method, endpoint string, selection TrafficSelection) (TrafficSample, error) {
	query := url.Values{"scope": {string(selection.Scope)}}
	if selection.Name != nil {
		query.Set("name", *selection.Name)
	}
	data, err := c.requestBounded(ctx, method, c.baseURL+endpoint+"?"+query.Encode(), 64<<20)
	if err != nil {
		return TrafficSample{}, err
	}
	var sample TrafficSample
	if err := json.Unmarshal(data, &sample); err != nil {
		return TrafficSample{}, fmt.Errorf("decode traffic counters: %w", err)
	}
	if sample.InstanceID != c.instance || !executionPattern.MatchString(sample.ExecutionID) || sample.Counters == nil {
		return TrafficSample{}, errors.New("invalid or misidentified traffic response")
	}
	return sample, nil
}
