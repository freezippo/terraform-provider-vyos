---
page_title: "vyos_failover_route Resource"
subcategory: "Static routing"
description: |-
  Configures a route with gateways that VyOS examines at regular intervals.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_failover_route

Configures a route with gateways that VyOS examines at regular intervals. If the target does not reply, VyOS removes the gateway from the routing table.

VyOS path: `protocols failover route {prefix}`

> **Warning:** The default metric is 1. A route to `0.0.0.0/0` thus has priority over other default routes, and can change the path of the management traffic.

## Example Usage

```hcl
# VyOS examines the two gateways. It removes a gateway from the routing table if the target does not reply.
resource "vyos_failover_route" "default" {
  prefix = "0.0.0.0/0"
  next_hops = {
    "203.0.113.1" = {
      interface     = "eth0"
      metric        = 10
      check_type    = "icmp"
      check_targets = { "192.0.2.1" = {} }
      check_timeout = 5
    }
    "198.51.100.1" = {
      interface     = "eth2"
      metric        = 20
      check_type    = "icmp"
      check_targets = { "192.0.2.2" = {} }
    }
  }
}
```

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- The interfaces of the gateways

## Notes

- The destroy operation also removes `protocols failover`, if it has no other content.
- Use a target behind the gateway, not the gateway itself. The check then also finds a fault in the network of the provider.

## Schema

### Required

- `prefix` (String) Failover IPv4 route. A change replaces the resource. Value: an IPv4 network, for example `192.0.2.0/24`.

### Optional

- `dhcp_interfaces` (Map of Object) DHCP interface that supplies the next-hop address. See the [nested schema](#nested--dhcp_interfaces).
- `next_hops` (Map of Object) Next-hop IPv4 router address. Map key: an IPv4 address. See the [nested schema](#nested--next_hops).

<a id="nested--dhcp_interfaces"></a>
### Nested schema for `dhcp_interfaces.<key>`

Required:

- `check_targets` (Map of Object) Address that VyOS examines. See the [nested schema](#nested--dhcp_interfaces--check_targets).

Optional:

- `check_policy` (String) Policy for check targets. VyOS default: `any-available`.
- `check_port` (Number) Port number used by connection.
- `check_timeout` (Number) Timeout between checks. VyOS default: `10`.
- `check_type` (String) Check type. VyOS default: `icmp`.
- `interface` (String) Interface.
- `metric` (Number) Route metric for this gateway. VyOS default: `1`.
- `onlink` (Boolean) The next hop is directly connected to the interface, even if it does not match interface prefix.

<a id="nested--dhcp_interfaces--check_targets"></a>
### Nested schema for `dhcp_interfaces.<key>.check_targets.<key>`

Optional:

- `interface` (String) Interface.
- `vrf` (String) VRF instance name.

<a id="nested--next_hops"></a>
### Nested schema for `next_hops.<key>`

Required:

- `check_targets` (Map of Object) Check target address. Map key: an IPv4 address. See the [nested schema](#nested--next_hops--check_targets).
- `interface` (String) Gateway interface name.

Optional:

- `check_policy` (String) Policy for check targets. Values: `all-available` or `any-available`. VyOS default: `any-available`.
- `check_port` (Number) Port number used by connection. Value: 1 to 65535.
- `check_timeout` (Number) Timeout between checks. Value: 1 to 255. VyOS default: `10`.
- `check_type` (String) Check type. Values: `arp`, `icmp` or `tcp`. VyOS default: `icmp`.
- `metric` (Number) Route metric for this gateway. Value: 1 to 255. VyOS default: `1`.
- `onlink` (Boolean) The next hop is directly connected to the interface, even if it does not match interface prefix.

<a id="nested--next_hops--check_targets"></a>
### Nested schema for `next_hops.<key>.check_targets.<key>`

Optional:

- `interface` (String) Interface.
- `vrf` (String) VRF instance name.

## Import

The ID is the value of `prefix`.

```bash
tofu import vyos_failover_route.default '0.0.0.0/0'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_failover_route.default
  id = "0.0.0.0/0"
}
```

## Related documents

- [`vyos_static_route`](vyos_static_route.md)
- [`vyos_wan_load_balancing`](vyos_wan_load_balancing.md)
- [Guide: Two internet providers](../guides/two-providers.md)
