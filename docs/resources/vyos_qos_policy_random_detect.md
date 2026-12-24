---
page_title: "vyos_qos_policy_random_detect Resource"
subcategory: "QoS"
description: |-
  Drops some packets before the queue is full (WRED).
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_qos_policy_random_detect

Drops some packets before the queue is full (WRED). The precedence of the packet sets the probability.

VyOS path: `qos policy random-detect {name}`

## Example Usage

```hcl
resource "vyos_qos_policy_random_detect" "core" {
  name      = "WRED"
  bandwidth = "1gbit"

  precedences = {
    "0" = { minimum_threshold = 10, maximum_threshold = 30, queue_limit = 120 }
    "5" = { minimum_threshold = 20, maximum_threshold = 60, queue_limit = 240 }
  }
}
```

## Notes

- The policy has no effect until a `vyos_qos_interface` uses it.
- Use a different name for each QoS policy, also if the types are different. VyOS finds a conflict only when `vyos_qos_interface` exists.

## Schema

### Required

- `name` (String) Weighted Random Early Detect policy. A change replaces the resource. Value: a name with letters, digits, `-` and `_`.

### Optional

- `bandwidth` (String) Available bandwidth for this policy. VyOS default: `auto`.
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `precedences` (Map of Object) IP precedence. Map key: 0 to 7. See the [nested schema](#nested--precedences).

<a id="nested--precedences"></a>
### Nested schema for `precedences.<key>`

Optional:

- `average_packet` (Number) Average packet size (bytes). Value: 16 to 10240. VyOS default: `1024`.
- `mark_probability` (String) Mark probability for random detection. VyOS default: `10`.
- `maximum_threshold` (Number) Maximum threshold for random detection. Value: 0 to 4096. VyOS default: `18`.
- `minimum_threshold` (Number) Minimum threshold for random detection. Value: 0 to 4096.
- `queue_limit` (Number) Maximum queue size. Value: 1 to 4294967295.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_qos_policy_random_detect.core 'WRED'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_qos_policy_random_detect.core
  id = "WRED"
}
```

## Related documents

- [`vyos_qos_interface`](vyos_qos_interface.md)
