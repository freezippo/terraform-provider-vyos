---
page_title: "vyos_route_map Resource"
subcategory: "Routing policy"
description: |-
  Configures a route map.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_route_map

Configures a route map. It accepts, rejects or changes routes, for example between BGP and the routing table.

VyOS path: `policy route-map {name}`

## Example Usage

```hcl
resource "vyos_prefix_list" "own" {
  name = "OWN"
  rule = { 10 = { action = "permit", prefix = "203.0.113.0/24" } }
}

resource "vyos_route_map" "backup" {
  name        = "BACKUP-OUT"
  description = "Make the path through this provider longer"
  rule = {
    10 = {
      action                       = "permit"
      match_ip_address_prefix_list = vyos_prefix_list.own.name
      set_as_path_prepend          = "65000 65000 65000"
      set_community_add            = ["65001:80"]
    }
    100 = { action = "deny" }
  }
}
```

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- The lists that `match_*` refers to

## Notes

- All `match_*` conditions of a rule must agree. A rule without a condition matches all routes.
- A route that matches no rule is denied. End the map with a rule `permit` if you do not want this.
- To change the name while a different resource uses it, set `lifecycle { create_before_destroy = true }`. OpenTofu then makes the new object first. Set it also before you remove the object together with the reference.

## Schema

### Required

- `name` (String) IP route-map. A change replaces the resource. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

### Optional

- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `rule` (Map of Object) Rule for this route-map. Map key: 1 to 65535. See the [nested schema](#nested--rule).

<a id="nested--rule"></a>
### Nested schema for `rule.<key>`

Required:

- `action` (String) Action to take on entries matching this rule. Values: `permit` or `deny`.

Optional:

- `call` (String) Call another route-map on match.
- `continue` (String) Jump to a different rule in this route-map on a match.
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `match_as_path` (String) BGP as-path-list to match.
- `match_community_community_list` (String) BGP community-list to match.
- `match_community_exact_match` (Boolean) Community-list to exactly match.
- `match_evpn_default_route` (Boolean) Default EVPN type-5 route.
- `match_evpn_rd` (String) Route Distinguisher.
- `match_evpn_route_type` (String) Match route-type. Values: `macip`, `multicast` or `prefix`.
- `match_evpn_vni` (Number) Virtual Network Identifier. Value: 0 to 16777214.
- `match_extcommunity` (String) BGP extended community to match.
- `match_interface` (String) Interface to use.
- `match_ip_address_access_list` (String) IP access-list to match.
- `match_ip_address_prefix_len` (Number) IP prefix-length to match (can be used for kernel routes only). Value: 0 to 32.
- `match_ip_address_prefix_list` (String) IP prefix-list to match.
- `match_ip_nexthop_access_list` (String) IP access-list to match.
- `match_ip_nexthop_address` (String) IP address to match. Value: an IPv4 address.
- `match_ip_nexthop_prefix_len` (Number) IP prefix-length to match. Value: 0 to 32.
- `match_ip_nexthop_prefix_list` (String) IP prefix-list to match.
- `match_ip_nexthop_type` (String) Match type. Value: `blackhole`.
- `match_ip_route_source_access_list` (String) IP access-list to match.
- `match_ip_route_source_prefix_list` (String) IP prefix-list to match.
- `match_ipv6_address_access_list` (String) IPv6 access-list to match.
- `match_ipv6_address_prefix_len` (Number) IPv6 prefix-length to match (can be used for kernel routes only). Value: 0 to 128.
- `match_ipv6_address_prefix_list` (String) IPv6 prefix-list to match.
- `match_ipv6_nexthop_access_list` (String) IPv6 access-list to match.
- `match_ipv6_nexthop_address` (String) IPv6 address of next-hop. Value: an IPv6 address.
- `match_ipv6_nexthop_prefix_list` (String) IPv6 prefix-list to match.
- `match_ipv6_nexthop_type` (String) Match type. Value: `blackhole`.
- `match_large_community_large_community_list` (String) BGP large-community-list to match.
- `match_local_preference` (Number) Local Preference. Value: 0 to 4294967295.
- `match_metric` (Number) Metric of route to match. Value: 1 to 65535.
- `match_origin` (String) BGP origin code to match. Values: `egp`, `igp` or `incomplete`.
- `match_peer` (String) Peer address to match. Value: an IP address.
- `match_protocol` (String) Match protocol via which the route was learnt. Values: `babel`, `bgp`, `connected`, `isis`, `kernel`, `ospf`, `ospfv3`, `rip`, `ripng`, `static`, `table` or `vnc`.
- `match_rpki` (String) Match RPKI validation result. Values: `invalid`, `notfound` or `valid`.
- `match_rpki_extcommunity` (String) Match the RPKI state in the extended community.
- `match_source_vrf` (String) Match the source VRF.
- `match_tag` (Number) Route tag value. Value: 1 to 65535.
- `on_match_goto` (Number) Rule number to goto on match. Value: 1 to 65535.
- `on_match_next` (Boolean) Next sequence number to goto on match.
- `set_aggregator_as` (Number) AS number of an aggregation. Value: 1 to 4294967295.
- `set_aggregator_ip` (String) IP address of an aggregation. Value: an IPv4 address.
- `set_as_path_exclude` (String) Remove/exclude from the as-path attribute.
- `set_as_path_prepend` (String) Prepend to the as-path.
- `set_as_path_prepend_last_as` (Number) Use the last AS-number in the as-path. Value: 1 to 10.
- `set_atomic_aggregate` (Boolean) BGP atomic aggregate attribute.
- `set_community_add` (Set of String) Add communities to a prefix.
- `set_community_delete` (String) Remove communities defined in a list from a prefix.
- `set_community_none` (Boolean) Completely remove communities attribute from a prefix.
- `set_community_replace` (Set of String) Set communities for a prefix.
- `set_distance` (Number) Locally significant administrative distance. Value: 0 to 255.
- `set_evpn_gateway_ipv4` (String) Set gateway IPv4 address. Value: an IPv4 address.
- `set_evpn_gateway_ipv6` (String) Set gateway IPv6 address. Value: an IPv6 address.
- `set_extcommunity_bandwidth` (String) Bandwidth value in Mbps. Values: `cumulative`, `num-multipaths` or 1 to 25600.
- `set_extcommunity_bandwidth_non_transitive` (Boolean) The link bandwidth extended community is encoded as non-transitive.
- `set_extcommunity_none` (Boolean) Completely remove communities attribute from a prefix.
- `set_extcommunity_rt` (Set of String) Set route target value.
- `set_extcommunity_soo` (Set of String) Set Site of Origin value.
- `set_ip_next_hop` (String) Nexthop IP address. Values: `unchanged`, `peer-address` or an IPv4 address.
- `set_ipv6_next_hop_global` (String) Nexthop IPv6 global address. Value: an IPv6 address.
- `set_ipv6_next_hop_local` (String) Nexthop IPv6 local address. Value: an IPv6 address.
- `set_ipv6_next_hop_peer_address` (Boolean) Use peer address (for BGP only).
- `set_ipv6_next_hop_prefer_global` (Boolean) Prefer global address as the nexthop.
- `set_l3vpn_nexthop_encapsulation_gre` (Boolean) Accept L3VPN traffic over GRE encapsulation.
- `set_large_community_add` (Set of String) Add large communities to a prefix ;.
- `set_large_community_delete` (String) Remove communities defined in a list from a prefix.
- `set_large_community_none` (Boolean) Completely remove communities attribute from a prefix.
- `set_large_community_replace` (Set of String) Set large communities for a prefix.
- `set_local_preference` (Number) BGP local preference attribute. Value: 0 to 4294967295.
- `set_metric` (String) Destination routing protocol metric.
- `set_metric_type` (String) Open Shortest Path First (OSPF) external metric-type. Values: `type-1` or `type-2`.
- `set_origin` (String) Border Gateway Protocl (BGP) origin code. Values: `igp`, `egp` or `incomplete`.
- `set_originator_id` (String) BGP originator ID attribute. Value: an IPv4 address.
- `set_src` (String) Source address for route. Value: an IP address.
- `set_table` (Number) Set prefixes to table. Value: 1 to 4294967295.
- `set_tag` (Number) Route tag value. Value: 1 to 65535.
- `set_weight` (Number) BGP weight attribute. Value: 0 to 4294967295.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_route_map.backup 'BACKUP-OUT'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_route_map.backup
  id = "BACKUP-OUT"
}
```

## Related documents

- [`vyos_prefix_list`](vyos_prefix_list.md)
- [`vyos_as_path_list`](vyos_as_path_list.md)
- [`vyos_community_list`](vyos_community_list.md)
- [`vyos_bgp_neighbor`](vyos_bgp_neighbor.md)
- [Guide: BGP with two providers](../guides/bgp-edge.md)
