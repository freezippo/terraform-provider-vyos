# vyos_mpls

<!-- cmd/gen makes this file. Do not change it. -->

Multiprotocol Label Switching (MPLS).

VyOS path: `protocols mpls`

## Import

```bash
tofu import vyos_mpls.example 'protocols mpls'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `interfaces` | set of string | Interface to use. |
| `ldp_allocation_ipv4_access_list` | number | Access-list number. Rule: the range 1 to 2699. |
| `ldp_allocation_ipv6_access_list6` | number | Access-list6 number. Rule: the range 1 to 2699. |
| `ldp_discovery_hello_ipv4_holdtime` | number | Hello IPv4 hold time. Rule: the range 1 to 65535. |
| `ldp_discovery_hello_ipv4_interval` | number | Hello IPv4 interval. Rule: the range 1 to 65535. |
| `ldp_discovery_hello_ipv6_holdtime` | number | Hello IPv6 hold time. Rule: the range 1 to 65535. |
| `ldp_discovery_hello_ipv6_interval` | number | Hello IPv6 interval. Rule: the range 1 to 65535. |
| `ldp_discovery_session_ipv4_holdtime` | number | Session IPv4 hold time. Rule: the range 15 to 65535. |
| `ldp_discovery_session_ipv6_holdtime` | number | Session IPv6 hold time. Rule: the range 15 to 65535. |
| `ldp_discovery_transport_ipv4_address` | string | Transport IPv4 address. Rule: the VyOS format ipv4-address. |
| `ldp_discovery_transport_ipv6_address` | string | Transport IPv6 address. Rule: the VyOS format ipv6-address. |
| `ldp_export_ipv4_explicit_null` | bool | Explicit-Null Label. |
| `ldp_export_ipv4_export_filter_filter_access_list` | number | Access-list number to apply FEC filtering. Rule: the range 1 to 2699. |
| `ldp_export_ipv4_export_filter_neighbor_access_list` | number | Access-list number for IPv4 neighbor selection to apply filtering. Rule: the range 1 to 2699. |
| `ldp_export_ipv6_explicit_null` | bool | Explicit-Null Label. |
| `ldp_export_ipv6_export_filter_filter_access_list6` | number | Access-list6 number to apply FEC filtering. Rule: the range 1 to 2699. |
| `ldp_export_ipv6_export_filter_neighbor_access_list6` | number | Access-list6 number for IPv6 neighbor selection to apply filtering. Rule: the range 1 to 2699. |
| `ldp_import_ipv4_import_filter_filter_access_list` | number | Access-list number to apply FEC filtering. Rule: the range 1 to 2699. |
| `ldp_import_ipv4_import_filter_neighbor_access_list` | number | Access-list number for IPv4 neighbor selection to apply filtering. Rule: the range 1 to 2699. |
| `ldp_import_ipv6_import_filter_filter_access_list6` | number | Access-list6 number to apply FEC filtering. Rule: the range 1 to 2699. |
| `ldp_import_ipv6_import_filter_neighbor_access_list6` | number | Access-list6 number for IPv6 neighbor selection to apply filtering. Rule: the range 1 to 2699. |
| `ldp_interfaces` | map of objects | Interface to use. See the section below. |
| `ldp_neighbor` | map of objects | LDP neighbor parameters. Key rule: the VyOS format ipv4-address. See the section below. |
| `ldp_parameters_cisco_interop_tlv` | bool | Enable Cisco non-compliant format capability TLV. |
| `ldp_parameters_ordered_control` | bool | Enable LDP ordered label distribution control mode. |
| `ldp_parameters_transport_prefer_ipv4` | bool | Prefer IPv4 for TCP peer transport connection. |
| `ldp_router_id` | string | Override default router identifier. Rule: the VyOS format ipv4-address. |
| `ldp_targeted_neighbor_ipv4_addresses` | set of string | Neighbor/session address. Rule: the VyOS format ipv4-address. |
| `ldp_targeted_neighbor_ipv4_enable` | bool | Accept and respond to targeted hellos. |
| `ldp_targeted_neighbor_ipv4_hello_holdtime` | number | Hello hold time. Rule: the range 1 to 65535. |
| `ldp_targeted_neighbor_ipv4_hello_interval` | number | Hello interval. Rule: the range 1 to 65535. |
| `ldp_targeted_neighbor_ipv6_addresses` | set of string | Neighbor/session address. Rule: the VyOS format ipv6-address. |
| `ldp_targeted_neighbor_ipv6_enable` | bool | Accept and respond to targeted hellos. |
| `ldp_targeted_neighbor_ipv6_hello_holdtime` | number | Hello hold time. Rule: the range 1 to 65535. |
| `ldp_targeted_neighbor_ipv6_hello_interval` | number | Hello interval. Rule: the range 1 to 65535. |
| `parameters_maximum_ttl` | number | Maximum TTL for MPLS packets. Rule: the range 1 to 255. |
| `parameters_no_propagate_ttl` | bool | Disable copy of IP TTL to MPLS TTL. |

### `ldp_interfaces.<key>`

| Attribute | Type | Description |
|---|---|---|
| `disable_establish_hello` | bool | Disable response to hello packet with an additional hello LDP packet. |

### `ldp_neighbor.<key>`

| Attribute | Type | Description |
|---|---|---|
| `password` | string, sensitive | Neighbor password. |
| `session_holdtime` | number | Session IPv4 hold time. Rule: the range 15 to 65535. |
| `ttl_security` | string | Neighbor TTL security. |
