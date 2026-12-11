package integration_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/PapilioVPN/xray-node-bridge/bridge"
)

func TestHTTPAndGRPCManageSameExecution(t *testing.T) {
	daemon, core := os.Getenv("XRAY_NODE_TEST_BINARY"), os.Getenv("XRAY_TEST_BINARY")
	if os.Getenv("XRAY_NODE_TEST_TRANSPORT") != "grpc" || daemon == "" || core == "" {
		t.Skip("set the native test binaries and XRAY_NODE_TEST_TRANSPORT=grpc")
	}
	work, err := os.MkdirTemp("", "xray-transports-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(work) })
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	socket := filepath.Join(work, "node.sock")
	startCommand(t, ctx, daemon, "-socket", socket, "-xray", core)
	rpc, err := newClient(t, socket)
	if err != nil {
		t.Fatal(err)
	}
	http, err := bridge.New(socket)
	if err != nil {
		t.Fatal(err)
	}
	defer http.CloseIdleConnections()
	eventually(t, ctx, func() bool {
		_, err := rpc.Info(ctx)
		return err == nil
	})
	start, err := rpc.Start(ctx, bridge.StartRequest{Config: "{}"})
	if err != nil || !start.Started || start.ExecutionID == "" {
		t.Fatalf("gRPC Start: %+v, %v", start, err)
	}
	if got, err := http.Info(ctx); err != nil || got != start {
		t.Fatalf("HTTP Info: %+v, %v, want %+v", got, err, start)
	}
	if stats, err := rpc.Runtime(ctx); err != nil || stats.ExecutionID != start.ExecutionID {
		t.Fatalf("gRPC runtime: %+v, %v", stats, err)
	}
	if err := http.Stop(ctx); err != nil {
		t.Fatal(err)
	}
	if info, err := rpc.Info(ctx); err != nil || info.Started || info.ExecutionID != "" {
		t.Fatalf("HTTP Stop was not observable over gRPC: %+v, %v", info, err)
	}
}
