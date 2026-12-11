package contract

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
