package xraynode_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	xraynode "github.com/PapilioVPN/xray-node-bridge"
)

func TestNativeStatistics(t *testing.T) {
	daemon, core := os.Getenv("XRAY_NODE_TEST_BINARY"), os.Getenv("XRAY_TEST_BINARY")
	if daemon == "" || core == "" {
		t.Skip("set XRAY_NODE_TEST_BINARY and XRAY_TEST_BINARY")
	}
	work, err := os.MkdirTemp("", "xnode-stats-")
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
	var apiErr *xraynode.APIError
	if _, err := client.BackendStats(ctx); !errors.As(err, &apiErr) || apiErr.Code != "not_running" {
		t.Fatalf("stats before Start: %v", err)
	}

	const id, email = "48db2773-f77c-4da9-be96-c9cd3a46cc10", "client+stats@example.test"
	serverPort, socksPort := freePort(t), freePort(t)
	if socksPort == serverPort {
		socksPort = freePort(t)
	}
	cfg := strings.TrimSuffix(serverConfig(serverPort, "service"), "}") +
		`,"policy":` + inboundAndOnlinePolicy + `}`
	info, err := client.Start(ctx, xraynode.StartRequest{Config: cfg, Users: []xraynode.User{{
		Email: email, Inbounds: []string{"service"}, Proxies: xraynode.Proxies{VLESS: &xraynode.VLESS{ID: id}},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	runtime, err := client.BackendStats(ctx)
	if err != nil || runtime.ExecutionID != info.ExecutionID || runtime.Goroutines == 0 ||
		runtime.Sys == 0 || runtime.LiveObjects != runtime.Mallocs-runtime.Frees {
		t.Fatalf("native runtime: %+v, %v", runtime, err)
	}
	if _, err := client.UserOnlineCount(ctx, "missing@example.test"); !errors.As(err, &apiErr) || apiErr.Status != http.StatusNotFound {
		t.Fatalf("missing online map: %v", err)
	}

	// Xray's online map excludes the canonical loopback address. The alias
	// exercises actual IP tracking without sending traffic outside this host.
	peer := fmt.Sprintf(`{"protocol":"vless","sendThrough":"127.0.0.2","settings":{"address":"127.0.0.1","port":%d,"id":%q,"encryption":"none"}}`, serverPort, id)
	// This fixture also starts the SOCKS client used by the held requests below.
	exchange := proxyFixture(t, ctx, core, work, socksPort, peer)
	eventually(t, ctx, exchange)
	assertNativeTraffic(t, ctx, client, info.ExecutionID, email, "service", "direct", exchange)
	missing := "missing@example.test"
	empty, err := client.ReadTraffic(ctx, xraynode.TrafficSelection{Scope: xraynode.UserTraffic, Name: &missing})
	if err != nil || empty.Stats == nil || len(empty.Stats) != 0 {
		t.Fatalf("absent traffic selection: %+v, %v", empty, err)
	}

	held := fixtureOrigin(t)
	assertNativeOnline(t, ctx, client, info.ExecutionID, email, "127.0.0.2", socksPort, held.URL)
}

const inboundAndOnlinePolicy = `{"levels":{"0":{"statsUserOnline":true}},"system":{"statsInboundUplink":true,"statsInboundDownlink":true}}`

func assertNativeTraffic(t *testing.T, ctx context.Context, client *xraynode.Client, executionID, email, inbound, outbound string, exchange func() bool) {
	t.Helper()
	for _, scope := range []struct {
		kind xraynode.TrafficScope
		name string
	}{{xraynode.UserTraffic, email}, {xraynode.InboundTraffic, inbound}, {xraynode.OutboundTraffic, outbound}} {
		for _, name := range []*string{nil, &scope.name} {
			sel := xraynode.TrafficSelection{Scope: scope.kind, Name: name}
			if !exchange() {
				t.Fatal("proxy exchange failed")
			}
			before, err := client.ReadTraffic(ctx, sel)
			if err != nil || before.ExecutionID != executionID || !hasTrafficPair(before.Stats, scope.name) {
				t.Fatalf("scope %s, named %t: %+v, %v", scope.kind, name != nil, before, err)
			}
			reset, err := client.ResetTraffic(ctx, sel)
			if err != nil || reset.ExecutionID != executionID || !hasTrafficPair(reset.Stats, scope.name) {
				t.Fatalf("reset %s, named %t: %+v, %v", scope.kind, name != nil, reset, err)
			}
			after, err := client.ReadTraffic(ctx, sel)
			if err != nil || len(after.Stats) == 0 {
				t.Fatalf("read after reset: %+v, %v", after, err)
			}
			for _, counter := range after.Stats {
				if counter.Value != 0 {
					t.Fatalf("counter survived reset: %+v", counter)
				}
			}
		}
	}
}

func assertNativeOnline(t *testing.T, ctx context.Context, client *xraynode.Client, executionID, email, wantIP string, socksPort int, origin string) {
	t.Helper()
	proxy := &url.URL{Scheme: "socks5", Host: fmt.Sprintf("127.0.0.1:%d", socksPort)}
	transport := &http.Transport{Proxy: http.ProxyURL(proxy), DisableKeepAlives: true}
	defer transport.CloseIdleConnections()
	peerClient := &http.Client{Transport: transport}
	var responses []*http.Response
	for range 2 {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, origin+"/hold", nil)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := peerClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		responses = append(responses, resp)
	}
	count, err := client.UserOnlineCount(ctx, email)
	if err != nil || count.Value != 1 || count.Name != email || count.ExecutionID != executionID {
		t.Fatalf("distinct client IP: %+v, %v", count, err)
	}
	ips, err := client.UserOnlineIPs(ctx, email)
	if err != nil || ips.Name != email || ips.ExecutionID != executionID ||
		len(ips.IPs) != 1 || ips.IPs[wantIP] <= 0 {
		t.Fatalf("native online addresses: %+v, %v", ips, err)
	}
	for _, resp := range responses {
		_ = resp.Body.Close()
	}
	eventually(t, ctx, func() bool {
		count, err := client.UserOnlineCount(ctx, email)
		return err == nil && count.Value == 0
	})
	ips, err = client.UserOnlineIPs(ctx, email)
	if err != nil || ips.IPs == nil || len(ips.IPs) != 0 {
		t.Fatalf("known user after disconnect: %+v, %v", ips, err)
	}
}

func hasTrafficPair(counters []xraynode.Counter, name string) bool {
	var up, down, nonzero bool
	for _, c := range counters {
		if c.Name == name && c.Link == "traffic" {
			up = up || c.Type == "uplink"
			down = down || c.Type == "downlink"
			nonzero = nonzero || c.Value > 0
		}
	}
	return up && down && nonzero
}
