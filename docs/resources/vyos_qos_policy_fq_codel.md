---
page_title: "vyos_qos_policy_fq_codel Resource"
subcategory: "QoS"
description: |-
  Shares an interface between the connections and keeps the delay small.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_qos_policy_fq_codel

Shares an interface between the connections and keeps the delay small. It does not limit the bandwidth.

VyOS path: `qos policy fq-codel {name}`

## Example Usage

```hcl
resource "vyos_qos_policy_fq_codel" "lan" {
  name   = "LAN-OUT"
  flows  = 1024
  target = 5
}
```

## Notes

- The policy has no effect until a `vyos_qos_interface` uses it.
- Use a different name for each QoS policy, also if the types are different. VyOS finds a conflict only when `vyos_qos_interface` exists.

## Schema

### Required

- `name` (String) Fair Queuing (FQ) with Controlled Delay (CoDel). A change replaces the resource. Value: a name with letters, digits, `-` and `_`.

### Optional

- `codel_quantum` (Number) Deficit in the fair queuing algorithm. Value: 0 to 1048576. VyOS default: `1514`.
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `flows` (Number) Number of flows into which the incoming packets are classified. Value: 1 to 65536. VyOS default: `1024`.
- `interval` (Number) Interval used to measure the delay. Value: 0 to 4294967295. VyOS default: `100`.
- `queue_limit` (Number) Upper limit of the queue. Value: 2 to 10999. VyOS default: `10240`.
- `target` (Number) Acceptable minimum standing/persistent queue delay. Value: 0 to 4294967295. VyOS default: `5`.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_qos_policy_fq_codel.lan 'LAN-OUT'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_qos_policy_fq_codel.lan
  id = "LAN-OUT"
}
```

## Related documents

- [`vyos_qos_interface`](vyos_qos_interface.md)
- [`vyos_qos_policy_cake`](vyos_qos_policy_cake.md)
