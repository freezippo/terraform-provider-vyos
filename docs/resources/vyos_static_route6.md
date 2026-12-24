---
page_title: "vyos_static_route6 Resource"
subcategory: "Static routing"
description: |-
  Configures one static IPv6 route.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_static_route6

Configures one static IPv6 route. The target is a gateway, an interface, or nothing (`blackhole` and `reject`).

VyOS path: `protocols static route6 {prefix}`

## Example Usage

```hcl
resource "vyos_static_route6" "default" {
  prefix = "::/0"
  next_hop = {
    # A link-local gateway needs an interface.
    "fe80::1" = { interface = "eth0" }
  }
}
```

## Notes

- A link-local gateway (`fe80::...`) needs `interface`.

## Schema

### Required

- `prefix` (String) Static IPv6 route. A change replaces the resource. Value: an IPv6 network, for example `2001:db8::/32`.

### Optional

- `blackhole` (Object) Silently discard pkts when matched. See the [nested schema](#nested--blackhole).
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `interface` (Map of Object) IPv6 gateway interface name. See the [nested schema](#nested--interface).
- `next_hop` (Map of Object) IPv6 gateway address. Map key: an IPv6 address. See the [nested schema](#nested--next_hop).
- `reject` (Object) Emit an ICMP unreachable when matched. See the [nested schema](#nested--reject).

<a id="nested--blackhole"></a>
### Nested schema for `blackhole`

Optional:

- `distance` (Number) Distance for this route. Value: 1 to 255.
- `tag` (Number) Tag value for this route. Value: 1 to 4294967295.

<a id="nested--interface"></a>
### Nested schema for `interface.<key>`

Optional:

- `disable` (Boolean) Disable instance.
- `distance` (Number) Distance for this route. Value: 1 to 255.
- `segments` (String) SRv6 segments.
- `vrf` (String) VRF to leak route. Values: `default` or a VRF name.

<a id="nested--next_hop"></a>
### Nested schema for `next_hop.<key>`

Optional:

- `bfd` (Object) BFD monitoring. See the [nested schema](#nested--next_hop--bfd).
- `disable` (Boolean) Disable instance.
- `distance` (Number) Distance for this route. Value: 1 to 255.
- `interface` (String) Gateway interface name.
- `segments` (String) SRv6 segments.
- `vrf` (String) VRF to leak route. Values: `default` or a VRF name.

<a id="nested--next_hop--bfd"></a>
### Nested schema for `next_hop.<key>.bfd`

Optional:

- `multi_hop_source_address` (String) Local address for a multihop BFD session.
- `profile` (String) Use settings from BFD profile.

<a id="nested--reject"></a>
### Nested schema for `reject`

Optional:

- `distance` (Number) Distance for this route. Value: 1 to 255.
- `tag` (Number) Tag value for this route. Value: 1 to 4294967295.

## Import

The ID is the value of `prefix`.

```bash
tofu import vyos_static_route6.default '::/0'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_static_route6.default
  id = "::/0"
}
```

## Related documents

- [`vyos_static_route`](vyos_static_route.md)
- [`vyos_vrf_static_route6`](vyos_vrf_static_route6.md)
