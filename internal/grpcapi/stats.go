package grpcapi

import (
	"context"

	"github.com/PapilioVPN/xray-node-bridge/internal/contract"
	"github.com/PapilioVPN/xray-node-bridge/internal/grpcapi/nodev1"
	"google.golang.org/grpc"
)

func (c *Client) Runtime(ctx context.Context) (contract.Runtime, error) {
	p, err := c.node.Runtime(ctx, &nodev1.Empty{})
	if err != nil {
		return contract.Runtime{}, decodeError(ctx, err)
	}
	return contract.Runtime{ExecutionID: p.GetExecutionId(), Goroutines: p.GetGoroutines(), GC: p.GetGc(),
		Alloc: p.GetAlloc(), TotalAlloc: p.GetTotalAlloc(), Sys: p.GetSys(), Mallocs: p.GetMallocs(), Frees: p.GetFrees(),
		LiveObjects: p.GetLiveObjects(), PauseNS: p.GetPauseNs(), Uptime: p.GetUptime()}, nil
}

func (c *Client) ReadTraffic(ctx context.Context, selection contract.TrafficSelection) (contract.TrafficStats, error) {
	p, err := c.node.ReadTraffic(ctx, selectionRequest(selection), grpc.MaxCallRecvMsgSize(maxMessageBytes))
	return traffic(ctx, p, err)
}

func (c *Client) ResetTraffic(ctx context.Context, selection contract.TrafficSelection) (contract.TrafficStats, error) {
	p, err := c.node.ResetTraffic(ctx, selectionRequest(selection), grpc.MaxCallRecvMsgSize(maxMessageBytes))
	return traffic(ctx, p, err)
}

func selectionRequest(s contract.TrafficSelection) *nodev1.TrafficSelection {
	return &nodev1.TrafficSelection{Scope: string(s.Scope), Name: s.Name}
}

func traffic(ctx context.Context, out *nodev1.TrafficStats, err error) (contract.TrafficStats, error) {
	if err != nil {
		return contract.TrafficStats{}, decodeError(ctx, err)
	}
	counters := make([]contract.Counter, len(out.GetStats()))
	for i, v := range out.GetStats() {
		counters[i] = contract.Counter{Name: v.GetName(), Link: v.GetLink(), Type: v.GetType(), Value: v.GetValue()}
	}
	return contract.TrafficStats{ExecutionID: out.GetExecutionId(), Stats: counters}, nil
}

func (c *Client) OnlineCount(ctx context.Context, email string) (contract.OnlineCount, error) {
	p, err := c.node.OnlineCount(ctx, &nodev1.Email{Email: email})
	if err != nil {
		return contract.OnlineCount{}, decodeError(ctx, err)
	}
	return contract.OnlineCount{ExecutionID: p.GetExecutionId(), Name: p.GetName(), Value: p.GetValue()}, nil
}

func (c *Client) OnlineIPs(ctx context.Context, email string) (contract.OnlineIPs, error) {
	p, err := c.node.OnlineIPs(ctx, &nodev1.Email{Email: email}, grpc.MaxCallRecvMsgSize(maxMessageBytes))
	if err != nil {
		return contract.OnlineIPs{}, decodeError(ctx, err)
	}
	ips := p.GetIps()
	if ips == nil {
		// A successful lookup knows this user even when no address is online.
		ips = map[string]int64{}
	}
	return contract.OnlineIPs{ExecutionID: p.GetExecutionId(), Name: p.GetName(), IPs: ips}, nil
}

func (c *Client) Latency(ctx context.Context, name string) (contract.OutboundLatency, error) {
	out, err := c.node.Latency(ctx, &nodev1.Tag{Tag: name}, grpc.MaxCallRecvMsgSize(maxMessageBytes))
	if err != nil {
		return contract.OutboundLatency{}, decodeError(ctx, err)
	}
	latencies := make([]contract.Latency, len(out.GetLatencies()))
	for i, p := range out.GetLatencies() {
		latencies[i] = contract.Latency{Name: p.GetName(), Alive: p.GetAlive(), Delay: p.GetDelay(), Link: p.GetLink(),
			LastSeenTime: p.GetLastSeenTime(), LastTryTime: p.GetLastTryTime(), Source: p.GetSource()}
	}
	return contract.OutboundLatency{ExecutionID: out.GetExecutionId(), Latencies: latencies}, nil
}
