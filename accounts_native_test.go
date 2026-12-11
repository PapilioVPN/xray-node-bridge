package xraynode_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	xraynode "github.com/PapilioVPN/xray-node-bridge"
)

func TestManagedAccountTraffic(t *testing.T) {
	daemon, core := os.Getenv("XRAY_NODE_TEST_BINARY"), os.Getenv("XRAY_TEST_BINARY")
	if daemon == "" || core == "" {
		t.Skip("set XRAY_NODE_TEST_BINARY and XRAY_TEST_BINARY to absolute paths")
	}
	work, err := os.MkdirTemp("", "xnode-proxy-")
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
		state, err := client.BaseInfo(ctx)
		return err == nil && !state.Started
	})

	const accountID = "48db2773-f77c-4da9-be96-c9cd3a46cc10"
	const password = "local-fixture"
	const serverKey = "PT09PT09PT09PT09PT09PQ=="
	const accountKey = "cRtbb0dIm7n+zwSMDGptiQ=="

	cases := []struct {
		name, protocol, inbound, outbound string
		proxies                           xraynode.Proxies
	}{
		{"vmess", "vmess", `{}`, fmt.Sprintf(`"id":%q,"security":"auto"`, accountID),
			xraynode.Proxies{VMess: &xraynode.VMess{ID: accountID}}},
		{"trojan", "trojan", `{}`, fmt.Sprintf(`"password":%q`, password),
			xraynode.Proxies{Trojan: &xraynode.Trojan{Password: password}}},
		{"ss", "shadowsocks", `{}`, fmt.Sprintf(`"method":"aes-128-gcm","password":%q`, password),
			xraynode.Proxies{Shadowsocks: &xraynode.Shadowsocks{Method: "aes-128-gcm", Password: password}}},
		{"ss2022", "shadowsocks", fmt.Sprintf(`{"method":"2022-blake3-aes-128-gcm","password":%q}`, serverKey),
			fmt.Sprintf(`"method":"2022-blake3-aes-128-gcm","password":%q`, serverKey+":"+accountKey),
			xraynode.Proxies{Shadowsocks: &xraynode.Shadowsocks{Password: password}}},
	}
	for _, spec := range cases {
		t.Run(spec.name, func(t *testing.T) {
			caseCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
			defer cancel()
			serverPort, socksPort := freePort(t), freePort(t)
			if serverPort == socksPort {
				socksPort = freePort(t)
			}
			cfg := fmt.Sprintf(`{"inbounds":[{"tag":"service","listen":"127.0.0.1","port":%d,"protocol":%q,"settings":%s}],"outbounds":[{"protocol":"freedom","settings":{"finalRules":[{"action":"allow","ip":["127.0.0.1/32"]}]}}]}`,
				serverPort, spec.protocol, spec.inbound)
			request := xraynode.StartRequest{Config: cfg, Users: []xraynode.User{{
				Email: "client@example.test", Inbounds: []string{"service"}, Proxies: spec.proxies,
			}}}
			info, err := client.Start(caseCtx, request)
			if err != nil || !info.Started {
				t.Fatalf("start: %+v, %v", info, err)
			}
			t.Cleanup(func() {
				if err := client.Stop(ctx); err != nil {
					t.Error(err)
				}
			})
			out := fmt.Sprintf(`{"protocol":%q,"settings":{"address":"127.0.0.1","port":%d,%s}}`, spec.protocol, serverPort, spec.outbound)
			check := proxyFixture(t, caseCtx, core, work, socksPort, out)
			eventually(t, caseCtx, check)
		})
	}
}
