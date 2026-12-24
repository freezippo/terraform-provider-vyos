---
page_title: "vyos_static_table Resource"
subcategory: "Static routing"
description: |-
  Configures an extra routing table with its routes.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_static_table

Configures an extra routing table with its routes. A policy route or a local policy route selects this table for some of the traffic.

VyOS path: `protocols static table {table}`

## Example Usage

```hcl
# The traffic from the guest network uses the second provider.
resource "vyos_static_table" "isp2" {
  table       = 100
  description = "Second provider"
  routes = {
    "0.0.0.0/0" = { next_hop = { "198.51.100.1" = {} } }
  }
}

resource "vyos_policy_route" "guests" {
  name       = "GUESTS"
  interfaces = ["eth1.20"]
  rules = {
    10 = { source_address = "10.0.20.0/24", set_table = vyos_static_table.isp2.table }
  }
}
```

## Notes

- The destroy operation also removes `protocols static`, if it has no other content.
- The table contains only the routes that you write. It does not contain the connected networks.

## Schema

### Required

- `table` (String) Policy route table number. A change replaces the resource. Value: 1 to 200.

### Optional

- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `routes` (Map of Object) Static IPv4 route. Map key: an IPv4 network, for example `192.0.2.0/24`. See the [nested schema](#nested--routes).
- `routes6` (Map of Object) Static IPv6 route. Map key: an IPv6 network, for example `2001:db8::/32`. See the [nested schema](#nested--routes6).

<a id="nested--routes"></a>
### Nested schema for `routes.<key>`

Optional:

- `blackhole` (Object) Silently discard pkts when matched. See the [nested schema](#nested--routes--blackhole).
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `dhcp_interfaces` (Set of String) DHCP interface supplying next-hop IP address.
- `interface` (Map of Object) Next-hop IPv4 router interface. See the [nested schema](#nested--routes--interface).
- `next_hop` (Map of Object) Next-hop IPv4 router address. Map key: an IPv4 address. See the [nested schema](#nested--routes--next_hop).
- `reject` (Object) Emit an ICMP unreachable when matched. See the [nested schema](#nested--routes--reject).

<a id="nested--routes--blackhole"></a>
### Nested schema for `routes.<key>.blackhole`

Optional:

- `distance` (Number) Distance for this route. Value: 1 to 255.
- `tag` (Number) Tag value for this route. Value: 1 to 4294967295.

<a id="nested--routes--interface"></a>
### Nested schema for `routes.<key>.interface.<key>`

Optional:

- `disable` (Boolean) Disable instance.
- `distance` (Number) Distance for this route. Value: 1 to 255.
- `segments` (String) SRv6 segments.
- `vrf` (String) VRF to leak route. Values: `default` or a VRF name.

<a id="nested--routes--next_hop"></a>
### Nested schema for `routes.<key>.next_hop.<key>`

Optional:

- `bfd` (Object) BFD monitoring. See the [nested schema](#nested--routes--next_hop--bfd).
- `disable` (Boolean) Disable instance.
- `distance` (Number) Distance for this route. Value: 1 to 255.
- `interface` (String) Gateway interface name.
- `segments` (String) SRv6 segments.
- `vrf` (String) VRF to leak route. Values: `default` or a VRF name.

<a id="nested--routes--next_hop--bfd"></a>
### Nested schema for `routes.<key>.next_hop.<key>.bfd`

Optional:

- `multi_hop_source_address` (String) Local address for a multihop BFD session.
- `profile` (String) Use settings from BFD profile.

<a id="nested--routes--reject"></a>
### Nested schema for `routes.<key>.reject`

Optional:

- `distance` (Number) Distance for this route. Value: 1 to 255.
- `tag` (Number) Tag value for this route. Value: 1 to 4294967295.

<a id="nested--routes6"></a>
### Nested schema for `routes6.<key>`

Optional:

- `blackhole` (Object) Silently discard pkts when matched. See the [nested schema](#nested--routes6--blackhole).
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `interface` (Map of Object) IPv6 gateway interface name. See the [nested schema](#nested--routes6--interface).
- `next_hop` (Map of Object) IPv6 gateway address. Map key: an IPv6 address. See the [nested schema](#nested--routes6--next_hop).
- `reject` (Object) Emit an ICMP unreachable when matched. See the [nested schema](#nested--routes6--reject).

<a id="nested--routes6--blackhole"></a>
### Nested schema for `routes6.<key>.blackhole`

Optional:

- `distance` (Number) Distance for this route. Value: 1 to 255.
- `tag` (Number) Tag value for this route. Value: 1 to 4294967295.

<a id="nested--routes6--interface"></a>
### Nested schema for `routes6.<key>.interface.<key>`

Optional:

- `disable` (Boolean) Disable instance.
- `distance` (Number) Distance for this route. Value: 1 to 255.
- `segments` (String) SRv6 segments.
- `vrf` (String) VRF to leak route. Values: `default` or a VRF name.

<a id="nested--routes6--next_hop"></a>
### Nested schema for `routes6.<key>.next_hop.<key>`

Optional:

- `bfd` (Object) BFD monitoring. See the [nested schema](#nested--routes6--next_hop--bfd).
- `disable` (Boolean) Disable instance.
- `distance` (Number) Distance for this route. Value: 1 to 255.
- `interface` (String) Gateway interface name.
- `segments` (String) SRv6 segments.
- `vrf` (String) VRF to leak route. Values: `default` or a VRF name.

<a id="nested--routes6--next_hop--bfd"></a>
### Nested schema for `routes6.<key>.next_hop.<key>.bfd`

Optional:

- `multi_hop_source_address` (String) Local address for a multihop BFD session.
- `profile` (String) Use settings from BFD profile.

<a id="nested--routes6--reject"></a>
### Nested schema for `routes6.<key>.reject`

Optional:

- `distance` (Number) Distance for this route. Value: 1 to 255.
- `tag` (Number) Tag value for this route. Value: 1 to 4294967295.

## Import

The ID is the value of `table`.

```bash
tofu import vyos_static_table.isp2 '100'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_static_table.isp2
  id = "100"
}
```

## Related documents

- [`vyos_policy_route`](vyos_policy_route.md)
- [`vyos_policy_local_route`](vyos_policy_local_route.md)
- [Guide: Two internet providers](../guides/two-providers.md)
