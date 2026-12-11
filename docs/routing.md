# Routing

The Xray Node client exposes the six native route operations on the existing
Unix connection.

| Method | Behavior |
| --- | --- |
| `ListRoutingRules` | Read the current native rule order and outbound tags. |
| `GetBalancerInfo` | Read a tagged balancer, its selected candidates, and any override. |
| `TestRoute` | Evaluate a route without opening a data connection. |
| `AddRoutingRule` | Append a native Xray rule, or reset the rule table and balancers explicitly. |
| `RemoveRoutingRule` | Remove a rule by tag. Removing a missing nonempty tag is a no-op. |
| `OverrideBalancerTarget` | Override the balancer target or clear it with an empty target. |

```go
route, err := client.TestRoute(ctx, xraynode.TestRouteRequest{
    InboundTag:   "service",
    Network:      "tcp",
    TargetDomain: "office.example.test",
    TargetPort:   443,
})
```

To add a rule, give `AddRoutingRuleRequest.Rule` a JSON object in Xray's
`routing.rules` format. This is native Xray JSON, not a second rule language.
Live writes are scoped to one core execution. Automatic recovery loads the
configured rules, not the live overrides. After a lost or uncertain write
response, read current state before repeating the write.
