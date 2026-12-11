package bridge_test

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	bridge "github.com/PapilioVPN/xray-node-bridge/bridge"
)

func TestCapabilitiesReuseUnixConnection(t *testing.T) {
	dir, err := os.MkdirTemp("", "bridge-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	socket := filepath.Join(dir, "node.sock")
	listener, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	var opened atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/info", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, "{\"started\":false,\"node_version\":\"test\"}")
	})
	mux.HandleFunc("GET /v1/routing/rules", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, "{\"execution_id\":\"test\",\"rules\":[]}")
	})
	mux.HandleFunc("GET /v1/logs", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusConflict)
		_, _ = fmt.Fprint(w, "{\"code\":\"not_running\"}")
	})
	server := &http.Server{Handler: mux, ConnState: func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			opened.Add(1)
		}
	}}
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(func() { _ = server.Close() })

	client, err := bridge.New(socket)
	if err != nil {
		t.Fatal(err)
	}
	defer client.CloseIdleConnections()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	if info, err := client.Info(ctx); err != nil || info.NodeVersion != "test" {
		t.Fatalf("read node info: %+v, %v", info, err)
	}
	if rules, err := client.ListRules(ctx); err != nil || rules.ExecutionID != "test" {
		t.Fatalf("read active rules: %+v, %v", rules, err)
	}
	var response *bridge.APIError
	if _, err := client.OpenLogs(ctx); !errors.As(err, &response) ||
		response.Status != http.StatusConflict || response.Code != "not_running" {
		t.Fatalf("expected the typed log response, got %v", err)
	}
	if got := opened.Load(); got != 1 {
		t.Fatalf("expected one pooled Unix connection for all calls, opened %d", got)
	}
}
