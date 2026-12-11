package xraynode_test

import (
	"context"
	"encoding/json"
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
	ctx, cancel := context.WithTimeout(t.Context(), 24*time.Second)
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

	const email = "client@example.test"
	const accountID = "48db2773-f77c-4da9-be96-c9cd3a46cc10"
	const password = "local-fixture"
	const serverKey = "PT09PT09PT09PT09PT09PQ=="
	const accountKey = "cRtbb0dIm7n+zwSMDGptiQ=="

	tlsServer, tlsClient := peerTLS(t, work)
	visionInbound, err := json.Marshal(map[string]any{"security": "tls", "tlsSettings": tlsServer})
	if err != nil {
		t.Fatal(err)
	}
	visionOutbound, err := json.Marshal(map[string]any{"security": "tls", "tlsSettings": tlsClient})
	if err != nil {
		t.Fatal(err)
	}
	const xhttp = `{"network":"xhttp","xhttpSettings":{"path":"/measure","mode":"packet-up"}}`
	cases := []struct {
		name, protocol, inbound, outbound string
		proxies                           xraynode.Proxies
		inStream, outStream               string
	}{
		{"vmess", "vmess", `{}`, fmt.Sprintf(`"id":%q,"security":"auto"`, accountID),
			xraynode.Proxies{VMess: &xraynode.VMess{ID: accountID}}, "null", "null"},
		{"trojan", "trojan", `{}`, fmt.Sprintf(`"password":%q`, password),
			xraynode.Proxies{Trojan: &xraynode.Trojan{Password: password}}, "null", "null"},
		{"ss", "shadowsocks", `{}`, fmt.Sprintf(`"method":"aes-128-gcm","password":%q`, password),
			xraynode.Proxies{Shadowsocks: &xraynode.Shadowsocks{Method: "aes-128-gcm", Password: password}}, "null", "null"},
		{"ss2022", "shadowsocks", fmt.Sprintf(`{"method":"2022-blake3-aes-128-gcm","password":%q}`, serverKey),
			fmt.Sprintf(`"method":"2022-blake3-aes-128-gcm","password":%q`, serverKey+":"+accountKey),
			xraynode.Proxies{Shadowsocks: &xraynode.Shadowsocks{Password: password}}, "null", "null"},
		{"vless-xhttp", "vless", `{"decryption":"none"}`, fmt.Sprintf(`"id":%q,"encryption":"none"`, accountID),
			xraynode.Proxies{VLESS: &xraynode.VLESS{ID: accountID}}, xhttp, xhttp},
		{"vless-vision-tls", "vless", `{"decryption":"none"}`, fmt.Sprintf(`"id":%q,"encryption":"none","flow":"xtls-rprx-vision"`, accountID),
			xraynode.Proxies{VLESS: &xraynode.VLESS{ID: accountID, Flow: "xtls-rprx-vision"}}, string(visionInbound), string(visionOutbound)},
	}
	for _, spec := range cases {
		t.Run(spec.name, func(t *testing.T) {
			caseCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
			defer cancel()
			serverPort, socksPort := freePort(t), freePort(t)
			if serverPort == socksPort {
				socksPort = freePort(t)
			}
			cfg := fmt.Sprintf(`{"inbounds":[{"tag":"service","listen":"127.0.0.1","port":%d,"protocol":%q,"settings":%s,"streamSettings":%s}],"outbounds":[{"tag":"direct","protocol":"freedom","settings":{"finalRules":[{"action":"allow","ip":["127.0.0.1/32"]}]}}],"policy":`+inboundAndOnlinePolicy+`}`,
				serverPort, spec.protocol, spec.inbound, spec.inStream)
			request := xraynode.StartRequest{Config: cfg, Users: []xraynode.User{{
				Email: email, Inbounds: []string{"service"}, Proxies: spec.proxies,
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
			out := fmt.Sprintf(`{"protocol":%q,"sendThrough":"127.0.0.2","settings":{"address":"127.0.0.1","port":%d,%s},"streamSettings":%s}`, spec.protocol, serverPort, spec.outbound, spec.outStream)
			origin := fixtureOrigin(t)
			check := proxyProbe(t, caseCtx, core, work, socksPort, out, origin.URL)
			eventually(t, caseCtx, check)
			assertNativeTraffic(t, caseCtx, client, info.ExecutionID, email, "service", "direct", check)
			assertNativeOnline(t, caseCtx, client, info.ExecutionID, email, "127.0.0.2", socksPort, origin.URL)
		})
	}
}
