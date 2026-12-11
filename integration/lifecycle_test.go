package integration_test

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
	"strings"
	"testing"
	"time"

	bridge "github.com/PapilioVPN/xray-node-bridge/bridge"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func TestNativeLifecycle(t *testing.T) {
	daemon, core := os.Getenv("XRAY_NODE_TEST_BINARY"), os.Getenv("XRAY_TEST_BINARY")
	if daemon == "" || core == "" {
		t.Skip("set XRAY_NODE_TEST_BINARY and XRAY_TEST_BINARY to absolute paths")
	}
	work, err := os.MkdirTemp("", "xnode-test-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(work) })
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	socket := filepath.Join(work, "node.sock")
	startCommand(t, ctx, daemon, "-socket", socket, "-xray", core)
	client, err := newClient(t, socket)
	if err != nil {
		t.Fatal(err)
	}
	defer client.CloseIdleConnections()
	eventually(t, ctx, func() bool {
		state, err := client.Info(ctx)
		return err == nil && !state.Started
	})
	var apiErr *bridge.APIError
	if _, err := client.OpenLogs(ctx); !errors.As(err, &apiErr) || apiErr.Code != "not_running" {
		t.Fatalf("logs before start: %v", err)
	}

	const accountID = "48db2773-f77c-4da9-be96-c9cd3a46cc10"
	serverPort, socksPort := freePort(t), freePort(t)
	request := bridge.StartRequest{
		Config: strings.Replace(serverConfig(serverPort, "service"), `"loglevel":"info"`,
			`"loglevel":"info","access":"logs/access.log","error":"logs/core.log"`, 1),
		Users: []bridge.User{{
			Email: "client@example.test", Inbounds: []string{"service"},
			Proxies: bridge.Proxies{VLESS: &bridge.VLESS{ID: accountID}},
		}},
	}
	first, err := client.Start(ctx, request)
	if err != nil || !first.Started || first.ExecutionID == "" || first.CoreVersion == "" {
		t.Fatalf("start: %+v, %v", first, err)
	}
	if info, err := client.Info(ctx); info != first || err != nil {
		t.Fatalf("base info: %+v, %v", info, err)
	}

	logs, err := client.OpenLogs(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer logs.Close()
	if item, err := logs.Next(); err != nil || item.Sequence == 0 || item.Detail == "" {
		t.Fatalf("startup replay: %+v, %v", item, err)
	}

	reachesOrigin := proxyFixture(t, ctx, core, work, socksPort, fmt.Sprintf(`{"protocol":"vless","settings":{"vnext":[{"address":"127.0.0.1","port":%d,"users":[{"id":%q,"encryption":"none"}]}]}}`, serverPort, accountID))
	eventually(t, ctx, reachesOrigin)
	for {
		item, err := logs.Next()
		if err != nil {
			t.Fatalf("live access log: %v", err)
		}
		if strings.Contains(item.Detail, "client@example.test") {
			break
		}
	}
	for name, want := range map[string]string{
		"access.log": "client@example.test",
		"core.log":   "started",
	} {
		data, err := os.ReadFile(filepath.Join(work, "logs", name))
		if err != nil || !strings.Contains(string(data), want) {
			t.Fatalf("same native feed did not reach %s: %v", name, err)
		}
	}

	initialUsers := request.Users
	request.Users = []bridge.User{}
	second, err := client.Start(ctx, request)
	if err != nil || second != first || !reachesOrigin() {
		t.Fatalf("heartbeat replaced the execution or accounts: %+v, %v", second, err)
	}

	originalConfig := request.Config
	request.Config = strings.TrimSuffix(originalConfig, "]}") +
		`,{"protocol":"blackhole","tag":"deny"}],"routing":{"rules":[{"type":"field","inboundTag":["service"],"outboundTag":"deny"}]}}`
	live, err := client.Start(ctx, request)
	if err != nil || live != first || reachesOrigin() {
		t.Fatalf("live routing update did not take effect in the same execution: %+v, %v", live, err)
	}
	request.Config = originalConfig
	restored, err := client.Start(ctx, request)
	if err != nil || restored != first || !reachesOrigin() {
		t.Fatalf("live routing removal reset the execution or accounts: %+v, %v", restored, err)
	}

	bad := bridge.StartRequest{Config: "{"}
	if _, err := client.Start(ctx, bad); !errors.As(err, &apiErr) || apiErr.Code != "invalid_config" {
		t.Fatalf("malformed config: %v", err)
	}
	if info, err := client.Info(ctx); err != nil || info != first {
		t.Fatalf("malformed config disturbed the old execution: %+v, %v", info, err)
	}

	request.Users = initialUsers
	request.Config = strings.Replace(originalConfig, `"loglevel":"info"`, `"loglevel":"warning"`, 1)
	replaced, err := client.Start(ctx, request)
	if err != nil || replaced.ExecutionID == first.ExecutionID || !reachesOrigin() {
		t.Fatalf("static change did not replace the execution and restore traffic: %+v %v", replaced, err)
	}
	assertLogEnd(t, logs)
	replacementLogs, err := client.OpenLogs(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer replacementLogs.Close()
	if err := client.Stop(ctx); err != nil {
		t.Fatal(err)
	}
	assertLogEnd(t, replacementLogs)
	stopped, err := client.Info(ctx)
	if err != nil || stopped.Started || stopped.CoreVersion != "" {
		t.Fatalf("stopped state: %+v, %v", stopped, err)
	}
	conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", serverPort), time.Second)
	if err == nil {
		conn.Close()
		t.Fatal("inbound still accepts connections after Stop")
	}

	failedNative := bridge.StartRequest{Config: `{"outbounds":[{"protocol":"not-a-protocol"}]}`}
	if _, err := client.Start(ctx, failedNative); !errors.As(err, &apiErr) || apiErr.Code != "start_failed" {
		t.Fatalf("invalid native config: %v", err)
	}
	if info, err := client.Info(ctx); err != nil || info.Started {
		t.Fatalf("failed Start was reported as started: %+v, %v", info, err)
	}
	if info, err := client.Start(ctx, request); err != nil || !info.Started {
		t.Fatalf("valid Start after native rejection: %+v, %v", info, err)
	}
	if err := client.Stop(ctx); err != nil {
		t.Fatal(err)
	}
}

func assertLogEnd(t *testing.T, logs bridge.LogStream) {
	t.Helper()
	for {
		_, err := logs.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
	}
}

func serverConfig(port int, tag string) string {
	return fmt.Sprintf(`{"log":{"loglevel":"info"},"inbounds":[{"tag":%q,"listen":"127.0.0.1","port":%d,"protocol":"vless","settings":{"decryption":"none","clients":[]}}],"outbounds":[{"tag":"direct","protocol":"freedom","settings":{"finalRules":[{"action":"allow","ip":["127.0.0.1/32"]}]}}]}`, tag, port)
}

func freePort(t *testing.T) int {
	t.Helper()
	l, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

func startCommand(t *testing.T, ctx context.Context, binary string, args ...string) {
	t.Helper()
	if binary == os.Getenv("XRAY_NODE_TEST_BINARY") && os.Getenv("XRAY_NODE_TEST_TRANSPORT") == "grpc" {
		for i, arg := range args {
			if arg == "-socket" && i+1 < len(args) {
				args = append(args, "-grpc-socket", args[i+1]+".grpc")
				break
			}
		}
	}
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Cancel = func() error { return cmd.Process.Signal(os.Interrupt) }
	cmd.WaitDelay = 4 * time.Second
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Signal(os.Interrupt)
		_ = cmd.Wait()
	})
}

func eventually(t *testing.T, ctx context.Context, ok func() bool) {
	t.Helper()
	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()
	for !ok() {
		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-tick.C:
		}
	}
}

func proxyFixture(t *testing.T, ctx context.Context, core, work string, socksPort int, outbound string) func() bool {
	t.Helper()
	return proxyProbe(t, ctx, core, work, socksPort, outbound, fixtureOrigin(t).URL)
}

func fixtureOrigin(t *testing.T) *httptest.Server {
	t.Helper()
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/hold" {
			_, _ = io.WriteString(w, "ready")
			_ = http.NewResponseController(w).Flush()
			<-r.Context().Done()
			return
		}
		_, _ = io.WriteString(w, "through Xray")
	}))
	t.Cleanup(func() {
		origin.CloseClientConnections()
		origin.Close()
	})
	return origin
}

func proxyProbe(t *testing.T, ctx context.Context, core, work string, socksPort int, outbound, target string) func() bool {
	t.Helper()
	clientConfig := fmt.Sprintf(`{"inbounds":[{"listen":"127.0.0.1","port":%d,"protocol":"socks"}],"outbounds":[%s]}`, socksPort, outbound)
	conf := filepath.Join(work, fmt.Sprintf("peer-%d.json", socksPort))
	if err := os.WriteFile(conf, []byte(clientConfig), 0600); err != nil {
		t.Fatal(err)
	}
	startCommand(t, ctx, core, "run", "-config", conf)

	proxy := &url.URL{Scheme: "socks5", Host: fmt.Sprintf("127.0.0.1:%d", socksPort)}
	transport := &http.Transport{Proxy: http.ProxyURL(proxy), DisableKeepAlives: true}
	t.Cleanup(transport.CloseIdleConnections)
	proxied := &http.Client{Transport: transport, Timeout: time.Second}
	return func() bool {
		reply, err := proxied.Get(target)
		if err != nil {
			return false
		}
		defer reply.Body.Close()
		body, err := io.ReadAll(io.LimitReader(reply.Body, 64))
		return err == nil && reply.StatusCode == 200 && string(body) == "through Xray"
	}
}

func newClient(t *testing.T, socket string) (*bridge.Client, error) {
	t.Helper()
	if os.Getenv("XRAY_NODE_TEST_TRANSPORT") != "grpc" {
		return bridge.New(socket)
	}
	conn, err := grpc.NewClient("unix://"+socket+".grpc",
		grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithDisableRetry())
	if err != nil {
		return nil, err
	}
	t.Cleanup(func() { _ = conn.Close() })
	return bridge.NewGRPC(conn)
}
