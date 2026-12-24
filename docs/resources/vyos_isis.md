---
page_title: "vyos_isis Resource"
subcategory: "Dynamic routing"
description: |-
  Configures the IS-IS routing protocol with its interfaces.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_isis

Configures the IS-IS routing protocol with its interfaces.

VyOS path: `protocols isis`

## Example Usage

```hcl
resource "vyos_isis" "core" {
  net   = "49.0001.0102.5525.5001.00"
  level = "level-2"

  interfaces = {
    dum0 = { passive = true }
    eth2 = { network_point_to_point = true, metric = 10, bfd = {} }
  }

  redistribute_ipv4_static_level_2 = { metric = 20 }
}
```

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- The interfaces

## Notes

- A router has only one resource of this type.
- `net` contains the area, the system ID and the selector `00`. The system ID must be different on each router.

## Schema

### Required

- `interfaces` (Map of Object) Interface params. See the [nested schema](#nested--interfaces).
- `net` (String) A Network Entity Title for this process (ISO only). Value: a NET address, for example `49.0001.1921.6800.1001.00`.

### Optional

- `advertise_high_metrics` (Boolean) Advertise high metric value on all interfaces.
- `advertise_passive_only` (Boolean) Advertise prefixes of passive interfaces only.
- `area_password_md5` (String, Sensitive) MD5 authentication type.
- `area_password_plaintext_password` (String, Sensitive) Plain-text authentication type.
- `default_information_originate_ipv4_level_1` (Object) Distribute default route into level-1. See the [nested schema](#nested--default_information_originate_ipv4_level_1).
- `default_information_originate_ipv4_level_2` (Object) Distribute default route into level-2. See the [nested schema](#nested--default_information_originate_ipv4_level_2).
- `default_information_originate_ipv6_level_1` (Object) Distribute default route into level-1. See the [nested schema](#nested--default_information_originate_ipv6_level_1).
- `default_information_originate_ipv6_level_2` (Object) Distribute default route into level-2. See the [nested schema](#nested--default_information_originate_ipv6_level_2).
- `domain_password_md5` (String, Sensitive) MD5 authentication type.
- `domain_password_plaintext_password` (String, Sensitive) Plain-text authentication type.
- `dynamic_hostname` (Boolean) Dynamic hostname for IS-IS.
- `fast_reroute_lfa_local_load_sharing_disable` (Object) Disable load sharing. See the [nested schema](#nested--fast_reroute_lfa_local_load_sharing_disable).
- `fast_reroute_lfa_local_priority_limit_critical_level_1` (Boolean) Match on IS-IS level-1 routes.
- `fast_reroute_lfa_local_priority_limit_critical_level_2` (Boolean) Match on IS-IS level-2 routes.
- `fast_reroute_lfa_local_priority_limit_high_level_1` (Boolean) Match on IS-IS level-1 routes.
- `fast_reroute_lfa_local_priority_limit_high_level_2` (Boolean) Match on IS-IS level-2 routes.
- `fast_reroute_lfa_local_priority_limit_medium_level_1` (Boolean) Match on IS-IS level-1 routes.
- `fast_reroute_lfa_local_priority_limit_medium_level_2` (Boolean) Match on IS-IS level-2 routes.
- `fast_reroute_lfa_local_tiebreaker_downstream_index` (Map of Object) Set preference order among tiebreakers. Map key: 1 to 255. See the [nested schema](#nested--fast_reroute_lfa_local_tiebreaker_downstream_index).
- `fast_reroute_lfa_local_tiebreaker_lowest_backup_metric_index` (Map of Object) Set preference order among tiebreakers. Map key: 1 to 255. See the [nested schema](#nested--fast_reroute_lfa_local_tiebreaker_lowest_backup_metric_index).
- `fast_reroute_lfa_local_tiebreaker_node_protecting_index` (Map of Object) Set preference order among tiebreakers. Map key: 1 to 255. See the [nested schema](#nested--fast_reroute_lfa_local_tiebreaker_node_protecting_index).
- `fast_reroute_lfa_remote_prefix_list` (Map of Object) Filter PQ node router ID based on prefix list. Map key: a name with letters, digits, `-` and `_`. See the [nested schema](#nested--fast_reroute_lfa_remote_prefix_list).
- `ldp_sync` (Object) Protocol wide LDP-IGP synchronization configuration. See the [nested schema](#nested--ldp_sync).
- `level` (String) IS-IS level number. Values: `level-1`, `level-1-2` or `level-2`.
- `log_adjacency_changes` (Boolean) Log adjacency state changes.
- `lsp_gen_interval` (Number) Minimum interval between regenerating same LSP. Value: 1 to 120. VyOS default: `30`.
- `lsp_mtu` (Number) Configure the maximum size of generated LSPs. Value: 128 to 4352. VyOS default: `1497`.
- `lsp_refresh_interval` (Number) LSP refresh interval. Value: 1 to 65235. VyOS default: `900`.
- `max_lsp_lifetime` (Number) Maximum LSP lifetime. Value: 1 to 65535. VyOS default: `1200`.
- `metric_style` (String) Use old-style (ISO 10589) or new-style packet formats. Values: `narrow`, `transition` or `wide`.
- `purge_originator` (Boolean) Use the RFC 6232 purge-originator.
- `redistribute_ipv4_babel_level_1` (Object) Redistribute into level-1. See the [nested schema](#nested--redistribute_ipv4_babel_level_1).
- `redistribute_ipv4_babel_level_2` (Object) Redistribute into level-2. See the [nested schema](#nested--redistribute_ipv4_babel_level_2).
- `redistribute_ipv4_bgp_level_1` (Object) Redistribute into level-1. See the [nested schema](#nested--redistribute_ipv4_bgp_level_1).
- `redistribute_ipv4_bgp_level_2` (Object) Redistribute into level-2. See the [nested schema](#nested--redistribute_ipv4_bgp_level_2).
- `redistribute_ipv4_connected_level_1` (Object) Redistribute into level-1. See the [nested schema](#nested--redistribute_ipv4_connected_level_1).
- `redistribute_ipv4_connected_level_2` (Object) Redistribute into level-2. See the [nested schema](#nested--redistribute_ipv4_connected_level_2).
- `redistribute_ipv4_kernel_level_1` (Object) Redistribute into level-1. See the [nested schema](#nested--redistribute_ipv4_kernel_level_1).
- `redistribute_ipv4_kernel_level_2` (Object) Redistribute into level-2. See the [nested schema](#nested--redistribute_ipv4_kernel_level_2).
- `redistribute_ipv4_nhrp_level_1` (Object) Redistribute NHRP routes into level 1. See the [nested schema](#nested--redistribute_ipv4_nhrp_level_1).
- `redistribute_ipv4_nhrp_level_2` (Object) Redistribute NHRP routes into level 2. See the [nested schema](#nested--redistribute_ipv4_nhrp_level_2).
- `redistribute_ipv4_ospf_level_1` (Object) Redistribute into level-1. See the [nested schema](#nested--redistribute_ipv4_ospf_level_1).
- `redistribute_ipv4_ospf_level_2` (Object) Redistribute into level-2. See the [nested schema](#nested--redistribute_ipv4_ospf_level_2).
- `redistribute_ipv4_rip_level_1` (Object) Redistribute into level-1. See the [nested schema](#nested--redistribute_ipv4_rip_level_1).
- `redistribute_ipv4_rip_level_2` (Object) Redistribute into level-2. See the [nested schema](#nested--redistribute_ipv4_rip_level_2).
- `redistribute_ipv4_static_level_1` (Object) Redistribute into level-1. See the [nested schema](#nested--redistribute_ipv4_static_level_1).
- `redistribute_ipv4_static_level_2` (Object) Redistribute into level-2. See the [nested schema](#nested--redistribute_ipv4_static_level_2).
- `redistribute_ipv6_babel_level_1` (Object) Redistribute into level-1. See the [nested schema](#nested--redistribute_ipv6_babel_level_1).
- `redistribute_ipv6_babel_level_2` (Object) Redistribute into level-2. See the [nested schema](#nested--redistribute_ipv6_babel_level_2).
- `redistribute_ipv6_bgp_level_1` (Object) Redistribute into level-1. See the [nested schema](#nested--redistribute_ipv6_bgp_level_1).
- `redistribute_ipv6_bgp_level_2` (Object) Redistribute into level-2. See the [nested schema](#nested--redistribute_ipv6_bgp_level_2).
- `redistribute_ipv6_connected_level_1` (Object) Redistribute into level-1. See the [nested schema](#nested--redistribute_ipv6_connected_level_1).
- `redistribute_ipv6_connected_level_2` (Object) Redistribute into level-2. See the [nested schema](#nested--redistribute_ipv6_connected_level_2).
- `redistribute_ipv6_kernel_level_1` (Object) Redistribute into level-1. See the [nested schema](#nested--redistribute_ipv6_kernel_level_1).
- `redistribute_ipv6_kernel_level_2` (Object) Redistribute into level-2. See the [nested schema](#nested--redistribute_ipv6_kernel_level_2).
- `redistribute_ipv6_ospf6_level_1` (Object) Redistribute into level-1. See the [nested schema](#nested--redistribute_ipv6_ospf6_level_1).
- `redistribute_ipv6_ospf6_level_2` (Object) Redistribute into level-2. See the [nested schema](#nested--redistribute_ipv6_ospf6_level_2).
- `redistribute_ipv6_ripng_level_1` (Object) Redistribute into level-1. See the [nested schema](#nested--redistribute_ipv6_ripng_level_1).
- `redistribute_ipv6_ripng_level_2` (Object) Redistribute into level-2. See the [nested schema](#nested--redistribute_ipv6_ripng_level_2).
- `redistribute_ipv6_static_level_1` (Object) Redistribute into level-1. See the [nested schema](#nested--redistribute_ipv6_static_level_1).
- `redistribute_ipv6_static_level_2` (Object) Redistribute into level-2. See the [nested schema](#nested--redistribute_ipv6_static_level_2).
- `segment_routing_global_block_high_label_value` (Number) MPLS label upper bound. Value: 16 to 1048575.
- `segment_routing_global_block_low_label_value` (Number) MPLS label lower bound. Value: 16 to 1048575.
- `segment_routing_local_block_high_label_value` (Number) MPLS label upper bound. Value: 16 to 1048575.
- `segment_routing_local_block_low_label_value` (Number) MPLS label lower bound. Value: 16 to 1048575.
- `segment_routing_maximum_label_depth` (Number) Maximum MPLS labels allowed for this router. Value: 1 to 16.
- `segment_routing_prefix` (Map of Object) Static IPv4/IPv6 prefix segment/label mapping. Map key: an IPv4 network, for example `192.0.2.0/24` or an IPv6 network, for example `2001:db8::/32`. See the [nested schema](#nested--segment_routing_prefix).
- `segment_routing_srv6_interface` (String) Interface for Segment-Routing over IPv6 (SRv6).
- `segment_routing_srv6_locator` (String) Specify SRv6 locator.
- `segment_routing_srv6_node_msd_max_end_d` (Number) Maximum Segment Identifier for End-of-Data.
- `segment_routing_srv6_node_msd_max_end_pop` (Number) Maximum number of SIDs in Segment-Routing Header (SRH) for segment pop.
- `segment_routing_srv6_node_msd_max_h_encaps` (Number) Maximum Headend Encapsulation in MSD.
- `segment_routing_srv6_node_msd_max_segs_left` (Number) Maximum Segments left in MSD.
- `set_attached_bit` (Boolean) Set attached bit to identify as L1/L2 router for inter-area traffic.
- `set_overload_bit` (Boolean) Set overload bit to avoid any transit traffic.
- `spf_delay_ietf_holddown` (Number) Time with no received IGP events before considering IGP stable. Value: 0 to 60000.
- `spf_delay_ietf_init_delay` (Number) Delay used while in QUIET state. Value: 0 to 60000.
- `spf_delay_ietf_long_delay` (Number) Delay used while in LONG\_WAIT. Value: 0 to 60000.
- `spf_delay_ietf_short_delay` (Number) Delay used while in SHORT\_WAIT state. Value: 0 to 60000.
- `spf_delay_ietf_time_to_learn` (Number) Maximum duration needed to learn all the events related to a single failure. Value: 0 to 60000.
- `spf_interval` (Number) Minimum interval between SPF calculations. Value: 1 to 120.
- `topology` (String) Configure IS-IS topologies. Values: `ipv4-multicast`, `ipv4-mgmt`, `ipv6-unicast`, `ipv6-multicast`, `ipv6-mgmt` or `ipv6-dstsrc`.
- `traffic_engineering_address` (String) MPLS traffic engineering router ID. Value: an IPv4 address.
- `traffic_engineering_enable` (Boolean) Enable MPLS traffic engineering extensions.
- `traffic_engineering_export` (Boolean) Export Traffic Engineering Database, see options under protocols traffic-engineering.

<a id="nested--interfaces"></a>
### Nested schema for `interfaces.<key>`

Optional:

- `bfd` (Object) Enable Bidirectional Forwarding Detection (BFD). See the [nested schema](#nested--interfaces--bfd).
- `circuit_type` (String) Configure circuit type for interface. Values: `level-1`, `level-1-2` or `level-2-only`.
- `fast_reroute_lfa_level_1_enable` (Boolean) Enable LFA.
- `fast_reroute_lfa_level_1_exclude_interfaces` (Set of String) Interface.
- `fast_reroute_lfa_level_2_enable` (Boolean) Enable LFA.
- `fast_reroute_lfa_level_2_exclude_interfaces` (Set of String) Interface.
- `fast_reroute_remote_lfa_level_1_maximum_metric` (Number) Limit remote LFA node selection within the metric.
- `fast_reroute_remote_lfa_level_1_tunnel_mpls_ldp` (Boolean) Use MPLS LDP tunnel to reach the remote LFA node.
- `fast_reroute_remote_lfa_level_2_maximum_metric` (Number) Limit remote LFA node selection within the metric.
- `fast_reroute_remote_lfa_level_2_tunnel_mpls_ldp` (Boolean) Use MPLS LDP tunnel to reach the remote LFA node.
- `fast_reroute_ti_lfa_level_1` (Object) Topology independent loop-free alternates for level 1. See the [nested schema](#nested--interfaces--fast_reroute_ti_lfa_level_1).
- `fast_reroute_ti_lfa_level_2` (Object) Topology independent loop-free alternates for level 2. See the [nested schema](#nested--interfaces--fast_reroute_ti_lfa_level_2).
- `hello_interval` (Number) Set Hello interval. Value: 1 to 600.
- `hello_multiplier` (Number) Set Hello interval. Value: 2 to 100.
- `hello_padding` (Boolean) Add padding to IS-IS hello packets.
- `ldp_sync` (Object) LDP-IGP synchronization configuration for interface. See the [nested schema](#nested--interfaces--ldp_sync).
- `metric` (Number) Set default metric for circuit. Value: 0 to 16777215.
- `network_point_to_point` (Boolean) point-to-point network type.
- `no_three_way_handshake` (Boolean) Disable three-way handshake.
- `passive` (Boolean) Configure passive mode for interface.
- `password_md5` (String, Sensitive) MD5 authentication type.
- `password_plaintext_password` (String, Sensitive) Plain-text authentication type.
- `priority` (Number) Set priority for Designated Router election. Value: 0 to 127.
- `psnp_interval` (Number) Set PSNP interval. Value: 0 to 127.

<a id="nested--interfaces--bfd"></a>
### Nested schema for `interfaces.<key>.bfd`

Optional:

- `profile` (String) Use settings from BFD profile.

<a id="nested--interfaces--fast_reroute_ti_lfa_level_1"></a>
### Nested schema for `interfaces.<key>.fast_reroute_ti_lfa_level_1`

Optional:

- `node_protection` (Object) Protect against the failure of a node. See the [nested schema](#nested--interfaces--fast_reroute_ti_lfa_level_1--node_protection).

<a id="nested--interfaces--fast_reroute_ti_lfa_level_1--node_protection"></a>
### Nested schema for `interfaces.<key>.fast_reroute_ti_lfa_level_1.node_protection`

Optional:

- `link_fallback` (Boolean) Enable link-protection fallback.

<a id="nested--interfaces--fast_reroute_ti_lfa_level_2"></a>
### Nested schema for `interfaces.<key>.fast_reroute_ti_lfa_level_2`

Optional:

- `node_protection` (Object) Protect against the failure of a node. See the [nested schema](#nested--interfaces--fast_reroute_ti_lfa_level_2--node_protection).

<a id="nested--interfaces--fast_reroute_ti_lfa_level_2--node_protection"></a>
### Nested schema for `interfaces.<key>.fast_reroute_ti_lfa_level_2.node_protection`

Optional:

- `link_fallback` (Boolean) Enable link-protection fallback.

<a id="nested--interfaces--ldp_sync"></a>
### Nested schema for `interfaces.<key>.ldp_sync`

Optional:

- `disable` (Boolean) Disable instance.
- `holddown` (Number) Hold down timer for LDP-IGP cost restoration. Value: 0 to 10000.

<a id="nested--default_information_originate_ipv4_level_1"></a>
### Nested schema for `default_information_originate_ipv4_level_1`

Optional:

- `always` (Boolean) Always advertise default route.
- `metric` (Number) Set default metric for circuit. Value: 0 to 16777215.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--default_information_originate_ipv4_level_2"></a>
### Nested schema for `default_information_originate_ipv4_level_2`

Optional:

- `always` (Boolean) Always advertise default route.
- `metric` (Number) Set default metric for circuit. Value: 0 to 16777215.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--default_information_originate_ipv6_level_1"></a>
### Nested schema for `default_information_originate_ipv6_level_1`

Optional:

- `always` (Boolean) Always advertise default route.
- `metric` (Number) Set default metric for circuit. Value: 0 to 16777215.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--default_information_originate_ipv6_level_2"></a>
### Nested schema for `default_information_originate_ipv6_level_2`

Optional:

- `always` (Boolean) Always advertise default route.
- `metric` (Number) Set default metric for circuit. Value: 0 to 16777215.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--fast_reroute_lfa_local_load_sharing_disable"></a>
### Nested schema for `fast_reroute_lfa_local_load_sharing_disable`

Optional:

- `level_1` (Boolean) Match on IS-IS level-1 routes.
- `level_2` (Boolean) Match on IS-IS level-2 routes.

<a id="nested--fast_reroute_lfa_local_tiebreaker_downstream_index"></a>
### Nested schema for `fast_reroute_lfa_local_tiebreaker_downstream_index.<key>`

Optional:

- `level_1` (Boolean) Match on IS-IS level-1 routes.
- `level_2` (Boolean) Match on IS-IS level-2 routes.

<a id="nested--fast_reroute_lfa_local_tiebreaker_lowest_backup_metric_index"></a>
### Nested schema for `fast_reroute_lfa_local_tiebreaker_lowest_backup_metric_index.<key>`

Optional:

- `level_1` (Boolean) Match on IS-IS level-1 routes.
- `level_2` (Boolean) Match on IS-IS level-2 routes.

<a id="nested--fast_reroute_lfa_local_tiebreaker_node_protecting_index"></a>
### Nested schema for `fast_reroute_lfa_local_tiebreaker_node_protecting_index.<key>`

Optional:

- `level_1` (Boolean) Match on IS-IS level-1 routes.
- `level_2` (Boolean) Match on IS-IS level-2 routes.

<a id="nested--fast_reroute_lfa_remote_prefix_list"></a>
### Nested schema for `fast_reroute_lfa_remote_prefix_list.<key>`

Optional:

- `level_1` (Boolean) Match on IS-IS level-1 routes.
- `level_2` (Boolean) Match on IS-IS level-2 routes.

<a id="nested--ldp_sync"></a>
### Nested schema for `ldp_sync`

Optional:

- `holddown` (Number) Hold down timer for LDP-IGP cost restoration. Value: 0 to 10000.

<a id="nested--redistribute_ipv4_babel_level_1"></a>
### Nested schema for `redistribute_ipv4_babel_level_1`

Optional:

- `metric` (Number) Set default metric for circuit. Value: 0 to 16777215.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--redistribute_ipv4_babel_level_2"></a>
### Nested schema for `redistribute_ipv4_babel_level_2`

Optional:

- `metric` (Number) Set default metric for circuit. Value: 0 to 16777215.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--redistribute_ipv4_bgp_level_1"></a>
### Nested schema for `redistribute_ipv4_bgp_level_1`

Optional:

- `metric` (Number) Set default metric for circuit. Value: 0 to 16777215.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--redistribute_ipv4_bgp_level_2"></a>
### Nested schema for `redistribute_ipv4_bgp_level_2`

Optional:

- `metric` (Number) Set default metric for circuit. Value: 0 to 16777215.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--redistribute_ipv4_connected_level_1"></a>
### Nested schema for `redistribute_ipv4_connected_level_1`

Optional:

- `metric` (Number) Set default metric for circuit. Value: 0 to 16777215.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--redistribute_ipv4_connected_level_2"></a>
### Nested schema for `redistribute_ipv4_connected_level_2`

Optional:

- `metric` (Number) Set default metric for circuit. Value: 0 to 16777215.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--redistribute_ipv4_kernel_level_1"></a>
### Nested schema for `redistribute_ipv4_kernel_level_1`

Optional:

- `metric` (Number) Set default metric for circuit. Value: 0 to 16777215.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--redistribute_ipv4_kernel_level_2"></a>
### Nested schema for `redistribute_ipv4_kernel_level_2`

Optional:

- `metric` (Number) Set default metric for circuit. Value: 0 to 16777215.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--redistribute_ipv4_nhrp_level_1"></a>
### Nested schema for `redistribute_ipv4_nhrp_level_1`

Optional:

- `metric` (Number) Set default metric for circuit.
- `route_map` (String) Specify route-map name to use.

<a id="nested--redistribute_ipv4_nhrp_level_2"></a>
### Nested schema for `redistribute_ipv4_nhrp_level_2`

Optional:

- `metric` (Number) Set default metric for circuit.
- `route_map` (String) Specify route-map name to use.

<a id="nested--redistribute_ipv4_ospf_level_1"></a>
### Nested schema for `redistribute_ipv4_ospf_level_1`

Optional:

- `metric` (Number) Set default metric for circuit. Value: 0 to 16777215.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--redistribute_ipv4_ospf_level_2"></a>
### Nested schema for `redistribute_ipv4_ospf_level_2`

Optional:

- `metric` (Number) Set default metric for circuit. Value: 0 to 16777215.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--redistribute_ipv4_rip_level_1"></a>
### Nested schema for `redistribute_ipv4_rip_level_1`

Optional:

- `metric` (Number) Set default metric for circuit. Value: 0 to 16777215.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--redistribute_ipv4_rip_level_2"></a>
### Nested schema for `redistribute_ipv4_rip_level_2`

Optional:

- `metric` (Number) Set default metric for circuit. Value: 0 to 16777215.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--redistribute_ipv4_static_level_1"></a>
### Nested schema for `redistribute_ipv4_static_level_1`

Optional:

- `metric` (Number) Set default metric for circuit. Value: 0 to 16777215.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--redistribute_ipv4_static_level_2"></a>
### Nested schema for `redistribute_ipv4_static_level_2`

Optional:

- `metric` (Number) Set default metric for circuit. Value: 0 to 16777215.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--redistribute_ipv6_babel_level_1"></a>
### Nested schema for `redistribute_ipv6_babel_level_1`

Optional:

- `metric` (Number) Set default metric for circuit. Value: 0 to 16777215.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--redistribute_ipv6_babel_level_2"></a>
### Nested schema for `redistribute_ipv6_babel_level_2`

Optional:

- `metric` (Number) Set default metric for circuit. Value: 0 to 16777215.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--redistribute_ipv6_bgp_level_1"></a>
### Nested schema for `redistribute_ipv6_bgp_level_1`

Optional:

- `metric` (Number) Set default metric for circuit. Value: 0 to 16777215.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--redistribute_ipv6_bgp_level_2"></a>
### Nested schema for `redistribute_ipv6_bgp_level_2`

Optional:

- `metric` (Number) Set default metric for circuit. Value: 0 to 16777215.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--redistribute_ipv6_connected_level_1"></a>
### Nested schema for `redistribute_ipv6_connected_level_1`

Optional:

- `metric` (Number) Set default metric for circuit. Value: 0 to 16777215.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--redistribute_ipv6_connected_level_2"></a>
### Nested schema for `redistribute_ipv6_connected_level_2`

Optional:

- `metric` (Number) Set default metric for circuit. Value: 0 to 16777215.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--redistribute_ipv6_kernel_level_1"></a>
### Nested schema for `redistribute_ipv6_kernel_level_1`

Optional:

- `metric` (Number) Set default metric for circuit. Value: 0 to 16777215.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--redistribute_ipv6_kernel_level_2"></a>
### Nested schema for `redistribute_ipv6_kernel_level_2`

Optional:

- `metric` (Number) Set default metric for circuit. Value: 0 to 16777215.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--redistribute_ipv6_ospf6_level_1"></a>
### Nested schema for `redistribute_ipv6_ospf6_level_1`

Optional:

- `metric` (Number) Set default metric for circuit. Value: 0 to 16777215.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--redistribute_ipv6_ospf6_level_2"></a>
### Nested schema for `redistribute_ipv6_ospf6_level_2`

Optional:

- `metric` (Number) Set default metric for circuit. Value: 0 to 16777215.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--redistribute_ipv6_ripng_level_1"></a>
### Nested schema for `redistribute_ipv6_ripng_level_1`

Optional:

- `metric` (Number) Set default metric for circuit. Value: 0 to 16777215.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--redistribute_ipv6_ripng_level_2"></a>
### Nested schema for `redistribute_ipv6_ripng_level_2`

Optional:

- `metric` (Number) Set default metric for circuit. Value: 0 to 16777215.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--redistribute_ipv6_static_level_1"></a>
### Nested schema for `redistribute_ipv6_static_level_1`

Optional:

- `metric` (Number) Set default metric for circuit. Value: 0 to 16777215.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--redistribute_ipv6_static_level_2"></a>
### Nested schema for `redistribute_ipv6_static_level_2`

Optional:

- `metric` (Number) Set default metric for circuit. Value: 0 to 16777215.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--segment_routing_prefix"></a>
### Nested schema for `segment_routing_prefix.<key>`

Optional:

- `absolute_explicit_null` (Boolean) Request upstream neighbor to replace segment/label with explicit null label.
- `absolute_no_php_flag` (Boolean) Do not request penultimate hop popping for segment/label.
- `absolute_value` (Number) Specify the absolute value of prefix segment/label ID. Value: 16 to 1048575.
- `index_explicit_null` (Boolean) Request upstream neighbor to replace segment/label with explicit null label.
- `index_no_php_flag` (Boolean) Do not request penultimate hop popping for segment/label.
- `index_value` (Number) Specify the index value of prefix segment/label ID. Value: 0 to 65535.

## Import

The ID is always `protocols isis`.

```bash
tofu import vyos_isis.core 'protocols isis'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_isis.core
  id = "protocols isis"
}
```

## Related documents

- [`vyos_mpls`](vyos_mpls.md)
- [`vyos_segment_routing`](vyos_segment_routing.md)
- [`vyos_vrf_isis`](vyos_vrf_isis.md)
