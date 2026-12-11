# Statistics

The Xray Node client reads native statistics through the node's private Unix
socket. Use the same `Client` as for Start or BaseInfo.

| Method | Result |
| --- | --- |
| `BackendStats` | Xray runtime and uptime. |
| `ReadTraffic`, `ResetTraffic` | User, inbound, or outbound counters. Leave `Name` nil for the entire scope. |
| `UserOnlineCount`, `UserOnlineIPs` | Native distinct online addresses by email. |
| `OutboundLatency` | Existing Xray observations. Pass an empty name for all eligible outbounds. |
| `SystemStats` | Main Node host sample with Xray uptime, when available. |

```go
traffic, err := client.ReadTraffic(ctx, xraynode.TrafficSelection{
    Scope: xraynode.OutboundTraffic,
})
if err != nil {
    return err
}
fmt.Println(traffic.ExecutionID, traffic.Stats)
```

Use `NewHost` with the independent Main Node socket. Call
`client.SystemStats(ctx, host)` to combine the host sample with engine uptime.
Check the returned `Ready` and `EngineAvailable` fields independently. An
unavailable engine does not invalidate the host reading, and uptime is zero
until the engine supplies it. Close idle connections on both clients when
finished.

A reset returns the selected values from before the reset. A lost or
unconfirmed response is not proof that the reset failed. Do not retry it
automatically.
