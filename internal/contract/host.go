package contract

import "time"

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
