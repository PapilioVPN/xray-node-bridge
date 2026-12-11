package xraynode_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	xraynode "github.com/PapilioVPN/xray-node-bridge"
)

func TestNativeStartSurvivesDisconnectAndLeaseExpires(t *testing.T) {
	daemon, core := os.Getenv("XRAY_NODE_TEST_BINARY"), os.Getenv("XRAY_TEST_BINARY")
	if daemon == "" || core == "" {
		t.Skip("set XRAY_NODE_TEST_BINARY and XRAY_TEST_BINARY to absolute paths")
	}
	work, err := os.MkdirTemp("", "xnode-lease-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(work) })
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture := filepath.Join(work, "core")
	marker := filepath.Join(work, "entered-start")
	t.Setenv("PAPILIO_TEST_CORE", core)
	t.Setenv("PAPILIO_TEST_MARKER", marker)
	if err := os.WriteFile(fixture, []byte(`#!/bin/sh
if [ "$1" = run ]; then
  printf ready > "$PAPILIO_TEST_MARKER"
  sleep 0.3
fi
exec "$PAPILIO_TEST_CORE" "$@"
`), 0700); err != nil {
		t.Fatal(err)
	}

	socket := filepath.Join(work, "node.sock")
	startCommand(t, ctx, daemon, "-socket", socket, "-xray", fixture)
	client, err := xraynode.New(socket)
	if err != nil {
		t.Fatal(err)
	}
	defer client.CloseIdleConnections()
	eventually(t, ctx, func() bool {
		state, err := client.BaseInfo(ctx)
		return err == nil && !state.Started
	})

	request, disconnect := context.WithCancel(ctx)
	defer disconnect()
	done := make(chan error, 1)
	go func() {
		_, err := client.Start(request, xraynode.StartRequest{Config: `{}`, KeepAlive: 1})
		done <- err
	}()
	eventually(t, ctx, func() bool {
		_, err := os.Stat(marker)
		return err == nil
	})
	disconnect()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("abandoned Start: %v", err)
	}
	eventually(t, ctx, func() bool {
		info, err := client.BaseInfo(ctx)
		return err == nil && info.Started
	})
	// Observing on disk avoids refreshing the API contact lease.
	eventually(t, ctx, func() bool {
		matches, err := filepath.Glob(filepath.Join(work, "run-*"))
		return err == nil && len(matches) == 0
	})
	if state, err := client.BaseInfo(ctx); err != nil || state.Started {
		t.Fatalf("state after lease expiry: %+v, %v", state, err)
	}

	if err := os.Remove(marker); err != nil {
		t.Fatal(err)
	}
	go func() {
		_, err := client.Start(ctx, xraynode.StartRequest{Config: `{}`})
		done <- err
	}()
	eventually(t, ctx, func() bool {
		_, err := os.Stat(marker)
		return err == nil
	})
	if err := client.Stop(ctx); err != nil {
		t.Fatal("Stop during admitted Start:", err)
	}
	if err := <-done; err != nil {
		t.Fatal("admitted Start did not finish before Stop:", err)
	}
	if state, err := client.BaseInfo(ctx); err != nil || state.Started {
		t.Fatalf("Stop missed the admitted Start: %+v, %v", state, err)
	}
}
