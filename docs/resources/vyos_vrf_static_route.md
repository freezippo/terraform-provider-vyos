---
page_title: "vyos_vrf_static_route Resource"
subcategory: "VRF"
description: |-
  Configures one static IPv4 route in a VRF.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_vrf_static_route

Configures one static IPv4 route in a VRF.

VyOS path: `vrf name {vrf} protocols static route {prefix}`

## Example Usage

```hcl
resource "vyos_vrf" "guests" {
  name  = "guests"
  table = 200
}

resource "vyos_vrf_static_route" "default" {
  vrf      = vyos_vrf.guests.name
  prefix   = "0.0.0.0/0"
  next_hop = { "10.0.20.254" = {} }
}
```

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- `vyos_vrf`

## Notes

- The destroy operation also removes `vrf name {vrf} protocols`, if it has no other content.

## Schema

### Required

- `prefix` (String) Static IPv4 route. A change replaces the resource. Value: an IPv4 network, for example `192.0.2.0/24`.
- `vrf` (String) Virtual Routing and Forwarding instance. A change replaces the resource. Value: a VRF name.

### Optional

- `blackhole` (Object) Silently discard pkts when matched. See the [nested schema](#nested--blackhole).
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `dhcp_interfaces` (Set of String) DHCP interface supplying next-hop IP address.
- `interface` (Map of Object) Next-hop IPv4 router interface. See the [nested schema](#nested--interface).
- `next_hop` (Map of Object) Next-hop IPv4 router address. Map key: an IPv4 address. See the [nested schema](#nested--next_hop).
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

The ID contains `vrf` and `prefix`, with a space between them.

```bash
tofu import vyos_vrf_static_route.default 'guests 0.0.0.0/0'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_vrf_static_route.default
  id = "guests 0.0.0.0/0"
}
```

## Related documents

- [`vyos_vrf`](vyos_vrf.md)
- [`vyos_static_route`](vyos_static_route.md)
