package integration_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	bridge "github.com/PapilioVPN/xray-node-bridge/bridge"
)

func TestSystemStatsFromIndependentOwners(t *testing.T) {
	hostBinary, daemon, core := os.Getenv("HOST_NODE_TEST_BINARY"), os.Getenv("XRAY_NODE_TEST_BINARY"), os.Getenv("XRAY_TEST_BINARY")
	if hostBinary == "" || daemon == "" || core == "" {
		t.Skip("set HOST_NODE_TEST_BINARY, XRAY_NODE_TEST_BINARY and XRAY_TEST_BINARY")
	}
	work, err := os.MkdirTemp("", "xnode-system-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(work) })
	ctx, cancel := context.WithTimeout(t.Context(), 12*time.Second)
	defer cancel()
	hostSocket, coreSocket := filepath.Join(work, "host.sock"), filepath.Join(work, "node.sock")
	startCommand(t, ctx, hostBinary, "-socket", hostSocket)
	startCommand(t, ctx, daemon, "-socket", coreSocket, "-xray", core)
	hostClient, err := bridge.NewHost(hostSocket)
	if err != nil {
		t.Fatal(err)
	}
	defer hostClient.CloseIdleConnections()
	client, err := newClient(t, coreSocket)
	if err != nil {
		t.Fatal(err)
	}
	defer client.CloseIdleConnections()
	eventually(t, ctx, func() bool {
		_, err := client.Info(ctx)
		return err == nil
	})
	var out bridge.SystemStats
	eventually(t, ctx, func() bool {
		var err error
		out, err = hostClient.SystemStats(ctx, client)
		return err == nil && out.Ready
	})
	if out.EngineAvailable || out.Uptime != 0 || out.CPUCores == 0 || out.MemTotal == 0 {
		t.Fatalf("host with no core: %+v", out)
	}
	if _, err := client.Start(ctx, bridge.StartRequest{Config: "{}"}); err != nil {
		t.Fatal(err)
	}
	eventually(t, ctx, func() bool {
		var err error
		out, err = hostClient.SystemStats(ctx, client)
		return err == nil && out.EngineAvailable && out.Uptime >= 1
	})
	if !out.Ready || out.MemTotal == 0 {
		t.Fatalf("running engine erased host sample: %+v", out)
	}
	if err := client.Stop(ctx); err != nil {
		t.Fatal(err)
	}
	out, err = hostClient.SystemStats(ctx, client)
	if err != nil || !out.Ready || out.EngineAvailable || out.Uptime != 0 {
		t.Fatalf("host after Stop: %+v, %v", out, err)
	}

	unreachable, err := bridge.NewHost(filepath.Join(work, "missing.sock"))
	if err != nil {
		t.Fatal(err)
	}
	defer unreachable.CloseIdleConnections()
	if _, err := unreachable.SystemStats(ctx, client); err == nil {
		t.Fatal("unreachable host was mistaken for a zero sample")
	}
}
