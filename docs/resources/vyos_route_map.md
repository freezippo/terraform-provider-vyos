# vyos_route_map

<!-- cmd/gen makes this file. Do not change it. -->

IP route-map.

VyOS path: `policy route-map {name}`

## Import

```bash
tofu import vyos_route_map.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | IP route-map. A change replaces the resource. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `rule` | map of objects | Rule for this route-map. Key rule: the range 1 to 65535. See the section below. |

### `rule.<key>`

| Attribute | Type | Description |
|---|---|---|
| `action` | string, required | Action to take on entries matching this rule. Rule: the pattern ^(?:(permit\|deny))$. |
| `call` | string | Call another route-map on match. |
| `continue` | string | Jump to a different rule in this route-map on a match. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `match_as_path` | string | BGP as-path-list to match. |
| `match_community_community_list` | string | BGP community-list to match. |
| `match_community_exact_match` | bool | Community-list to exactly match. |
| `match_evpn_default_route` | bool | Default EVPN type-5 route. |
| `match_evpn_rd` | string | Route Distinguisher. |
| `match_evpn_route_type` | string | Match route-type. Rule: the pattern ^(?:(macip\|multicast\|prefix))$. |
| `match_evpn_vni` | number | Virtual Network Identifier. Rule: the range 0 to 16777214. |
| `match_extcommunity` | string | BGP extended community to match. |
| `match_interface` | string | Interface to use. |
| `match_ip_address_access_list` | string | IP access-list to match. |
| `match_ip_address_prefix_len` | number | IP prefix-length to match (can be used for kernel routes only). Rule: the range 0 to 32. |
| `match_ip_address_prefix_list` | string | IP prefix-list to match. |
| `match_ip_nexthop_access_list` | string | IP access-list to match. |
| `match_ip_nexthop_address` | string | IP address to match. Rule: the VyOS format ipv4-address. |
| `match_ip_nexthop_prefix_len` | number | IP prefix-length to match. Rule: the range 0 to 32. |
| `match_ip_nexthop_prefix_list` | string | IP prefix-list to match. |
| `match_ip_nexthop_type` | string | Match type. Rule: the pattern ^(?:(blackhole))$. |
| `match_ip_route_source_access_list` | string | IP access-list to match. |
| `match_ip_route_source_prefix_list` | string | IP prefix-list to match. |
| `match_ipv6_address_access_list` | string | IPv6 access-list to match. |
| `match_ipv6_address_prefix_len` | number | IPv6 prefix-length to match (can be used for kernel routes only). Rule: the range 0 to 128. |
| `match_ipv6_address_prefix_list` | string | IPv6 prefix-list to match. |
| `match_ipv6_nexthop_access_list` | string | IPv6 access-list to match. |
| `match_ipv6_nexthop_address` | string | IPv6 address of next-hop. Rule: the VyOS format ipv6-address. |
| `match_ipv6_nexthop_prefix_list` | string | IPv6 prefix-list to match. |
| `match_ipv6_nexthop_type` | string | Match type. Rule: the pattern ^(?:(blackhole))$. |
| `match_large_community_large_community_list` | string | BGP large-community-list to match. |
| `match_local_preference` | number | Local Preference. Rule: the range 0 to 4294967295. |
| `match_metric` | number | Metric of route to match. Rule: the range 1 to 65535. |
| `match_origin` | string | BGP origin code to match. Rule: the pattern ^(?:(egp\|igp\|incomplete))$. |
| `match_peer` | string | Peer address to match. Rule: the VyOS format ip-address. |
| `match_protocol` | string | Match protocol via which the route was learnt. Rule: the pattern ^(?:(babel\|bgp\|connected\|isis\|kernel\|ospf\|ospfv3\|rip\|ripng\|static\|table\|vnc))$. |
| `match_rpki` | string | Match RPKI validation result. Rule: the pattern ^(?:(invalid\|notfound\|valid))$. |
| `match_rpki_extcommunity` | string |  |
| `match_source_vrf` | string |  |
| `match_tag` | number | Route tag value. Rule: the range 1 to 65535. |
| `on_match_goto` | number | Rule number to goto on match. Rule: the range 1 to 65535. |
| `on_match_next` | bool | Next sequence number to goto on match. |
| `set_aggregator_as` | number | AS number of an aggregation. Rule: the range 1 to 4294967295. |
| `set_aggregator_ip` | string | IP address of an aggregation. Rule: the VyOS format ipv4-address. |
| `set_as_path_exclude` | string | Remove/exclude from the as-path attribute. |
| `set_as_path_prepend` | string | Prepend to the as-path. |
| `set_as_path_prepend_last_as` | number | Use the last AS-number in the as-path. Rule: the range 1 to 10. |
| `set_atomic_aggregate` | bool | BGP atomic aggregate attribute. |
| `set_community_add` | set of string | Add communities to a prefix. |
| `set_community_delete` | string | Remove communities defined in a list from a prefix. |
| `set_community_none` | bool | Completely remove communities attribute from a prefix. |
| `set_community_replace` | set of string | Set communities for a prefix. |
| `set_distance` | number | Locally significant administrative distance. Rule: the range 0 to 255. |
| `set_evpn_gateway_ipv4` | string | Set gateway IPv4 address. Rule: the VyOS format ipv4-address. |
| `set_evpn_gateway_ipv6` | string | Set gateway IPv6 address. Rule: the VyOS format ipv6-address. |
| `set_extcommunity_bandwidth` | string | Bandwidth value in Mbps. Rule: the pattern ^(?:(cumulative\|num-multipaths))$ or the range 1 to 25600. |
| `set_extcommunity_bandwidth_non_transitive` | bool | The link bandwidth extended community is encoded as non-transitive. |
| `set_extcommunity_none` | bool | Completely remove communities attribute from a prefix. |
| `set_extcommunity_rt` | set of string | Set route target value. |
| `set_extcommunity_soo` | set of string | Set Site of Origin value. |
| `set_ip_next_hop` | string | Nexthop IP address. Rule: the pattern ^(?:(unchanged\|peer-address))$ or the VyOS format ipv4-address. |
| `set_ipv6_next_hop_global` | string | Nexthop IPv6 global address. Rule: the VyOS format ipv6-address. |
| `set_ipv6_next_hop_local` | string | Nexthop IPv6 local address. Rule: the VyOS format ipv6-address. |
| `set_ipv6_next_hop_peer_address` | bool | Use peer address (for BGP only). |
| `set_ipv6_next_hop_prefer_global` | bool | Prefer global address as the nexthop. |
| `set_l3vpn_nexthop_encapsulation_gre` | bool | Accept L3VPN traffic over GRE encapsulation. |
| `set_large_community_add` | set of string | Add large communities to a prefix ;. |
| `set_large_community_delete` | string | Remove communities defined in a list from a prefix. |
| `set_large_community_none` | bool | Completely remove communities attribute from a prefix. |
| `set_large_community_replace` | set of string | Set large communities for a prefix. |
| `set_local_preference` | number | BGP local preference attribute. Rule: the range 0 to 4294967295. |
| `set_metric` | string | Destination routing protocol metric. |
| `set_metric_type` | string | Open Shortest Path First (OSPF) external metric-type. Rule: the pattern ^(?:(type-1\|type-2))$. |
| `set_origin` | string | Border Gateway Protocl (BGP) origin code. Rule: the pattern ^(?:(igp\|egp\|incomplete))$. |
| `set_originator_id` | string | BGP originator ID attribute. Rule: the VyOS format ipv4-address. |
| `set_src` | string | Source address for route. Rule: the VyOS format ip-address. |
| `set_table` | number | Set prefixes to table. Rule: the range 1 to 4294967295. |
| `set_tag` | number | Route tag value. Rule: the range 1 to 65535. |
| `set_weight` | number | BGP weight attribute. Rule: the range 0 to 4294967295. |
