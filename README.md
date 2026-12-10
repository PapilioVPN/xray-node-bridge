# Xray Node Go Bridge

[فارسی](README.fa.md)

A small Go client for one Xray Node instance over its local Unix socket.
The client owns its HTTP connection pool. Create one client per instance
and reuse it.

```go
import xraynode "github.com/PapilioVPN/xray-node-bridge"

client, err := xraynode.New("/path/to/private-runtime/api.sock", "example")
if err != nil {
    return err
}
defer client.CloseIdleConnections()

state, err := client.Start(ctx)
if err != nil {
    return err
}
// Use Status to read back ambiguous outcomes. Start does not attest traffic.
_, err = client.Stop(ctx, state.ExecutionID)
return err
```

The client implements the Xray Node v1 contract defined in
`docs/lifecycle.md` in the daemon repository.
Transport errors may follow an applied mutation. The client does not retry
mutations. Server error replies have type `*xraynode.APIError`.
The module has not been published in this increment.

With Xray Node 0.1.0-alpha.4 or newer and its native stats socket configured,
`client.BackendStats(ctx)` reads the managed process runtime counters over
the same connection pool.

With Xray Node 0.1.0-alpha.5 or newer, `client.ReadTraffic(ctx, selection)`
and `client.ResetTraffic(ctx, selection)` expose the six named/group traffic
selections through the same client. Do not replay an unconfirmed reset.

Use Go 1.26.11 or newer. Run `GOWORK=off go test -race ./...`. To exercise a
real daemon, set `XRAY_NODE_TEST_BINARY` to an absolute path to the built
daemon and `XRAY_TEST_BINARY` to an absolute path to official Xray v26.11.9,
then run the same command. Fixtures use only temporary local sockets and
loopback traffic.

[GNU General Public License version 3](LICENSE)
