---
page_title: "vyos_qos_policy_network_emulator Resource"
subcategory: "QoS"
description: |-
  Simulates a bad network with delay, loss and errors.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_qos_policy_network_emulator

Simulates a bad network with delay, loss and errors. Use it only for tests.

VyOS path: `qos policy network-emulator {name}`

## Example Usage

```hcl
# For a lab: simulate a satellite link.
resource "vyos_qos_policy_network_emulator" "satellite" {
  name      = "SATELLITE"
  bandwidth = "10mbit"
  delay     = 600
  loss      = 1
}
```

## Notes

- The policy has no effect until a `vyos_qos_interface` uses it.
- Use a different name for each QoS policy, also if the types are different. VyOS finds a conflict only when `vyos_qos_interface` exists.

## Schema

### Required

- `name` (String) Network emulator policy. A change replaces the resource. Value: a name with letters, digits, `-` and `_`.

### Optional

- `bandwidth` (String) Available bandwidth for this policy.
- `corruption` (Number) Introducing error in a random position for chosen percent of packets. Value: 0 to 100.
- `delay` (Number) Adds delay to packets outgoing to chosen network interface. Value: 0 to 65535.
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `duplicate` (Number) Cosen percent of packets is duplicated before queuing them. Value: 0 to 100.
- `loss` (Number) Add independent loss probability to the packets outgoing to chosen network interface. Value: 0 to 100.
- `queue_limit` (Number) Maximum queue size. Value: 1 to 4294967295.
- `reordering` (Number) Emulated packet reordering percentage. Value: 0 to 100.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_qos_policy_network_emulator.satellite 'SATELLITE'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_qos_policy_network_emulator.satellite
  id = "SATELLITE"
}
```

## Related documents

- [`vyos_qos_interface`](vyos_qos_interface.md)
