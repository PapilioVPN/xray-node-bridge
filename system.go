package xraynode

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

type HostClient struct {
	http *http.Client
}

// NewHost prepares access to the independent Main Node host sampler.
func NewHost(socket string) (*HostClient, error) {
	client, err := unixHTTPClient(socket)
	if err != nil {
		return nil, err
	}
	return &HostClient{http: client}, nil
}

func (h *HostClient) CloseIdleConnections() { h.http.CloseIdleConnections() }

type HostStats struct {
	Ready                  bool      `json:"sample_available"`
	SampledAt              time.Time `json:"sampled_at,omitzero"`
	MemTotal               uint64    `json:"mem_total,string"`
	MemUsed                uint64    `json:"mem_used,string"`
	CPUCores               uint64    `json:"cpu_cores"`
	CPUUsage               float64   `json:"cpu_usage"`
	IncomingBandwidthSpeed uint64    `json:"incoming_bandwidth_speed,string"`
	OutgoingBandwidthSpeed uint64    `json:"outgoing_bandwidth_speed,string"`
}

type SystemStats struct {
	HostStats
	// Uptime is Xray uptime in seconds, not host boot age. As in the
	// pinned reference, the fallback before an engine sample is zero.
	Uptime          uint64 `json:"uptime"`
	EngineAvailable bool   `json:"engine_uptime_available"`
}

func (h *HostClient) Stats(ctx context.Context) (HostStats, error) {
	r, err := request(ctx, h.http, http.MethodGet, "http://node/v1/host/stats", nil, http.StatusOK)
	if err != nil {
		return HostStats{}, fmt.Errorf("read Main Node host stats: %w", err)
	}
	defer r.Body.Close()
	var out HostStats
	if err := decode(r.Body, &out); err != nil {
		return HostStats{}, fmt.Errorf("decode Main Node host stats: %w", err)
	}
	return out, nil
}

// SystemStats composes independent owners. An unavailable engine does not
// erase the host result. An unreachable Main Node is an error, not warm-up.
func (c *Client) SystemStats(ctx context.Context, host *HostClient) (SystemStats, error) {
	if host == nil {
		return SystemStats{}, errors.New("SystemStats requires a Main Node host client")
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	type runtimeResult struct {
		stats BackendStats
		err   error
	}
	backend := make(chan runtimeResult, 1)
	go func() {
		r, err := c.BackendStats(ctx)
		backend <- runtimeResult{r, err}
	}()
	hostReading, err := host.Stats(ctx)
	if err != nil {
		return SystemStats{}, err
	}
	select {
	case <-ctx.Done():
		return SystemStats{}, ctx.Err()
	case result := <-backend:
		if err := ctx.Err(); err != nil {
			return SystemStats{}, err
		}
		out := SystemStats{HostStats: hostReading}
		if result.err == nil {
			out.EngineAvailable = true
			out.Uptime = uint64(result.stats.Uptime)
		}
		return out, nil
	}
}
