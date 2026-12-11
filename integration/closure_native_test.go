package integration_test

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/PapilioVPN/xray-node-bridge/bridge"
)

func TestNativeConfigSafetyAndInventory(t *testing.T) {
	daemon, core := os.Getenv("XRAY_NODE_TEST_BINARY"), os.Getenv("XRAY_TEST_BINARY")
	if daemon == "" || core == "" {
		t.Skip("set XRAY_NODE_TEST_BINARY and XRAY_TEST_BINARY")
	}
	work, err := os.MkdirTemp("", "xray-closure-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(work) })
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	// Count only explicit native validation calls, not real startups or the
	// converter already used by live routing changes.
	marker := filepath.Join(work, "validations")
	t.Setenv("PAPILIO_NATIVE_CORE", core)
	t.Setenv("PAPILIO_VALIDATION_LOG", marker)
	wrapper := filepath.Join(work, "core")
	script := "#!/bin/sh\nif [ \"$1\" = run ] && [ \"$2\" = -test ]; then\n  printf x >> \"$PAPILIO_VALIDATION_LOG\"\nfi\nexec \"$PAPILIO_NATIVE_CORE\" \"$@\"\n"
	if err := os.WriteFile(wrapper, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	validations := func(want int) {
		t.Helper()
		value, err := os.ReadFile(marker)
		if (err != nil && !os.IsNotExist(err)) || len(value) != want {
			t.Fatalf("native validation calls: got %d, want %d, read error %v", len(value), want, err)
		}
	}
	socket := filepath.Join(work, "node.sock")
	startCommand(t, ctx, daemon, "-socket", socket, "-xray", wrapper)
	client, err := newClient(t, socket)
	if err != nil {
		t.Fatal(err)
	}
	defer client.CloseIdleConnections()
	eventually(t, ctx, func() bool {
		_, err := client.Info(ctx)
		return err == nil
	})
	if _, err := client.ListInbounds(ctx); !isNodeError(err, http.StatusConflict, "not_running") {
		t.Fatalf("inventory without an execution: %v", err)
	}

	currentPort := freePort(t)
	base := serverConfig(currentPort, "service")
	plainPort := freePort(t)
	base = strings.Replace(base, "\"inbounds\":[", fmt.Sprintf(`"inbounds":[{"listen":"127.0.0.1","port":%d,"tag":"plain","protocol":"dokodemo-door","settings":{"address":"127.0.0.1","port":80}},`, plainPort), 1)
	req := bridge.StartRequest{Config: base}
	started, err := client.Start(ctx, req)
	if err != nil || !started.Started {
		t.Fatalf("cold start: %+v, %v", started, err)
	}
	if attached, err := client.Start(ctx, req); err != nil || attached != started {
		t.Fatalf("same-config attach: %+v, %v", attached, err)
	}
	live := req
	live.Config = strings.TrimSuffix(req.Config, "}") +
		`,"routing":{"rules":[{"type":"field","inboundTag":["service"],"outboundTag":"direct","ruleTag":"live"}]}}`
	if changed, err := client.Start(ctx, live); err != nil || changed != started {
		t.Fatalf("live update: %+v, %v", changed, err)
	}
	validations(0)

	const email = "live@example.test"
	const accountID = "48db2773-f77c-4da9-be96-c9cd3a46cc10"
	user := bridge.User{Email: email, Inbounds: []string{"service"}, Proxies: bridge.Proxies{VLESS: &bridge.VLESS{ID: accountID}}}
	if _, err := client.SyncOne(ctx, user); err != nil {
		t.Fatal(err)
	}
	inbounds, err := client.ListInbounds(ctx)
	if err != nil || inbounds.ExecutionID != started.ExecutionID ||
		len(inbounds.Tags) != 2 || !slices.Contains(inbounds.Tags, "service") || !slices.Contains(inbounds.Tags, "plain") {
		t.Fatalf("effective inbound tags: %+v, %v", inbounds, err)
	}
	outbounds, err := client.ListOutbounds(ctx)
	if err != nil || outbounds.ExecutionID != started.ExecutionID || !slices.Equal(outbounds.Tags, []string{"direct"}) {
		t.Fatalf("effective outbound tags: %+v, %v", outbounds, err)
	}
	count, err := client.CountInboundUsers(ctx, "service")
	if err != nil || count.Count != 1 || count.InboundTag != "service" || count.ExecutionID != started.ExecutionID {
		t.Fatalf("native count: %+v, %v", count, err)
	}
	present, err := client.HasInboundUser(ctx, "service", email)
	if err != nil || !present.Present || present.Email != email || present.ExecutionID != started.ExecutionID {
		t.Fatalf("native membership: %+v, %v", present, err)
	}
	missing, err := client.HasInboundUser(ctx, "service", "missing@example.test")
	if err != nil || missing.Present || missing.ExecutionID != started.ExecutionID {
		t.Fatalf("native absent account: %+v, %v", missing, err)
	}
	if _, err := client.CountInboundUsers(ctx, "missing"); !isNodeError(err, http.StatusNotFound, "inbound_not_found") {
		t.Fatalf("nonexistent inbound: %v", err)
	}
	if _, err := client.CountInboundUsers(ctx, "plain"); !isNodeError(err, http.StatusNotImplemented, "user_management_unsupported") {
		t.Fatalf("non-user-managing inbound: %v", err)
	}
	if _, err := client.HasInboundUser(ctx, "service", ""); !isNodeError(err, http.StatusBadRequest, "invalid_selection") {
		t.Fatalf("an empty email must not enumerate users: %v", err)
	}

	reachesOrigin := proxyFixture(t, ctx, core, work, freePort(t), fmt.Sprintf(
		`{"protocol":"vless","settings":{"vnext":[{"address":"127.0.0.1","port":%d,"users":[{"id":%q,"encryption":"none"}]}]}}`, currentPort, accountID))
	eventually(t, ctx, reachesOrigin)
	bad := bridge.StartRequest{Config: `{"outbounds":[{"protocol":"not-a-valid-xray-protocol"}]}`}
	if err := client.ValidateConfig(ctx, bad); !isNodeError(err, http.StatusBadRequest, "invalid_config") {
		t.Fatalf("explicit validation: %v", err)
	}
	if _, err := client.Start(ctx, bad); !isNodeError(err, http.StatusBadRequest, "invalid_config") {
		t.Fatalf("native rejection before replacement: %v", err)
	}
	validations(2)
	state, err := client.Info(ctx)
	if err != nil || state != started || !reachesOrigin() {
		t.Fatalf("bad candidate disturbed the old execution: %+v, %v", state, err)
	}

	occupied, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer occupied.Close()
	busy := bridge.StartRequest{Config: serverConfig(occupied.Addr().(*net.TCPAddr).Port, "occupied")}
	if err := client.ValidateConfig(ctx, busy); err != nil {
		t.Fatalf("native validation should not bind: %v", err)
	}
	if _, err := client.Start(ctx, busy); !isNodeError(err, http.StatusBadGateway, "start_failed") {
		t.Fatalf("runtime bind failure: %v", err)
	}
	validations(4)
	restored, err := client.Info(ctx)
	if err != nil || !restored.Started || restored.ExecutionID == started.ExecutionID {
		t.Fatalf("expected a restored core with a new execution: %+v, %v", restored, err)
	}
	present, err = client.HasInboundUser(ctx, "service", email)
	if err != nil || !present.Present || present.ExecutionID != restored.ExecutionID || !reachesOrigin() {
		t.Fatalf("restoration lost the previous live account or its traffic: %+v, %v", present, err)
	}
}
