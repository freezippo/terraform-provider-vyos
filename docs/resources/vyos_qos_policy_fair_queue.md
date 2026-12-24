---
page_title: "vyos_qos_policy_fair_queue Resource"
subcategory: "QoS"
description: |-
  Shares an interface equally between the connections (SFQ).
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_qos_policy_fair_queue

Shares an interface equally between the connections (SFQ).

VyOS path: `qos policy fair-queue {name}`

## Example Usage

```hcl
resource "vyos_qos_policy_fair_queue" "lan" {
  name          = "FAIR"
  hash_interval = 10
  queue_limit   = 127
}
```

## Notes

- The policy has no effect until a `vyos_qos_interface` uses it.
- Use a different name for each QoS policy, also if the types are different. VyOS finds a conflict only when `vyos_qos_interface` exists.

## Schema

### Required

- `name` (String) Stochastic Fairness Queueing. A change replaces the resource. Value: a name with letters, digits, `-` and `_`.

### Optional

- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `hash_interval` (Number) Interval in seconds for queue algorithm perturbation. VyOS default: `0`.
- `queue_limit` (Number) Upper limit of the SFQ. Value: 1 to 127. VyOS default: `127`.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_qos_policy_fair_queue.lan 'FAIR'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_qos_policy_fair_queue.lan
  id = "FAIR"
}
```

## Related documents

- [`vyos_qos_interface`](vyos_qos_interface.md)
