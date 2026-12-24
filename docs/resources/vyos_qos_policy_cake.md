---
page_title: "vyos_qos_policy_cake Resource"
subcategory: "QoS"
description: |-
  Limits the bandwidth and shares it equally between the hosts and the connections.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_qos_policy_cake

Limits the bandwidth and shares it equally between the hosts and the connections. It needs almost no configuration.

VyOS path: `qos policy cake {name}`

## Example Usage

```hcl
# The simplest solution for a slow line with high delays.
resource "vyos_qos_policy_cake" "upload" {
  name               = "UPLOAD"
  bandwidth          = "40mbit" # a little less than the line speed
  rtt                = 100
  flow_isolation_nat = true
}
```

## Notes

- Set `bandwidth` a little lower than the speed of the line.
- The policy has no effect until a `vyos_qos_interface` uses it.
- Use a different name for each QoS policy, also if the types are different. VyOS finds a conflict only when `vyos_qos_interface` exists.

## Schema

### Required

- `name` (String) Common Applications Kept Enhanced (CAKE). A change replaces the resource. Value: a name with letters, digits, `-` and `_`.

### Optional

- `bandwidth` (String) Available bandwidth for this policy.
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `flow_isolation_blind` (Boolean) Disables flow isolation, all traffic passes through a single queue.
- `flow_isolation_dst_host` (Boolean) Flows are defined only by destination address.
- `flow_isolation_dual_dst_host` (Boolean) Flows are defined by the 5-tuple, fairness is applied first over destination addresses, then over individual flows.
- `flow_isolation_dual_src_host` (Boolean) Flows are defined by the 5-tuple, fairness is applied first over source addresses, then over individual flows.
- `flow_isolation_flow` (Boolean) Flows are defined by the entire 5-tuple.
- `flow_isolation_host` (Boolean) Flows are defined by source-destination host pairs.
- `flow_isolation_nat` (Boolean) Perform NAT lookup before applying flow-isolation rules.
- `flow_isolation_src_host` (Boolean) Flows are defined only by source address.
- `flow_isolation_triple_isolate` (Boolean) Flows are defined by the 5-tuple, fairness is applied over source and destination addresses and also over individual flows (default).
- `rtt` (Number) Round-Trip-Time for Active Queue Management (AQM). VyOS default: `100`.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_qos_policy_cake.upload 'UPLOAD'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_qos_policy_cake.upload
  id = "UPLOAD"
}
```

## Related documents

- [`vyos_qos_interface`](vyos_qos_interface.md)
- [`vyos_qos_policy_fq_codel`](vyos_qos_policy_fq_codel.md)
