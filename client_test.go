package xraynode_test

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	xraynode "github.com/PapilioVPN/xray-node-bridge"
)

func socketDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "xray-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return dir
}

func serveSocket(t *testing.T, path string, handler http.Handler) {
	t.Helper()
	l, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: handler, ReadHeaderTimeout: time.Second}
	done := make(chan error, 1)
	go func() { done <- srv.Serve(l) }()
	t.Cleanup(func() {
		_ = srv.Close()
		if err := <-done; !errors.Is(err, http.ErrServerClosed) {
			t.Error(err)
		}
	})
}

func TestClientErrors(t *testing.T) {
	path := filepath.Join(socketDir(t), "api.sock")
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/instances/missing", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = io.WriteString(w, `{"code":"instance_not_found"}`)
	})
	mux.HandleFunc("GET /v1/instances/large", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, strings.Repeat("x", 16385))
	})
	mux.HandleFunc("GET /v1/instances/wait", func(_ http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	})
	serveSocket(t, path, mux)

	missing, _ := xraynode.New(path, "missing")
	t.Cleanup(missing.CloseIdleConnections)
	var api *xraynode.APIError
	if _, err := missing.Status(t.Context()); !errors.As(err, &api) ||
		api.Code != "instance_not_found" || api.StatusCode != 404 {
		t.Fatalf("expected typed error, got %v", err)
	}

	large, _ := xraynode.New(path, "large")
	t.Cleanup(large.CloseIdleConnections)
	if _, err := large.Status(t.Context()); err == nil || !strings.Contains(err.Error(), "size limit") {
		t.Fatalf("oversized reply: %v", err)
	}

	wait, _ := xraynode.New(path, "wait")
	t.Cleanup(wait.CloseIdleConnections)
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Millisecond)
	defer cancel()
	if _, err := wait.Status(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline, got %v", err)
	}
}

func TestBackendStatsPreserveWideCounters(t *testing.T) {
	path := filepath.Join(socketDir(t), "api.sock")
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/instances/test/backend-stats", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"instance_id":"test","execution_id":"NP3DCNAX2YZUTLBVSY3DFYRO2M","alloc_bytes":"18446744073709551615","uptime_seconds":9}`)
	})
	serveSocket(t, path, mux)
	client, err := xraynode.New(path, "test")
	if err != nil {
		t.Fatal(err)
	}
	defer client.CloseIdleConnections()
	got, err := client.BackendStats(t.Context())
	if err != nil || got.AllocBytes != ^uint64(0) || got.UptimeSeconds != 9 {
		t.Fatalf("stats %+v, error %v", got, err)
	}
}
