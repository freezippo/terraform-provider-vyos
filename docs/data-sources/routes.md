---
page_title: "vyos_routes Data Source"
subcategory: "Static routing"
description: |-
  Reads the routing table of the router.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_routes (Data Source)

Reads the routing table of the router.

## Example Usage

```hcl
data "vyos_routes" "site_b" {
  prefix = "10.2.0.0/16"
}

locals {
  best = one([for r in data.vyos_routes.site_b.routes : r if r.selected])
}

check "route" {
  assert {
    condition     = try(local.best.protocol, "") == "bgp" && length([for n in try(local.best.next_hops, []) : n if n.active]) >= 1
    error_message = "The router has no BGP route to site B."
  }
}
```

## Notes

- Always set `prefix` if you need one network. The state then contains only this network.
- `prefix` must be the network in the table. The data source does not search for the best route to an address.
- VyOS always sends the full table to the provider. A router with a full internet table can give more than the limit of 64 MiB, and the data source then gives an error. Use `vyos_show` with the path `["ip", "route", "10.0.0.0/16"]` there.

## Schema

### Optional

- `family` (String) Address family: ipv4 or ipv6. Default: the family of prefix, or ipv4.
- `prefix` (String) Give only the routes to exactly this network, for example 10.0.0.0/16.
- `vrf` (String) Name of the VRF. Without this attribute, the data source reads the default VRF.

### Read-Only

- `routes` (List of Object) Routes in the sequence of the prefixes. One prefix can have many routes, for example from BGP and a static route. The router uses the route with selected = true. See the [nested schema](#nested--routes).

<a id="nested--routes"></a>
### Nested schema for `routes`

Read-Only:

- `distance` (Number) Administrative distance.
- `installed` (Boolean) The kernel uses the route.
- `metric` (Number) Metric.
- `next_hops` (List of Object) Next hops. A route with ECMP has more than one. See the [nested schema](#nested--routes--next_hops).
- `prefix` (String) Network.
- `protocol` (String) Source of the route, for example connected, static, bgp or ospf.
- `selected` (Boolean) The route is the best route to the network.

<a id="nested--routes--next_hops"></a>
### Nested schema for `routes.next_hops`

Read-Only:

- `active` (Boolean) The next hop is available.
- `address` (String) Address of the next hop. Null for a route through an interface.
- `blackhole` (Boolean) The router drops the traffic.
- `interface` (String) Interface of the next hop.

## Related documents

- [`vyos_static_route`](../resources/static_route.md)
- [`vyos_static_route6`](../resources/static_route6.md)
- [Guide: Solve problems with data sources](../guides/data-source-recipes.md)
