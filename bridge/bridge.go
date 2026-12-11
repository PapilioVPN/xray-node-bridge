// Package bridge is the typed Go client for Xray Node.
package bridge

import (
	"context"
	"iter"

	"github.com/PapilioVPN/xray-node-bridge/internal/grpcapi"
	"github.com/PapilioVPN/xray-node-bridge/internal/httpapi"
	"google.golang.org/grpc"
)

// Client owns its connection to one Node. It is safe for concurrent calls.
// Reuse it across operations and close its idle connections when finished.
type Client struct {
	api       nodeClient
	closeIdle func()
}

type nodeClient interface {
	Start(context.Context, StartRequest) (Info, error)
	ValidateConfig(context.Context, StartRequest) error
	ListInbounds(context.Context) (HandlerTags, error)
	ListOutbounds(context.Context) (HandlerTags, error)
	CountInboundUsers(context.Context, string) (InboundUserCount, error)
	HasInboundUser(context.Context, string, string) (InboundMembership, error)
	Info(context.Context) (Info, error)
	Stop(context.Context) error
	SyncOne(context.Context, User) (Info, error)
	Replace(context.Context, []User) (Info, error)
	SyncBatch(context.Context, iter.Seq[UserChunk]) (Info, error)
	ListRules(context.Context) (Rules, error)
	Balancer(context.Context, string) (BalancerInfo, error)
	TestRoute(context.Context, TestRequest) (RouteResult, error)
	AddRule(context.Context, AddRequest) error
	RemoveRule(context.Context, string) error
	OverrideBalancer(context.Context, string, string) error
	Runtime(context.Context) (Runtime, error)
	ReadTraffic(context.Context, TrafficSelection) (TrafficStats, error)
	ResetTraffic(context.Context, TrafficSelection) (TrafficStats, error)
	OnlineCount(context.Context, string) (OnlineCount, error)
	OnlineIPs(context.Context, string) (OnlineIPs, error)
	Latency(context.Context, string) (OutboundLatency, error)
	OpenLogs(context.Context) (LogStream, error)
}

// New prepares a client for the HTTP management API on an absolute Unix
// socket path. It does not dial until the first request.
func New(socket string) (*Client, error) {
	http, err := httpapi.New(socket)
	if err != nil {
		return nil, err
	}
	return &Client{api: http, closeIdle: http.CloseIdleConnections}, nil
}

// NewGRPC borrows a configured Xray Node management connection. The caller
// owns the connection, its credentials, retry configuration and Close.
func NewGRPC(connection grpc.ClientConnInterface) (*Client, error) {
	api, err := grpcapi.New(connection)
	if err != nil {
		return nil, err
	}
	return &Client{api: api}, nil
}

// CloseIdleConnections releases HTTP idle sockets without interrupting active
// requests. It does not close a caller-owned gRPC connection.
func (c *Client) CloseIdleConnections() {
	if c.closeIdle != nil {
		c.closeIdle()
	}
}

// Start waits for native readiness. Once accepted, the operation can complete
// even if the caller disconnects. Use Info after an ambiguous response.
func (c *Client) Start(ctx context.Context, req StartRequest) (Info, error) {
	return c.api.Start(ctx, req)
}

// Info returns the daemon version and the current execution if running.
func (c *Client) Info(ctx context.Context) (Info, error) { return c.api.Info(ctx) }

// Stop waits for the execution to exit before acknowledging.
func (c *Client) Stop(ctx context.Context) error { return c.api.Stop(ctx) }

// SyncOne updates one user's live assignments. It can partially apply on error.
func (c *Client) SyncOne(ctx context.Context, user User) (Info, error) {
	return c.api.SyncOne(ctx, user)
}

// Replace applies a complete managed snapshot. A non-nil empty slice clears it.
func (c *Client) Replace(ctx context.Context, users []User) (Info, error) {
	return c.api.Replace(ctx, users)
}

// SyncBatch streams a live update through the first last-marked chunk.
// Node validates the sequence before applying it. Started writes can be partial.
func (c *Client) SyncBatch(ctx context.Context, chunks iter.Seq[UserChunk]) (Info, error) {
	return c.api.SyncBatch(ctx, chunks)
}

// ListRules returns the active native routing rules in order.
func (c *Client) ListRules(ctx context.Context) (Rules, error) { return c.api.ListRules(ctx) }

// Balancer returns the selected candidates and override for a tagged balancer.
func (c *Client) Balancer(ctx context.Context, tag string) (BalancerInfo, error) {
	return c.api.Balancer(ctx, tag)
}

// TestRoute evaluates a route without opening a data connection.
func (c *Client) TestRoute(ctx context.Context, input TestRequest) (RouteResult, error) {
	return c.api.TestRoute(ctx, input)
}

// AddRule changes the active execution only.
func (c *Client) AddRule(ctx context.Context, input AddRequest) error {
	return c.api.AddRule(ctx, input)
}

// RemoveRule removes a rule by tag from the current execution.
func (c *Client) RemoveRule(ctx context.Context, tag string) error {
	return c.api.RemoveRule(ctx, tag)
}

// OverrideBalancer changes the override for a balancer. An empty target clears it.
func (c *Client) OverrideBalancer(ctx context.Context, balancer, target string) error {
	return c.api.OverrideBalancer(ctx, balancer, target)
}

// Runtime reads runtime statistics from the active Xray instance.
func (c *Client) Runtime(ctx context.Context) (Runtime, error) { return c.api.Runtime(ctx) }

// ReadTraffic reads counters without changing them.
func (c *Client) ReadTraffic(ctx context.Context, selection TrafficSelection) (TrafficStats, error) {
	return c.api.ReadTraffic(ctx, selection)
}

// ResetTraffic obtains and resets counters. Do not retry an uncertain reset.
func (c *Client) ResetTraffic(ctx context.Context, selection TrafficSelection) (TrafficStats, error) {
	return c.api.ResetTraffic(ctx, selection)
}

// OnlineCount reads the native address count for an account.
func (c *Client) OnlineCount(ctx context.Context, email string) (OnlineCount, error) {
	return c.api.OnlineCount(ctx, email)
}

// OnlineIPs reads native online addresses for an account.
func (c *Client) OnlineIPs(ctx context.Context, email string) (OnlineIPs, error) {
	return c.api.OnlineIPs(ctx, email)
}

// Latency reads existing observations. It does not trigger a new probe.
func (c *Client) Latency(ctx context.Context, name string) (OutboundLatency, error) {
	return c.api.Latency(ctx, name)
}

// OpenLogs follows the active execution. The caller owns the returned stream.
func (c *Client) OpenLogs(ctx context.Context) (LogStream, error) {
	return c.api.OpenLogs(ctx)
}

// HostClient talks to Main Node on its separate management socket.
type HostClient struct{ http *httpapi.HostClient }

// NewHost prepares access to Main Node without dialing.
func NewHost(socket string) (*HostClient, error) {
	http, err := httpapi.NewHost(socket)
	if err != nil {
		return nil, err
	}
	return &HostClient{http: http}, nil
}

// CloseIdleConnections releases idle connections to Main Node.
func (h *HostClient) CloseIdleConnections() { h.http.CloseIdleConnections() }

// Stats reads the latest host sample, independently of any Xray execution.
func (h *HostClient) Stats(ctx context.Context) (HostStats, error) { return h.http.Stats(ctx) }

// SystemStats combines the host sample with engine uptime when available.
func (h *HostClient) SystemStats(ctx context.Context, engine *Client) (SystemStats, error) {
	if engine == nil {
		return h.http.SystemStats(ctx, nil)
	}
	return h.http.SystemStats(ctx, engine.Runtime)
}
