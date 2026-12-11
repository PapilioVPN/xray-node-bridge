# Routing

The Bridge exposes the six native route operations on the existing
Unix connection.

| Method | Behavior |
| --- | --- |
| `ListRules` | Read the current native rule order and outbound tags. |
| `Balancer` | Read a tagged balancer, its selected candidates, and any override. |
| `TestRoute` | Evaluate a route without opening a data connection. |
| `AddRule` | Append a native Xray rule, or reset the rule table and balancers explicitly. |
| `RemoveRule` | Remove a rule by tag. Removing a missing nonempty tag is a no-op. |
| `OverrideBalancer` | Override the balancer target or clear it with an empty target. |

```go
route, err := client.TestRoute(ctx, bridge.TestRequest{
    InboundTag:   "service",
    Network:      "tcp",
    TargetDomain: "office.example.test",
    TargetPort:   443,
})
```

To add a rule, give `AddRequest.Rule` a JSON object in Xray's
`routing.rules` format. This is native Xray JSON, not a second rule language.
Live writes are scoped to one core execution. Automatic recovery loads the
configured rules, not the live overrides. After a lost or uncertain write
response, read current state before repeating the write.
