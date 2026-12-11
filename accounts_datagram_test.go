package xraynode_test

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"net"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	xraynode "github.com/PapilioVPN/xray-node-bridge"
)

func TestManagedDatagramTransportTraffic(t *testing.T) {
	daemon, core := os.Getenv("XRAY_NODE_TEST_BINARY"), os.Getenv("XRAY_TEST_BINARY")
	if daemon == "" || core == "" {
		t.Skip("set XRAY_NODE_TEST_BINARY and XRAY_TEST_BINARY to absolute paths")
	}
	work, err := os.MkdirTemp("", "xnode-tunnel-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(work) })
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()

	socket := filepath.Join(work, "node.sock")
	startCommand(t, ctx, daemon, "-socket", socket, "-xray", core)
	client, err := xraynode.New(socket)
	if err != nil {
		t.Fatal(err)
	}
	defer client.CloseIdleConnections()
	eventually(t, ctx, func() bool { _, err := client.BaseInfo(ctx); return err == nil })

	tlsServer, tlsClient := peerTLS(t, work)
	const email, password = "client@example.test", "local-fixture"
	serverKey, peerKey := fixtureCurveKey(t), fixtureCurveKey(t)
	origin := fixtureOrigin(t)
	target := "http://192.0.2.179:8080"
	redirect := strings.TrimPrefix(origin.URL, "http://")
	inboundStream := func(protocol string) map[string]any {
		return map[string]any{"network": protocol, "security": "tls", "tlsSettings": tlsServer}
	}
	outboundStream := func(protocol string, settings map[string]any) map[string]any {
		return map[string]any{"network": protocol, "security": "tls", "tlsSettings": tlsClient, protocol + "Settings": settings}
	}
	scenarios := []struct {
		name, onlineIP      string
		port                int
		user                xraynode.Proxies
		in, out             map[string]any
		inStream, outStream map[string]any
	}{
		{
			name: "hysteria", onlineIP: "127.0.0.2", port: fixtureUDPPort(t),
			user: xraynode.Proxies{Hysteria: &xraynode.Hysteria{Auth: password}},
			in:   map[string]any{"version": 2}, out: map[string]any{"version": 2},
			inStream: inboundStream("hysteria"), outStream: outboundStream("hysteria", map[string]any{"version": 2, "auth": password}),
		},
		{
			name: "masque", onlineIP: "198.51.100.2", port: fixtureUDPPort(t),
			user: xraynode.Proxies{MASQUE: &xraynode.MASQUE{Pass: password}},
			in:   map[string]any{"address": []string{"198.51.100.1/24"}}, out: map[string]any{},
			inStream: inboundStream("masque"), outStream: outboundStream("masque", map[string]any{"user": email, "pass": password}),
		},
		{
			name: "wireguard", onlineIP: "198.51.100.2", port: fixtureUDPPort(t),
			user: xraynode.Proxies{WireGuard: &xraynode.WireGuard{PublicKey: hex.EncodeToString(peerKey.PublicKey().Bytes()), PeerIPs: []string{"198.51.100.2/32"}}},
			in:   map[string]any{"secretKey": hex.EncodeToString(serverKey.Bytes()), "address": []string{"198.51.100.1/24"}},
			out:  map[string]any{"secretKey": hex.EncodeToString(peerKey.Bytes()), "address": []string{"198.51.100.2/32"}, "noKernelTun": true},
		},
	}
	for _, spec := range scenarios {
		t.Run(spec.name, func(t *testing.T) {
			testCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			defer cancel()
			in := map[string]any{"listen": "127.0.0.1", "port": spec.port, "protocol": spec.name, "tag": spec.name, "settings": spec.in}
			out := map[string]any{"protocol": spec.name, "settings": spec.out, "sendThrough": "127.0.0.2"}
			if spec.name == "wireguard" {
				spec.out["peers"] = []map[string]any{
					{"endpoint": net.JoinHostPort("127.0.0.1", strconv.Itoa(spec.port)),
						"publicKey": hex.EncodeToString(serverKey.PublicKey().Bytes()), "allowedIPs": []string{"192.0.2.179/32"}},
				}
			} else {
				spec.out["address"], spec.out["port"] = "127.0.0.1", spec.port
				in["streamSettings"], out["streamSettings"] = spec.inStream, spec.outStream
			}
			cfg, err := json.Marshal(map[string]any{
				"inbounds": []map[string]any{in},
				"policy":   json.RawMessage(inboundAndOnlinePolicy),
				"outbounds": []map[string]any{{"tag": "direct", "protocol": "freedom", "settings": map[string]any{"redirect": redirect,
					"finalRules": []map[string]any{{"action": "allow", "ip": []string{"127.0.0.1/32"}}}}}},
			})
			if err != nil {
				t.Fatal(err)
			}
			info, err := client.Start(testCtx, xraynode.StartRequest{Config: string(cfg), Users: []xraynode.User{
				{Email: email, Inbounds: []string{spec.name}, Proxies: spec.user},
			}})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := client.Stop(ctx); err != nil {
					t.Error(err)
				}
			})
			encoded, err := json.Marshal(out)
			if err != nil {
				t.Fatal(err)
			}
			socksPort := freePort(t)
			probe := proxyProbe(t, testCtx, core, work, socksPort, string(encoded), target)
			eventually(t, testCtx, probe)
			assertNativeTraffic(t, testCtx, client, info.ExecutionID, email, spec.name, "direct", probe)
			assertNativeOnline(t, testCtx, client, info.ExecutionID, email, spec.onlineIP, socksPort, target)
		})
	}
}

func peerTLS(t *testing.T, dir string) (server, client map[string]any) {
	t.Helper()
	s := httptest.NewTLSServer(nil)
	cert := s.TLS.Certificates[0]
	s.Close()
	keyData, err := x509.MarshalPKCS8PrivateKey(cert.PrivateKey)
	if err != nil {
		t.Fatal(err)
	}
	certPath, keyPath := filepath.Join(dir, "cert.pem"), filepath.Join(dir, "key.pem")
	for name, block := range map[string]*pem.Block{
		certPath: {Type: "CERTIFICATE", Bytes: cert.Certificate[0]},
		keyPath:  {Type: "PRIVATE KEY", Bytes: keyData},
	} {
		if err := os.WriteFile(name, pem.EncodeToMemory(block), 0600); err != nil {
			t.Fatal(err)
		}
	}
	sig := sha256.Sum256(cert.Certificate[0])
	return map[string]any{"certificates": []map[string]string{{"certificateFile": certPath, "keyFile": keyPath}}},
		map[string]any{"pinnedPeerCertSha256": hex.EncodeToString(sig[:])}
}

func fixtureCurveKey(t *testing.T) *ecdh.PrivateKey {
	t.Helper()
	k, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func fixtureUDPPort(t *testing.T) int {
	t.Helper()
	l, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.LocalAddr().(*net.UDPAddr).Port
}
