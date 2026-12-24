---
page_title: "vyos_bfd_peer Resource"
subcategory: "Dynamic routing"
description: |-
  Configures one BFD peer.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_bfd_peer

Configures one BFD peer. BFD finds a fault of the connection in less than one second.

VyOS path: `protocols bfd peer {address}`

## Example Usage

```hcl
resource "vyos_bfd_profile" "fast" {
  name              = "fast"
  interval_transmit = 100
  interval_receive  = 100
}

resource "vyos_bfd_peer" "core" {
  address          = "10.0.100.2"
  source_interface = "eth1"
  profile          = vyos_bfd_profile.fast.name
}
```

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- `vyos_bfd_profile`, if you set `profile`

## Notes

- For BGP, OSPF or IS-IS, set `bfd` in that resource. The protocol then makes the BFD session itself.
- The interval multiplied by `interval_multiplier` gives the detection time.

## Schema

### Required

- `address` (String) Configures BFD peer to listen and talk to. A change replaces the resource. Value: an IP address.

### Optional

- `echo_mode` (Boolean) Enables the echo transmission mode.
- `interval_echo_interval` (Number) Echo receive transmission interval. Value: 10 to 60000.
- `interval_multiplier` (Number) Multiplier to determine packet loss. Value: 2 to 255. VyOS default: `3`.
- `interval_receive` (Number) Minimum interval of receiving control packets. Value: 10 to 60000. VyOS default: `300`.
- `interval_transmit` (Number) Minimum interval of transmitting control packets. Value: 10 to 60000. VyOS default: `300`.
- `minimum_ttl` (Number) Expect packets with at least this TTL. Value: 1 to 254.
- `multihop` (Boolean) Allow this BFD peer to not be directly connected.
- `passive` (Boolean) Do not attempt to start sessions.
- `profile` (String) Use settings from BFD profile.
- `shutdown` (Boolean) Disable this peer.
- `source_address` (String) Local address to bind our peer listener to. Value: an IP address.
- `source_interface` (String) Interface to use.
- `vrf` (String) VRF instance name. Value: a VRF name.

## Import

The ID is the value of `address`.

```bash
tofu import vyos_bfd_peer.core '10.0.100.2'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_bfd_peer.core
  id = "10.0.100.2"
}
```

## Related documents

- [`vyos_bfd_profile`](vyos_bfd_profile.md)
