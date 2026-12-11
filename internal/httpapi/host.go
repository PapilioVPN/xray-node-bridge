package httpapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
)

type HostClient struct {
	http *http.Client
}

// New prepares access to the independent Main Node host sampler.
func NewHost(socket string) (*HostClient, error) {
	client, err := OpenUnix(socket)
	if err != nil {
		return nil, err
	}
	return &HostClient{http: client}, nil
}

func (h *HostClient) CloseIdleConnections() { h.http.CloseIdleConnections() }

func (h *HostClient) Stats(ctx context.Context) (HostStats, error) {
	out, err := Fetch[HostStats](ctx, h.http, http.MethodGet, "/host/stats", nil, 16<<10)
	if err != nil {
		return HostStats{}, fmt.Errorf("read Main Node host stats: %w", err)
	}
	return out, nil
}

// SystemStats composes independent owners. An unavailable engine does not
// erase the host result. An unreachable Main Node is an error, not warm-up.
func (h *HostClient) SystemStats(ctx context.Context, runtime func(context.Context) (Runtime, error)) (SystemStats, error) {
	if h == nil || runtime == nil {
		return SystemStats{}, errors.New("SystemStats requires host and engine clients")
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	type runtimeResult struct {
		stats Runtime
		err   error
	}
	backend := make(chan runtimeResult, 1)
	go func() {
		r, err := runtime(ctx)
		backend <- runtimeResult{r, err}
	}()
	hostReading, err := h.Stats(ctx)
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
