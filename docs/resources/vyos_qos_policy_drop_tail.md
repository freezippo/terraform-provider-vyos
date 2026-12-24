---
page_title: "vyos_qos_policy_drop_tail Resource"
subcategory: "QoS"
description: |-
  Configures a simple queue with a maximum length.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_qos_policy_drop_tail

Configures a simple queue with a maximum length. The first packet that comes in goes out first.

VyOS path: `qos policy drop-tail {name}`

## Example Usage

```hcl
resource "vyos_qos_policy_drop_tail" "simple" {
  name        = "FIFO"
  queue_limit = 1000
}
```

## Notes

- The policy has no effect until a `vyos_qos_interface` uses it.
- Use a different name for each QoS policy, also if the types are different. VyOS finds a conflict only when `vyos_qos_interface` exists.

## Schema

### Required

- `name` (String) Packet limited First In, First Out queue. A change replaces the resource. Value: a name with letters, digits, `-` and `_`.

### Optional

- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `queue_limit` (Number) Maximum queue size. Value: 1 to 4294967295.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_qos_policy_drop_tail.simple 'FIFO'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_qos_policy_drop_tail.simple
  id = "FIFO"
}
```

## Related documents

- [`vyos_qos_interface`](vyos_qos_interface.md)
