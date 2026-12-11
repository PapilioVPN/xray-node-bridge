package xraynode_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	xraynode "github.com/PapilioVPN/xray-node-bridge"
)

func TestNativeOutboundLatency(t *testing.T) {
	daemon, core := os.Getenv("XRAY_NODE_TEST_BINARY"), os.Getenv("XRAY_TEST_BINARY")
	if daemon == "" || core == "" {
		t.Skip("set XRAY_NODE_TEST_BINARY and XRAY_TEST_BINARY")
	}
	work, err := os.MkdirTemp("", "xnode-latency-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(work) })
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	socket := filepath.Join(work, "node.sock")
	startCommand(t, ctx, daemon, "-socket", socket, "-xray", core)
	client, err := xraynode.New(socket)
	if err != nil {
		t.Fatal(err)
	}
	defer client.CloseIdleConnections()
	eventually(t, ctx, func() bool {
		_, err := client.BaseInfo(ctx)
		return err == nil
	})

	if _, err := client.Start(ctx, xraynode.StartRequest{Config: "{}"}); err != nil {
		t.Fatal(err)
	}
	var apiErr *xraynode.APIError
	if _, err := client.OutboundLatency(ctx, ""); !errors.As(err, &apiErr) || apiErr.Code != "latency_unavailable" {
		t.Fatalf("no observatory: %v", err)
	}

	probe := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer probe.Close()
	for _, probeConfig := range []struct {
		name, config string
		timestamps   bool
	}{
		{"observatory", fmt.Sprintf(`"observatory":{"subjectSelector":["watch-","deny"],"probeURL":%q,"probeInterval":"100ms","enableConcurrency":true}`, probe.URL), true},
		{"burst", fmt.Sprintf(`"burstObservatory":{"subjectSelector":["watch-","deny"],"pingConfig":{"destination":%q,"interval":"100ms","timeout":"300ms","sampling":1}}`, probe.URL), false},
	} {
		t.Run(probeConfig.name, func(t *testing.T) {
			caseCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			defer cancel()
			cfg := `{` + probeConfig.config + `,"outbounds":[{"protocol":"freedom","tag":"watch-z"},{"protocol":"freedom","tag":"watch-a"},{"protocol":"blackhole","tag":"deny"}]}`

			started, err := client.Start(caseCtx, xraynode.StartRequest{Config: cfg})
			if err != nil {
				t.Fatal(err)
			}
			var sample xraynode.OutboundLatency
			eventually(t, ctx, func() bool {
				var err error
				sample, err = client.OutboundLatency(caseCtx, "")
				return err == nil && len(sample.Latencies) == 2 && sample.Latencies[0].Alive && sample.Latencies[1].Alive
			})
			if sample.ExecutionID != started.ExecutionID || sample.Latencies[0].Name != "watch-a" || sample.Latencies[1].Name != "watch-z" {
				t.Fatalf("all eligible results: %+v", sample)
			}
			named, err := client.OutboundLatency(caseCtx, "watch-z")
			if err != nil || len(named.Latencies) != 1 {
				t.Fatalf("named result: %+v, %v", named, err)
			}
			result := named.Latencies[0]
			if !result.Alive || result.Delay < 0 || result.Name != "watch-z" || result.Link != result.Name ||
				result.Source != "xray-observatory" {
				t.Fatalf("invalid native observation: %+v", result)
			}
			if probeConfig.timestamps {
				if result.LastTryTime <= 0 || result.LastSeenTime <= 0 {
					t.Fatalf("missing standard observation times: %+v", result)
				}
			} else if result.LastTryTime != 0 || result.LastSeenTime != 0 {
				t.Fatalf("burst observer does not report times: %+v", result)
			}

			for _, tag := range []string{"unknown", "deny"} {
				sample, err := client.OutboundLatency(caseCtx, tag)
				if err != nil || len(sample.Latencies) != 0 || sample.Latencies == nil {
					t.Fatalf("no matching observation for %q: %+v, %v", tag, sample, err)
				}
			}
		})
	}
}
