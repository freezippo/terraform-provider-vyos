---
page_title: "vyos_static_route Resource"
subcategory: "Static routing"
description: |-
  Configures one static IPv4 route.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_static_route

Configures one static IPv4 route. The target is a gateway, an interface, or nothing (`blackhole` and `reject`).

VyOS path: `protocols static route {prefix}`

## Example Usage

```hcl
# The default route, with a second gateway that VyOS uses if the first one is not there.
resource "vyos_static_route" "default" {
  prefix      = "0.0.0.0/0"
  description = "Internet"
  next_hop = {
    "203.0.113.1"  = {}
    "198.51.100.1" = { distance = 10 }
  }
}

# Drop the traffic to private networks that have no better route.
resource "vyos_static_route" "rfc1918" {
  prefix    = "10.0.0.0/8"
  blackhole = { distance = 254 }
}
```

## Notes

- Many gateways with the same `distance` share the traffic. A gateway with a larger `distance` is a reserve.
- VyOS uses the reserve only if the interface of the first gateway is down. To examine the gateway itself, use `bfd` or `vyos_failover_route`.

## Schema

### Required

- `prefix` (String) Static IPv4 route. A change replaces the resource. Value: an IPv4 network, for example `192.0.2.0/24`.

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

The ID is the value of `prefix`.

```bash
tofu import vyos_static_route.default '0.0.0.0/0'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_static_route.default
  id = "0.0.0.0/0"
}
```

## Related documents

- [`vyos_static_route6`](static_route6.md)
- [`vyos_failover_route`](failover_route.md)
- [`vyos_static_table`](static_table.md)
- [`vyos_vrf_static_route`](vrf_static_route.md)
- Data source [`vyos_routes`](../data-sources/routes.md)
