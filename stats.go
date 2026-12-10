package xraynode

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

// BackendStats are native Go runtime counters from the identified Xray
// execution. They do not measure host usage or traffic readiness.
type BackendStats struct {
	InstanceID    string `json:"instance_id"`
	ExecutionID   string `json:"execution_id"`
	Goroutines    uint32 `json:"goroutines"`
	GCCycles      uint32 `json:"gc_cycles"`
	AllocBytes    uint64 `json:"alloc_bytes,string"`
	TotalAlloc    uint64 `json:"total_alloc_bytes,string"`
	SysBytes      uint64 `json:"sys_bytes,string"`
	Mallocs       uint64 `json:"mallocs,string"`
	Frees         uint64 `json:"frees,string"`
	LiveObjects   uint64 `json:"live_objects,string"`
	PauseTotalNS  uint64 `json:"pause_total_ns,string"`
	UptimeSeconds uint32 `json:"uptime_seconds"`
}

func (c *Client) BackendStats(ctx context.Context) (BackendStats, error) {
	data, err := c.request(ctx, http.MethodGet, c.baseURL+"/backend-stats")
	if err != nil {
		return BackendStats{}, err
	}
	var sample BackendStats
	if err := json.Unmarshal(data, &sample); err != nil {
		return BackendStats{}, fmt.Errorf("decode backend stats: %w", err)
	}
	if sample.InstanceID != c.instance || !executionPattern.MatchString(sample.ExecutionID) {
		return BackendStats{}, errors.New("backend stats do not identify the expected Xray execution")
	}
	return sample, nil
}
