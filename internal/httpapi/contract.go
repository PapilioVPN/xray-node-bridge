package httpapi

import "github.com/PapilioVPN/xray-node-bridge/internal/contract"

type (
	Info             = contract.Info
	Error            = contract.Error
	User             = contract.User
	Proxies          = contract.Proxies
	VMess            = contract.VMess
	VLESS            = contract.VLESS
	Trojan           = contract.Trojan
	Shadowsocks      = contract.Shadowsocks
	WireGuard        = contract.WireGuard
	Hysteria         = contract.Hysteria
	MASQUE           = contract.MASQUE
	StartRequest     = contract.StartRequest
	UserChunk        = contract.UserChunk
	Rule             = contract.Rule
	Rules            = contract.Rules
	BalancerInfo     = contract.BalancerInfo
	TestRequest      = contract.TestRequest
	RouteResult      = contract.RouteResult
	AddRequest       = contract.AddRequest
	Runtime          = contract.Runtime
	TrafficScope     = contract.TrafficScope
	TrafficSelection = contract.TrafficSelection
	Counter          = contract.Counter
	TrafficStats     = contract.TrafficStats
	OnlineCount      = contract.OnlineCount
	OnlineIPs        = contract.OnlineIPs
	Latency          = contract.Latency
	OutboundLatency  = contract.OutboundLatency
	Record           = contract.Record
	HostStats        = contract.HostStats
	SystemStats      = contract.SystemStats
	LogStream        = contract.LogStream
)

const (
	UserTraffic     = contract.UserTraffic
	InboundTraffic  = contract.InboundTraffic
	OutboundTraffic = contract.OutboundTraffic
)
