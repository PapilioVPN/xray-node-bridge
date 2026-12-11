package contract

type Runtime struct {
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

const (
	UserTraffic     TrafficScope = "user"
	InboundTraffic  TrafficScope = "inbound"
	OutboundTraffic TrafficScope = "outbound"
)
