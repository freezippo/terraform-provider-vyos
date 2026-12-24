---
page_title: "vyos_qos_policy_rate_control Resource"
subcategory: "QoS"
description: |-
  Limits the bandwidth of an interface with a token bucket (TBF).
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_qos_policy_rate_control

Limits the bandwidth of an interface with a token bucket (TBF). It has no classes.

VyOS path: `qos policy rate-control {name}`

## Example Usage

```hcl
resource "vyos_qos_policy_rate_control" "slow" {
  name      = "SLOW-10M"
  bandwidth = "10mbit"
  burst     = "15k"
  latency   = 50
}
```

## Notes

- The policy has no effect until a `vyos_qos_interface` uses it.
- Use a different name for each QoS policy, also if the types are different. VyOS finds a conflict only when `vyos_qos_interface` exists.

## Schema

### Required

- `name` (String) Rate limiting policy (Token Bucket Filter). A change replaces the resource. Value: a name with letters, digits, `-` and `_`.

### Optional

- `bandwidth` (String) Available bandwidth for this policy.
- `burst` (String) Burst size for this class. VyOS default: `15k`.
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `latency` (Number) Maximum latency. Value: 0 to 4096. VyOS default: `50`.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_qos_policy_rate_control.slow 'SLOW-10M'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_qos_policy_rate_control.slow
  id = "SLOW-10M"
}
```

## Related documents

- [`vyos_qos_interface`](vyos_qos_interface.md)
- [`vyos_qos_policy_shaper`](vyos_qos_policy_shaper.md)
