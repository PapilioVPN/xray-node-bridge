# Go client

Import **github.com/PapilioVPN/xray-node-bridge/bridge** as **bridge**. The module
exposes one public package in **bridge/**. Use one connection across operations.
HTTP and gRPC live under **internal/**.

| Operations | Methods |
| --- | --- |
| Lifecycle | **Start**, **Info**, **Stop** |
| Accounts | **SyncOne**, **SyncBatch**, **Replace** |
| Routing | **ListRules**, **Balancer**, **TestRoute**, **AddRule**, **RemoveRule**, **OverrideBalancer** |
| Statistics | **Runtime**, **ReadTraffic**, **ResetTraffic**, **OnlineCount**, **OnlineIPs**, **Latency** |
| Logs | **OpenLogs**. The reader calls **Close** when finished. |
| Validation and inventory | **ValidateConfig**, **ListInbounds**, **ListOutbounds**, **CountInboundUsers**, **HasInboundUser** |

**New** prepares a client for the Xray Node socket. It does not dial at
construction. **CloseIdleConnections** releases idle connections without
stopping active requests. Main Node host samples use the independent
**NewHost** client and a separate socket.

## HTTP and gRPC

Use **bridge.New(socket)** for HTTP. For gRPC, create a native grpc-go
connection to the separate management socket and pass it to
**bridge.NewGRPC(conn)**. The application owns that connection, including its
credentials, deadlines and Close. Reuse it across operations. There is no
protocol fallback or automatic application-level retry.

    conn, err := grpc.NewClient("unix:///opt/papiliovpn-xray-node/run/node-grpc.sock",
        grpc.WithTransportCredentials(insecure.NewCredentials()),
        grpc.WithDisableRetry())
    if err != nil {
        return err
    }
    defer conn.Close()
    client, err := bridge.NewGRPC(conn)
    if err != nil {
        return err
    }
    info, err := client.Info(ctx)

Both sockets manage the same Node execution. The gRPC socket is Unix-local
and protected by filesystem ownership. Bridge never connects to Xray Core's
internal gRPC service. The management gRPC service is available starting with
[Xray Node v0.1.0-alpha.2](https://github.com/PapilioVPN/xray-node/releases/tag/v0.1.0-alpha.2).

The **internal/grpcapi/nodev1/node.proto** snapshot matches the
[Node schema](https://github.com/PapilioVPN/xray-node/blob/e0319817ac4fc1e326057cc3af83dee97bca998e/internal/grpcapi/nodev1/node.proto) byte for byte. To regenerate bindings, run
**bash scripts/ci/generate-grpc.sh** with protoc 32.1, protoc-gen-go v1.36.12
and protoc-gen-go-grpc v1.6.1.

Validation and inventory require Xray Node v0.1.0-alpha.3 or later.
Validation does not replace the current execution or reserve ports. Inventory
contains tags, counts or one membership result and carries the execution ID.
It never returns an account's credentials.

Use a context on every operation. An admitted write can finish after its
caller disconnects. Check current state after an uncertain write. Do not
retry a counter reset automatically.
