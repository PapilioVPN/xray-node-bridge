# Statistics

Use the same Bridge client to read native statistics through the same Xray Node
connection that serves lifecycle requests.

| Method | Result |
| --- | --- |
| `Runtime` | Xray runtime and uptime. |
| `ReadTraffic`, `ResetTraffic` | User, inbound, or outbound counters. Leave `Name` nil for the entire scope. |
| `OnlineCount`, `OnlineIPs` | Native distinct online addresses by email. |
| `Latency` | Existing Xray observations. Pass an empty name for all eligible outbounds. |
| `SystemStats` | Main Node host sample with Xray uptime, when available. |

```go
traffic, err := client.ReadTraffic(ctx, bridge.TrafficSelection{
    Scope: bridge.OutboundTraffic,
})
if err != nil {
    return err
}
fmt.Println(traffic.ExecutionID, traffic.Stats)
```

Use `bridge.NewHost` with the independent Main Node socket. Call
`hostClient.SystemStats(ctx, client)` to combine the host sample with engine uptime.
Check the returned `Ready` and `EngineAvailable` fields independently. An
unavailable engine does not invalidate the host reading, and uptime is zero
until the engine supplies it. Close idle connections on both clients when
finished.

A reset returns the selected values from before the reset. A lost or
unconfirmed response is not proof that the reset failed. Do not retry it
automatically.
