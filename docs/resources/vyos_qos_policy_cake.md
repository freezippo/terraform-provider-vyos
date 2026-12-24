# vyos_qos_policy_cake

<!-- cmd/gen makes this file. Do not change it. -->

Common Applications Kept Enhanced (CAKE).

VyOS path: `qos policy cake {name}`

## Import

```bash
tofu import vyos_qos_policy_cake.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Common Applications Kept Enhanced (CAKE). A change replaces the resource. Rule: Only alpha-numeric policy name allowed. |
| `bandwidth` | string | Available bandwidth for this policy. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `flow_isolation_blind` | bool | Disables flow isolation, all traffic passes through a single queue. |
| `flow_isolation_dst_host` | bool | Flows are defined only by destination address. |
| `flow_isolation_dual_dst_host` | bool | Flows are defined by the 5-tuple, fairness is applied first over destination addresses, then over individual flows. |
| `flow_isolation_dual_src_host` | bool | Flows are defined by the 5-tuple, fairness is applied first over source addresses, then over individual flows. |
| `flow_isolation_flow` | bool | Flows are defined by the entire 5-tuple. |
| `flow_isolation_host` | bool | Flows are defined by source-destination host pairs. |
| `flow_isolation_nat` | bool | Perform NAT lookup before applying flow-isolation rules. |
| `flow_isolation_src_host` | bool | Flows are defined only by source address. |
| `flow_isolation_triple_isolate` | bool | Flows are defined by the 5-tuple, fairness is applied over source and destination addresses and also over individual flows (default). |
| `rtt` | number | Round-Trip-Time for Active Queue Management (AQM). VyOS default: `100`. |
