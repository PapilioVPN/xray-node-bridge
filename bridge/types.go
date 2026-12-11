package bridge

import "github.com/PapilioVPN/xray-node-bridge/internal/contract"

// Public requests and responses are shared with the private client adapter.
type (
	Info              = contract.Info
	APIError          = contract.Error
	StartRequest      = contract.StartRequest
	User              = contract.User
	UserChunk         = contract.UserChunk
	Proxies           = contract.Proxies
	VMess             = contract.VMess
	VLESS             = contract.VLESS
	Trojan            = contract.Trojan
	Shadowsocks       = contract.Shadowsocks
	WireGuard         = contract.WireGuard
	Hysteria          = contract.Hysteria
	MASQUE            = contract.MASQUE
	Rule              = contract.Rule
	Rules             = contract.Rules
	BalancerInfo      = contract.BalancerInfo
	TestRequest       = contract.TestRequest
	RouteResult       = contract.RouteResult
	AddRequest        = contract.AddRequest
	Runtime           = contract.Runtime
	TrafficScope      = contract.TrafficScope
	TrafficSelection  = contract.TrafficSelection
	Counter           = contract.Counter
	TrafficStats      = contract.TrafficStats
	OnlineCount       = contract.OnlineCount
	OnlineIPs         = contract.OnlineIPs
	OutboundLatency   = contract.OutboundLatency
	Latency           = contract.Latency
	LogRecord         = contract.Record
	LogStream         = contract.LogStream
	HostStats         = contract.HostStats
	SystemStats       = contract.SystemStats
	HandlerTags       = contract.HandlerTags
	InboundUserCount  = contract.InboundUserCount
	InboundMembership = contract.InboundMembership
)

const (
	UserTraffic     = contract.UserTraffic
	InboundTraffic  = contract.InboundTraffic
	OutboundTraffic = contract.OutboundTraffic
)
