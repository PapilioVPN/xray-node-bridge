package xraynode_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	xraynode "github.com/PapilioVPN/xray-node-bridge"
)

func TestNativeAuthoritativeAccountSnapshot(t *testing.T) {
	daemon, core := os.Getenv("XRAY_NODE_TEST_BINARY"), os.Getenv("XRAY_TEST_BINARY")
	if daemon == "" || core == "" {
		t.Skip("set XRAY_NODE_TEST_BINARY and XRAY_TEST_BINARY to absolute paths")
	}
	work, err := os.MkdirTemp("", "xnode-snapshot-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(work) })
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	// Only the explicitly armed replacement pauses. The marker is written
	// after admission, so cancellation is not a timing guess.
	fixture := filepath.Join(work, "core")
	gate := filepath.Join(work, "delay-next-run")
	entered := filepath.Join(work, "replacement-admitted")
	t.Setenv("PAPILIO_TEST_CORE", core)
	t.Setenv("PAPILIO_TEST_GATE", gate)
	t.Setenv("PAPILIO_TEST_ENTERED", entered)
	if err := os.WriteFile(fixture, []byte(`#!/bin/sh
if [ "$1" = run ] && [ -f "$PAPILIO_TEST_GATE" ]; then
  rm "$PAPILIO_TEST_GATE"
  printf ready > "$PAPILIO_TEST_ENTERED"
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
		_, err := client.BaseInfo(ctx)
		return err == nil
	})
	empty := []xraynode.User{}
	if _, err := client.SyncUsers(ctx, empty); !isNodeError(err, http.StatusConflict, "not_running") {
		t.Fatalf("snapshot with no running core: %v", err)
	}

	const oldID = "48db2773-f77c-4da9-be96-c9cd3a46cc10"
	const newID = "2c18bef1-8774-4eb6-a10c-e776a436e202"
	const manualID = "35e84869-e12e-455e-a5b1-d72829870e8a"
	managedPort, excludedPort := freePort(t), freePort(t)
	template := serverConfig(managedPort, "service")
	manual := fmt.Sprintf(`,{"tag":"manual","listen":"127.0.0.1","port":%d,"protocol":"vless","settings":{"decryption":"none","clients":[{"email":"operator@example.test","id":%q}]}}`, excludedPort, manualID)
	cfg := strings.Replace(template, `],"outbounds"`, manual+`],"outbounds"`, 1)
	user := func(id, flow string) xraynode.User {
		return xraynode.User{Email: "client@example.test", Inbounds: []string{"service", "manual"},
			Proxies: xraynode.Proxies{VLESS: &xraynode.VLESS{ID: id, Flow: flow}}}
	}
	start, err := client.Start(ctx, xraynode.StartRequest{Config: cfg, Users: []xraynode.User{user(oldID, "")}, ExcludeInbounds: []string{"manual"}})
	if err != nil {
		t.Fatal(err)
	}
	check := func(port int, id string) func() bool {
		out := fmt.Sprintf(`{"protocol":"vless","settings":{"address":"127.0.0.1","port":%d,"id":%q,"encryption":"none"}}`, port, id)
		return proxyFixture(t, ctx, core, work, freePort(t), out)
	}
	old, updated, excluded := check(managedPort, oldID), check(managedPort, newID), check(excludedPort, manualID)
	eventually(t, ctx, old)
	eventually(t, ctx, excluded)

	if _, err := client.SyncUsers(ctx, nil); !isNodeError(err, http.StatusBadRequest, "snapshot_required") {
		t.Fatalf("nil snapshot is not explicit: %v", err)
	}
	info, err := client.SyncUsers(ctx, []xraynode.User{user(newID, "")})
	if err != nil || info.ExecutionID == start.ExecutionID || old() || !updated() || !excluded() {
		t.Fatalf("replacement did not change just the managed account: %+v, %v", info, err)
	}

	// The pinned native compiler rejects flow names it cannot serve. A failure
	// after stopping the old core must restore the previous desired set.
	_, err = client.SyncUsers(ctx, []xraynode.User{user(oldID, "unsupported-fixture-flow")})
	if !isNodeError(err, http.StatusBadGateway, "snapshot_failed") {
		t.Fatalf("failed replacement: %v", err)
	}
	restored, err := client.BaseInfo(ctx)
	if err != nil || !restored.Started || old() || !updated() || !excluded() {
		t.Fatalf("bad snapshot disturbed previous accounts: %+v, %v", restored, err)
	}
	cleared, err := client.SyncUsers(ctx, empty)
	if err != nil || cleared.ExecutionID == restored.ExecutionID || old() || updated() || !excluded() {
		t.Fatalf("explicit empty snapshot affected the wrong inbound: %+v, %v", cleared, err)
	}

	// The same execution stays running throughout the two live API shapes.
	if same, err := client.SyncUser(ctx, user(oldID, "")); err != nil || same != cleared || !old() {
		t.Fatalf("single live account: %+v, %v", same, err)
	}
	stays := user(manualID, "")
	stays.Email, stays.Inbounds = "untouched@example.test", []string{"service"}
	if same, err := client.SyncUser(ctx, stays); err != nil || same != cleared {
		t.Fatalf("independent live account: %+v, %v", same, err)
	}
	unaffected := check(managedPort, manualID)
	eventually(t, ctx, unaffected)
	change := user(newID, "")
	invalid := []xraynode.UserChunk{{Index: 1, Last: true, Users: []xraynode.User{change}}}
	if _, err := client.SyncUsersChunked(ctx, slices.Values(invalid)); !isNodeError(err, http.StatusBadRequest, "invalid_chunks") || !old() || updated() {
		t.Fatalf("missing chunk mutated managed users: %v", err)
	}
	interrupted, abandon := context.WithCancel(ctx)
	t.Cleanup(abandon)
	if _, err := client.SyncUsersChunked(interrupted, func(yield func(xraynode.UserChunk) bool) {
		yield(xraynode.UserChunk{Index: 0, Users: []xraynode.User{change}})
		abandon()
	}); !errors.Is(err, context.Canceled) || !old() || updated() || !unaffected() {
		t.Fatalf("abandoned chunk sequence mutated accounts: %v", err)
	}
	chunks := []xraynode.UserChunk{
		{Index: 1, Users: []xraynode.User{change}},
		{Index: 0, Users: []xraynode.User{{Email: "not-installed@example.test"}}},
		{Index: 1, Last: true},
	}
	if same, err := client.SyncUsersChunked(ctx, slices.Values(chunks)); err != nil || same != cleared ||
		old() || !updated() || !unaffected() || !excluded() {
		t.Fatalf("chunked delta changed unrelated accounts or replaced the execution: %+v, %v", same, err)
	}
	if same, err := client.SyncUser(ctx, xraynode.User{Email: change.Email}); err != nil || same != cleared ||
		updated() || !unaffected() || !excluded() {
		t.Fatalf("single-account removal touched unrelated users: %+v, %v", same, err)
	}

	// Rollback must restore the live account that was not in the last
	// authoritative snapshot, not an earlier copy of the input.
	if _, err := client.SyncUsers(ctx, []xraynode.User{user(oldID, "unsupported-fixture-flow")}); !isNodeError(err, http.StatusBadGateway, "snapshot_failed") || !unaffected() || updated() || !excluded() {
		t.Fatalf("rollback did not restore live changes: %v", err)
	}

	beforeCancel, err := client.BaseInfo(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(gate, nil, 0600); err != nil {
		t.Fatal(err)
	}
	request, disconnect := context.WithCancel(ctx)
	defer disconnect()
	finished := make(chan error, 1)
	go func() {
		_, err := client.SyncUsers(request, []xraynode.User{user(newID, "")})
		finished <- err
	}()
	eventually(t, ctx, func() bool {
		_, err := os.Stat(entered)
		return err == nil
	})
	disconnect()
	if err := <-finished; !errors.Is(err, context.Canceled) {
		t.Fatalf("disconnect during admitted snapshot: %v", err)
	}
	eventually(t, ctx, func() bool {
		info, err := client.BaseInfo(ctx)
		return err == nil && info.Started && info.ExecutionID != beforeCancel.ExecutionID
	})
	if !updated() || unaffected() || !excluded() {
		t.Fatal("admitted snapshot did not survive caller disconnect")
	}

}

func isNodeError(err error, status int, code string) bool {
	var api *xraynode.APIError
	return errors.As(err, &api) && api.Status == status && api.Code == code
}
