package xraynode_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	xraynode "github.com/PapilioVPN/xray-node-bridge"
)

func TestNativeLifecycle(t *testing.T) {
	daemon, binary := os.Getenv("XRAY_NODE_TEST_BINARY"), os.Getenv("XRAY_TEST_BINARY")
	if daemon == "" || binary == "" {
		t.Skip("set XRAY_NODE_TEST_BINARY and XRAY_TEST_BINARY to absolute paths")
	}

	dir := socketDir(t)
	socket := filepath.Join(dir, "api.sock")
	nativeSocket := filepath.Join(dir, "native.sock")
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "through Xray")
	}))
	t.Cleanup(target.Close)
	proxy, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	proxyAddr := proxy.Addr().String()
	port := proxy.Addr().(*net.TCPAddr).Port
	_ = proxy.Close()

	config := filepath.Join(dir, "xray.json")
	data := fmt.Sprintf(`{"stats":{},"api":{"tag":"stats","listen":%q,"services":["StatsService"]},
		"policy":{"levels":{"0":{"statsUserUplink":true,"statsUserDownlink":true}},"system":{"statsInboundUplink":true,
		"statsInboundDownlink":true,"statsOutboundUplink":true,"statsOutboundDownlink":true}},
		"inbounds":[{"tag":"proxy-in","listen":"127.0.0.1","port":%d,"protocol":"http",
		"settings":{"accounts":[{"user":"subscriber@example.org","pass":"local-test"}]}}],
		"outbounds":[{"tag":"direct-out","protocol":"freedom"}]}`, nativeSocket, port)
	if err := os.WriteFile(config, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command(daemon, "-id", "sample", "-xray", binary, "-config", config, "-socket", socket, "-api-socket", nativeSocket)
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	joined := false
	t.Cleanup(func() {
		if !joined {
			_ = cmd.Process.Signal(syscall.SIGTERM)
			select {
			case <-done:
			case <-time.After(8 * time.Second):
				_ = cmd.Process.Kill()
				<-done
				t.Error("daemon did not join during cleanup")
			}
		}
	})

	ctx, cancel := context.WithTimeout(t.Context(), 12*time.Second)
	defer cancel()
	direct, err := xraynode.New(socket, "sample")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(direct.CloseIdleConnections)
	eventually(t, ctx, func() bool {
		status, err := direct.Status(ctx)
		return err == nil && status.State == xraynode.Stopped && status.EngineVersion == "26.11.9"
	})

	var statsAPI *xraynode.APIError
	if _, err := direct.BackendStats(ctx); !errors.As(err, &statsAPI) || statsAPI.Code != "instance_not_running" {
		t.Fatalf("backend stats before start: %v", err)
	}

	// Forward Start to the real daemon, then close the connection without a reply.
	var forwarded atomic.Int32
	failureSocket := filepath.Join(dir, "failure.sock")
	transport := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "unix", socket)
	}}
	t.Cleanup(transport.CloseIdleConnections)
	serveSocket(t, failureSocket, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		forwarded.Add(1)
		req, err := http.NewRequestWithContext(r.Context(), r.Method, "http://xray-node"+r.URL.RequestURI(), nil)
		if err == nil {
			var reply *http.Response
			reply, err = transport.RoundTrip(req)
			if err == nil {
				_, err = io.Copy(io.Discard, reply.Body)
				_ = reply.Body.Close()
			}
		}
		if err != nil {
			t.Error(err)
		}
		conn, _, err := w.(http.Hijacker).Hijack()
		if err != nil {
			t.Error(err)
			return
		}
		_ = conn.Close()
	}))
	failure, _ := xraynode.New(failureSocket, "sample")
	t.Cleanup(failure.CloseIdleConnections)
	if _, err := failure.Start(ctx); err == nil {
		t.Fatal("expected a lost Start reply")
	}
	state, err := direct.Status(ctx)
	if err != nil || state.State != xraynode.Running || state.PID <= 0 ||
		state.ExecutionID == "" || forwarded.Load() != 1 {
		t.Fatalf("readback: %+v, %v, forwarded %d", state, err, forwarded.Load())
	}

	httpClient := &http.Client{
		Timeout: 250 * time.Millisecond,
		Transport: &http.Transport{Proxy: http.ProxyURL(&url.URL{
			Scheme: "http", Host: proxyAddr, User: url.UserPassword("subscriber@example.org", "local-test"),
		})},
	}
	t.Cleanup(httpClient.CloseIdleConnections)
	passTraffic := func() bool {
		r, err := httpClient.Get(target.URL)
		if err != nil {
			return false
		}
		defer r.Body.Close()
		body, err := io.ReadAll(io.LimitReader(r.Body, 100))
		return err == nil && r.StatusCode == 200 && string(body) == "through Xray"
	}
	eventually(t, ctx, passTraffic)
	assertNativeTraffic(t, ctx, direct, state.ExecutionID, func() {
		eventually(t, ctx, passTraffic)
	})
	for range 20 {
		sample, err := direct.BackendStats(ctx)
		if err != nil || sample.ExecutionID != state.ExecutionID || sample.Goroutines == 0 || sample.SysBytes == 0 {
			t.Fatalf("backend stats: %+v, %v", sample, err)
		}
	}

	eventually(t, ctx, passTraffic)
	selected := xraynode.TrafficSelection{Scope: xraynode.UserTraffic}
	if _, err := failure.ResetTraffic(ctx, selected); err == nil {
		t.Fatal("expected a lost traffic reset reply")
	}
	counters, err := direct.ReadTraffic(ctx, selected)
	if err != nil || len(counters.Counters) != 2 || !hasTraffic(counters.Counters, "subscriber@example.org", false) || forwarded.Load() != 2 {
		t.Fatalf("lost reset: sample %+v, error %v, forwarded %d", counters, err, forwarded.Load())
	}

	check := exec.CommandContext(ctx, daemon, "check-config", "--xray", binary, "--config", config)
	if output, err := check.CombinedOutput(); err != nil {
		t.Fatalf("check config during live execution: %v, %s", err, output)
	}
	sample, err := direct.BackendStats(ctx)
	if err != nil || sample.ExecutionID != state.ExecutionID {
		t.Fatalf("config check changed the live execution: %+v, %v", sample, err)
	}

	httpClient.CloseIdleConnections()

	stopped, err := direct.Stop(ctx, state.ExecutionID)
	if err != nil || stopped.State != xraynode.Stopped || stopped.FinishedAt.IsZero() {
		t.Fatalf("stop: %+v, %v", stopped, err)
	}
	if err := syscall.Kill(state.PID, 0); !errors.Is(err, syscall.ESRCH) {
		t.Fatalf("Xray not reaped: %v", err)
	}
	if _, err := direct.BackendStats(ctx); !errors.As(err, &statsAPI) || statsAPI.Code != "instance_not_running" {
		t.Fatalf("backend stats after stop: %v", err)
	}

	started, err := direct.Start(ctx)
	if err != nil || started.ExecutionID == state.ExecutionID {
		t.Fatalf("new execution: %+v, %v", started, err)
	}
	var api *xraynode.APIError
	if _, err := direct.Stop(ctx, state.ExecutionID); !errors.As(err, &api) || api.Code != "execution_changed" {
		t.Fatalf("stale stop: %v", err)
	}

	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		joined = true
		if err != nil {
			t.Fatal(err)
		}
	case <-ctx.Done():
		t.Fatal("daemon shutdown timed out")
	}
	if err := syscall.Kill(started.PID, 0); !errors.Is(err, syscall.ESRCH) {
		t.Fatalf("child not reaped on shutdown: %v", err)
	}
	if _, err := os.Lstat(socket); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("management socket was not removed: %v", err)
	}
}

func eventually(t *testing.T, ctx context.Context, check func() bool) {
	t.Helper()
	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()
	for !check() {
		select {
		case <-ctx.Done():
			t.Fatal("condition not reached:", ctx.Err())
		case <-tick.C:
		}
	}
}

func assertNativeTraffic(t *testing.T, ctx context.Context, client *xraynode.Client, execution string, generate func()) {
	t.Helper()
	cases := []struct {
		scope xraynode.TrafficScope
		name  string
	}{
		{xraynode.UserTraffic, "subscriber@example.org"},
		{xraynode.InboundTraffic, "proxy-in"},
		{xraynode.OutboundTraffic, "direct-out"},
	}
	for _, tc := range cases {
		for _, name := range []*string{nil, &tc.name} {
			generate()
			selection := xraynode.TrafficSelection{Scope: tc.scope, Name: name}
			eventually(t, ctx, func() bool {
				observed, err := client.ReadTraffic(ctx, selection)
				return err == nil && observed.ExecutionID == execution && hasTraffic(observed.Counters, tc.name, true)
			})
			reset, err := client.ResetTraffic(ctx, selection)
			if err != nil || reset.ExecutionID != execution || !hasTraffic(reset.Counters, tc.name, true) {
				t.Fatalf("reset for %s/%v: %+v, %v", tc.scope, name, reset, err)
			}
			after, err := client.ReadTraffic(ctx, selection)
			if err != nil || !hasTraffic(after.Counters, tc.name, false) {
				t.Fatalf("reset not applied to %s/%v: %+v, %v", tc.scope, name, after, err)
			}
		}
	}
	missing := "unknown-inbound"
	empty, err := client.ReadTraffic(ctx, xraynode.TrafficSelection{Scope: xraynode.InboundTraffic, Name: &missing})
	if err != nil || len(empty.Counters) != 0 {
		t.Fatalf("missing counter: %+v, %v", empty, err)
	}
}

func hasTraffic(counters []xraynode.TrafficCounter, name string, positive bool) bool {
	var up, down bool
	for _, c := range counters {
		if c.Name != name || c.Link != "traffic" || (positive && c.Value <= 0) || (!positive && c.Value != 0) {
			continue
		}
		up = up || c.Type == "uplink"
		down = down || c.Type == "downlink"
	}
	return up && down
}
