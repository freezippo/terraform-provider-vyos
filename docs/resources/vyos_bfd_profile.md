---
page_title: "vyos_bfd_profile Resource"
subcategory: "Dynamic routing"
description: |-
  Configures a BFD profile with the intervals for the detection of a fault.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_bfd_profile

Configures a BFD profile with the intervals for the detection of a fault. Many peers and protocols can use it.

VyOS path: `protocols bfd profile {name}`

## Example Usage

```hcl
resource "vyos_bfd_profile" "fast" {
  name                = "fast"
  interval_transmit   = 100
  interval_receive    = 100
  interval_multiplier = 3
}
```

## Notes

- To change the name while a different resource uses it, set `lifecycle { create_before_destroy = true }`. OpenTofu then makes the new object first. Set it also before you remove the object together with the reference.

## Schema

### Required

- `name` (String) Configure BFD profile used by individual peer. A change replaces the resource. Value: a text that matches `[-_a-zA-Z0-9]{1,32}`.

### Optional

- `echo_mode` (Boolean) Enables the echo transmission mode.
- `interval_echo_interval` (Number) Echo receive transmission interval. Value: 10 to 60000.
- `interval_multiplier` (Number) Multiplier to determine packet loss. Value: 2 to 255. VyOS default: `3`.
- `interval_receive` (Number) Minimum interval of receiving control packets. Value: 10 to 60000. VyOS default: `300`.
- `interval_transmit` (Number) Minimum interval of transmitting control packets. Value: 10 to 60000. VyOS default: `300`.
- `minimum_ttl` (Number) Expect packets with at least this TTL. Value: 1 to 254.
- `passive` (Boolean) Do not attempt to start sessions.
- `shutdown` (Boolean) Disable this peer.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_bfd_profile.fast 'fast'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_bfd_profile.fast
  id = "fast"
}
```

## Related documents

- [`vyos_bfd_peer`](vyos_bfd_peer.md)
- [`vyos_bgp_neighbor`](vyos_bgp_neighbor.md)
