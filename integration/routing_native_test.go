package integration_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	bridge "github.com/PapilioVPN/xray-node-bridge/bridge"
)

func TestNativeRoutingManagement(t *testing.T) {
	daemon, core := os.Getenv("XRAY_NODE_TEST_BINARY"), os.Getenv("XRAY_TEST_BINARY")
	if daemon == "" || core == "" {
		t.Skip("set XRAY_NODE_TEST_BINARY and XRAY_TEST_BINARY")
	}
	work, err := os.MkdirTemp("", "xnode-routing-")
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
		_, err := client.Info(ctx)
		return err == nil
	})
	if _, err := client.ListRules(ctx); !isNodeError(err, http.StatusConflict, "not_running") {
		t.Fatalf("read without an execution: %v", err)
	}

	socksPort := freePort(t)
	makeOrigin := func(name string) *httptest.Server {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = io.WriteString(w, name)
		}))
		t.Cleanup(s.Close)
		return s
	}
	a, b := makeOrigin("first"), makeOrigin("second")
	cfg := fmt.Sprintf(`{
		"inbounds":[{"tag":"fixture","protocol":"socks","listen":"127.0.0.1","port":%d}],
		"outbounds":[
			{"tag":"local-a","protocol":"freedom","settings":{"redirect":%q,"finalRules":[{"action":"allow","ip":["127.0.0.1/32"]}]}},
			{"tag":"local-b","protocol":"freedom","settings":{"redirect":%q,"finalRules":[{"action":"allow","ip":["127.0.0.1/32"]}]}}
		],
		"routing":{
			"rules":[
				{"ruleTag":"balanced","domain":["full:balance.example.test"],"balancerTag":"group"},
				{"domain":["full:unnamed.example.test"],"outboundTag":"local-b"},
				{"ruleTag":"udp","network":"udp","ip":["192.0.2.0/24"],"port":"53","protocol":["dns"],"user":["fixture-user"],"attrs":{"hint":"^yes$"},"outboundTag":"local-b"}
			],
			"balancers":[{"tag":"group","selector":["local-"],"strategy":{"type":"roundRobin"}}]
		}
	}`, socksPort, a.Listener.Addr(), b.Listener.Addr())
	startReq := bridge.StartRequest{Config: cfg}
	info, err := client.Start(ctx, startReq)
	if err != nil || !info.Started {
		t.Fatalf("start: %+v, %v", info, err)
	}
	proxy := &http.Transport{Proxy: http.ProxyURL(&url.URL{Scheme: "socks5", Host: fmt.Sprintf("127.0.0.1:%d", socksPort)}), DisableKeepAlives: true}
	defer proxy.CloseIdleConnections()
	peer := &http.Client{Transport: proxy, Timeout: time.Second}
	traffic := func(domain string) string {
		t.Helper()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+domain, nil)
		if err != nil {
			t.Fatal(err)
		}
		r, err := peer.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Body.Close()
		body, err := io.ReadAll(io.LimitReader(r.Body, 32))
		if err != nil || r.StatusCode != 200 {
			t.Fatalf("traffic: %s %d %v", domain, r.StatusCode, err)
		}
		return string(body)
	}
	assertRules := func(want ...string) bridge.Rules {
		t.Helper()
		rules, err := client.ListRules(ctx)
		var tags []string
		for _, rule := range rules.Rules {
			tags = append(tags, rule.RuleTag)
		}
		if err != nil || !slices.Equal(tags, want) {
			t.Fatalf("rule order: got %v, want %v (%v)", tags, want, err)
		}
		return rules
	}
	begin := assertRules("balanced", "", "udp")
	if begin.ExecutionID != info.ExecutionID || begin.Rules[1].OutboundTag != "local-b" {
		t.Fatalf("native list: %+v", begin)
	}
	group, err := client.Balancer(ctx, "group")
	if err != nil || group.ExecutionID != info.ExecutionID || group.OverrideTarget != "" ||
		!slices.Equal(slices.Sorted(slices.Values(group.PrincipleTarget)), []string{"local-a", "local-b"}) {
		t.Fatalf("native balancer info: %+v, %v", group, err)
	}

	req := bridge.TestRequest{InboundTag: "fixture", TargetDomain: "balance.example.test", Network: "TCP"}
	if err := client.OverrideBalancer(ctx, "group", "local-b"); err != nil {
		t.Fatal(err)
	}
	group, err = client.Balancer(ctx, "group")
	if err != nil || group.OverrideTarget != "local-b" || traffic(req.TargetDomain) != "second" {
		t.Fatalf("override did not affect data traffic: %+v, %v", group, err)
	}
	route, err := client.TestRoute(ctx, req)
	if err != nil || route.OutboundTag != "local-b" || route.TargetDomain != req.TargetDomain ||
		route.InboundTag != req.InboundTag || route.Network != "tcp" || route.ExecutionID != info.ExecutionID {
		t.Fatalf("route from native gRPC: %+v, %v", route, err)
	}
	only := req
	only.FieldSelectors, only.PublishResult = []string{"outbound"}, true
	route, err = client.TestRoute(ctx, only)
	if err != nil || route.OutboundTag != "local-b" || route.TargetDomain != "" || route.InboundTag != "" || route.Network != "" {
		t.Fatalf("native selectors: %+v, %v", route, err)
	}
	only.Network, only.FieldSelectors = "", []string{"outbound", "net"}
	route, err = client.TestRoute(ctx, only)
	if err != nil || route.OutboundTag != "local-b" || route.Network != "unknown" {
		t.Fatalf("selected unknown network: %+v, %v", route, err)
	}
	udp := bridge.TestRequest{Network: "udp", TargetIP: "192.0.2.53", TargetPort: 53, Protocol: "dns",
		User: "fixture-user", Attributes: map[string]string{"hint": "yes"}}
	if route, err := client.TestRoute(ctx, udp); err != nil || route.Network != "udp" || route.OutboundTag != "local-b" {
		t.Fatalf("native context did not match correct route: %+v, %v", route, err)
	}
	udp.Attributes["hint"] = "no"
	if _, err := client.TestRoute(ctx, udp); !isNodeError(err, http.StatusNotFound, "no_route") {
		t.Fatalf("context mismatch: %v", err)
	}
	if err := client.OverrideBalancer(ctx, "group", ""); err != nil {
		t.Fatal(err)
	}
	if group, err := client.Balancer(ctx, "group"); err != nil || group.OverrideTarget != "" {
		t.Fatalf("could not clear override: %+v, %v", group, err)
	}
	if first, second := traffic(req.TargetDomain), traffic(req.TargetDomain); first == second {
		t.Fatal("clearing override did not restore round robin")
	}

	newRule := bridge.AddRequest{Rule: json.RawMessage(`{"ruleTag":"new+rule","domain":["full:new.example.test"],"outboundTag":"local-b"}`)}
	if err := client.AddRule(ctx, newRule); err != nil {
		t.Fatal(err)
	}
	assertRules("balanced", "", "udp", "new+rule")
	if traffic("new.example.test") != "second" {
		t.Fatal("appended rule did not affect real traffic")
	}
	if same, err := client.Start(ctx, startReq); err != nil || same != info {
		t.Fatalf("same-config attach replaced execution: %+v, %v", same, err)
	}
	assertRules("balanced", "", "udp", "new+rule")
	if err := client.AddRule(ctx, newRule); !isNodeError(err, http.StatusConflict, "duplicate_rule") {
		t.Fatalf("duplicate rule: %v", err)
	}
	// The compiler accepts the balancing tag; Xray must reject a reset
	// referencing the balancer that reset would remove.
	badReset := bridge.AddRequest{ShouldReset: true,
		Rule: json.RawMessage(`{"ruleTag":"broken","domain":["full:new.example.test"],"balancerTag":"group"}`)}
	if err := client.AddRule(ctx, badReset); !isNodeError(err, http.StatusNotFound, "balancer_not_found") {
		t.Fatalf("broken reset not rejected: %v", err)
	}
	if err := client.AddRule(ctx, bridge.AddRequest{Rule: json.RawMessage(`{"ruleTag":"invalid"}`), ShouldReset: true}); !isNodeError(err, http.StatusBadRequest, "invalid_rule") {
		t.Fatalf("invalid reset: %v", err)
	}
	assertRules("balanced", "", "udp", "new+rule")
	if err := client.RemoveRule(ctx, "new+rule"); err != nil {
		t.Fatal(err)
	}
	if err := client.RemoveRule(ctx, "new+rule"); err != nil {
		t.Fatal("absent tagged rule was not idempotent:", err)
	}
	if err := client.RemoveRule(ctx, ""); !isNodeError(err, http.StatusBadRequest, "invalid_selection") {
		t.Fatalf("missing rule tag: %v", err)
	}
	assertRules("balanced", "", "udp")
	if traffic("new.example.test") != "first" {
		t.Fatal("removal did not change data-plane route")
	}

	newRule.ShouldReset = true
	if err := client.AddRule(ctx, newRule); err != nil {
		t.Fatal(err)
	}
	assertRules("new+rule")
	if _, err := client.Balancer(ctx, "group"); !isNodeError(err, http.StatusNotFound, "balancer_not_found") {
		t.Fatalf("reset kept a balancer: %v", err)
	}
	cfg = strings.ReplaceAll(cfg, "balanced", "reloaded")
	if same, err := client.Start(ctx, bridge.StartRequest{Config: cfg}); err != nil || same != info {
		t.Fatalf("config-defined routing reload replaced execution: %+v, %v", same, err)
	}
	assertRules("reloaded", "", "udp")
	if group, err := client.Balancer(ctx, "group"); err != nil || group.OverrideTarget != "" {
		t.Fatalf("config-defined reload did not restore balancer: %+v, %v", group, err)
	}
}
