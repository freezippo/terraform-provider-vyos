---
page_title: "vyos_wan_load_balancing Resource"
subcategory: "Load balancing"
description: |-
  Distributes the connections of the LAN to two or more internet providers.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_wan_load_balancing

Distributes the connections of the LAN to two or more internet providers. A health check removes a provider that has a fault.

VyOS path: `load-balancing wan`

> **Warning:** Write a rule with `exclude = true` for the traffic to your internal networks and to the router. If you do not, VyOS sends this traffic to the providers.

## Example Usage

```hcl
# Use the two providers at the same time, 2 to 1.
resource "vyos_wan_load_balancing" "main" {
  interface_health = {
    eth0 = {
      nexthop       = "203.0.113.1"
      failure_count = 3
      tests         = { 10 = { type = "ping", target = "192.0.2.1" } }
    }
    eth2 = {
      nexthop       = "198.51.100.1"
      failure_count = 3
      tests         = { 10 = { type = "ping", target = "192.0.2.2" } }
    }
  }

  rules = {
    # Traffic between the internal networks does not use the load balancer.
    10 = { inbound_interface = "eth1", destination_address = "10.0.0.0/8", exclude = true }
    20 = {
      inbound_interface = "eth1"
      interfaces        = { eth0 = { weight = 2 }, eth2 = { weight = 1 } }
    }
  }
}
```

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- The interfaces and the firewall groups

## Notes

- A router has only one resource of this type.
- This resource contains all health checks and rules, because VyOS examines them together.
- VyOS adds source NAT for the connections itself, unless you set `disable_source_nat = true`.

## Schema

### Required

- `interface_health` (Map of Object) Interface name. See the [nested schema](#nested--interface_health).

### Optional

- `disable_source_nat` (Boolean) Disable source NAT rules from being configured for WAN load balancing.
- `enable_local_traffic` (Boolean) Enable WAN load balancing for locally sourced traffic.
- `flush_connections` (Boolean) Flush connection tracking tables on connection state change.
- `hook` (String) Script to be executed on interface status change.
- `rules` (Map of Object) Rule number (1-9999). Map key: 1 to 9999. See the [nested schema](#nested--rules).
- `sticky_connections_inbound` (Boolean) Enable sticky incoming WAN connections.

<a id="nested--interface_health"></a>
### Nested schema for `interface_health.<key>`

Required:

- `nexthop` (String) Outbound interface nexthop address. Can be 'DHCP or IPv4 address' [REQUIRED]. Values: `dhcp` or an IPv4 address.

Optional:

- `failure_count` (Number) Failure count. Value: 1 to 10. VyOS default: `1`.
- `success_count` (Number) Success count. Value: 1 to 10. VyOS default: `1`.
- `tests` (Map of Object) Rule number. Map key: 0 to 4294967295. See the [nested schema](#nested--interface_health--tests).

<a id="nested--interface_health--tests"></a>
### Nested schema for `interface_health.<key>.tests.<key>`

Optional:

- `resp_time` (Number) Ping response time (seconds). Value: 1 to 30. VyOS default: `5`.
- `target` (String) Health target address. Value: an IPv4 address.
- `test_script` (String) Path to user-defined script.
- `ttl_limit` (Number) TTL limit (hop count). Value: 1 to 254. VyOS default: `1`.
- `type` (String) WLB test type. Values: `ping`, `ttl` or `user-defined`. VyOS default: `ping`.

<a id="nested--rules"></a>
### Nested schema for `rules.<key>`

Optional:

- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `destination_address` (String) IP address, subnet, or range.
- `destination_group_address_group` (String) Group of addresses.
- `destination_group_domain_group` (String) Group of domains.
- `destination_group_network_group` (String) Group of networks.
- `destination_group_port_group` (String) Group of ports.
- `destination_port` (String) Port number.
- `exclude` (Boolean) Exclude packets matching this rule from WAN load balance.
- `failover` (Boolean) Enable failover for packets matching this rule from WAN load balance.
- `inbound_interface` (String) Inbound interface name (e.g., "eth0") [REQUIRED].
- `interfaces` (Map of Object) Interface name [REQUIRED]. See the [nested schema](#nested--rules--interfaces).
- `limit` (Object) Enable packet limit for this rule. See the [nested schema](#nested--rules--limit).
- `per_packet_balancing` (Boolean) Option to match traffic per-packet instead of the default, per-flow.
- `protocol` (String) Protocol to match (protocol name, number, or "all"). VyOS default: `all`.
- `source_address` (String) IP address, subnet, or range.
- `source_group_address_group` (String) Group of addresses.
- `source_group_domain_group` (String) Group of domains.
- `source_group_network_group` (String) Group of networks.
- `source_group_port_group` (String) Group of ports.
- `source_port` (String) Port number.

<a id="nested--rules--interfaces"></a>
### Nested schema for `rules.<key>.interfaces.<key>`

Optional:

- `weight` (Number) Load-balance weight. Value: 1 to 255. VyOS default: `1`.

<a id="nested--rules--limit"></a>
### Nested schema for `rules.<key>.limit`

Optional:

- `burst` (Number) Burst limit for matching packets. Value: 0 to 4294967295. VyOS default: `5`.
- `period` (String) Time window for rate calculation. Values: `hour`, `minute` or `second`. VyOS default: `second`.
- `rate` (Number) Number of packets used for rate limit. Value: 0 to 4294967295. VyOS default: `5`.
- `threshold` (String) Threshold behavior for limit. Values: `above` or `below`. VyOS default: `below`.

## Import

The ID is always `load-balancing wan`.

```bash
tofu import vyos_wan_load_balancing.main 'load-balancing wan'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_wan_load_balancing.main
  id = "load-balancing wan"
}
```

## Related documents

- [`vyos_failover_route`](vyos_failover_route.md)
- [`vyos_policy_route`](vyos_policy_route.md)
- [Guide: Two internet providers](../guides/two-providers.md)
