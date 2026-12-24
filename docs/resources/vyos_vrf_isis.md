# vyos_vrf_isis

<!-- cmd/gen makes this file. Do not change it. -->

Intermediate System to Intermediate System (IS-IS).

VyOS path: `vrf name {vrf} protocols isis`

## Import

```bash
tofu import vyos_vrf_isis.example '<vrf>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `vrf` | string, required | Virtual Routing and Forwarding instance. A change replaces the resource. Rule: VRF instance name must be 15 characters or less and can not be named as regular network interfaces. A name must starts from a letter. |
| `advertise_high_metrics` | bool | Advertise high metric value on all interfaces. |
| `advertise_passive_only` | bool | Advertise prefixes of passive interfaces only. |
| `area_password_md5` | string, sensitive | MD5 authentication type. |
| `area_password_plaintext_password` | string, sensitive | Plain-text authentication type. |
| `default_information_originate_ipv4_level_1` | object | Distribute default route into level-1. See the section below. |
| `default_information_originate_ipv4_level_2` | object | Distribute default route into level-2. See the section below. |
| `default_information_originate_ipv6_level_1` | object | Distribute default route into level-1. See the section below. |
| `default_information_originate_ipv6_level_2` | object | Distribute default route into level-2. See the section below. |
| `domain_password_md5` | string, sensitive | MD5 authentication type. |
| `domain_password_plaintext_password` | string, sensitive | Plain-text authentication type. |
| `dynamic_hostname` | bool | Dynamic hostname for IS-IS. |
| `fast_reroute_lfa_local_load_sharing_disable` | object | Disable load sharing. See the section below. |
| `fast_reroute_lfa_local_priority_limit_critical_level_1` | bool | Match on IS-IS level-1 routes. |
| `fast_reroute_lfa_local_priority_limit_critical_level_2` | bool | Match on IS-IS level-2 routes. |
| `fast_reroute_lfa_local_priority_limit_high_level_1` | bool | Match on IS-IS level-1 routes. |
| `fast_reroute_lfa_local_priority_limit_high_level_2` | bool | Match on IS-IS level-2 routes. |
| `fast_reroute_lfa_local_priority_limit_medium_level_1` | bool | Match on IS-IS level-1 routes. |
| `fast_reroute_lfa_local_priority_limit_medium_level_2` | bool | Match on IS-IS level-2 routes. |
| `fast_reroute_lfa_local_tiebreaker_downstream_index` | map of objects | Set preference order among tiebreakers. Key rule: the range 1 to 255. See the section below. |
| `fast_reroute_lfa_local_tiebreaker_lowest_backup_metric_index` | map of objects | Set preference order among tiebreakers. Key rule: the range 1 to 255. See the section below. |
| `fast_reroute_lfa_local_tiebreaker_node_protecting_index` | map of objects | Set preference order among tiebreakers. Key rule: the range 1 to 255. See the section below. |
| `fast_reroute_lfa_remote_prefix_list` | map of objects | Filter PQ node router ID based on prefix list. Key rule: Name of prefix-list can only contain alpha-numeric letters, hyphen and underscores. See the section below. |
| `interfaces` | map of objects, required | Interface params. See the section below. |
| `ldp_sync` | object | Protocol wide LDP-IGP synchronization configuration. See the section below. |
| `level` | string | IS-IS level number. Rule: the pattern ^(?:(level-1\|level-1-2\|level-2))$. |
| `log_adjacency_changes` | bool | Log adjacency state changes. |
| `lsp_gen_interval` | number | Minimum interval between regenerating same LSP. Rule: the range 1 to 120. VyOS default: `30`. |
| `lsp_mtu` | number | Configure the maximum size of generated LSPs. Rule: the range 128 to 4352. VyOS default: `1497`. |
| `lsp_refresh_interval` | number | LSP refresh interval. Rule: the range 1 to 65235. VyOS default: `900`. |
| `max_lsp_lifetime` | number | Maximum LSP lifetime. Rule: the range 1 to 65535. VyOS default: `1200`. |
| `metric_style` | string | Use old-style (ISO 10589) or new-style packet formats. Rule: the pattern ^(?:(narrow\|transition\|wide))$. |
| `net` | string, required | A Network Entity Title for this process (ISO only). Rule: the pattern ^(?:[a-fA-F0-9]{2}(\.[a-fA-F0-9]{4}){3,9}\.[a-fA-F0-9]{2})$. |
| `purge_originator` | bool | Use the RFC 6232 purge-originator. |
| `redistribute_ipv4_babel_level_1` | object | Redistribute into level-1. See the section below. |
| `redistribute_ipv4_babel_level_2` | object | Redistribute into level-2. See the section below. |
| `redistribute_ipv4_bgp_level_1` | object | Redistribute into level-1. See the section below. |
| `redistribute_ipv4_bgp_level_2` | object | Redistribute into level-2. See the section below. |
| `redistribute_ipv4_connected_level_1` | object | Redistribute into level-1. See the section below. |
| `redistribute_ipv4_connected_level_2` | object | Redistribute into level-2. See the section below. |
| `redistribute_ipv4_kernel_level_1` | object | Redistribute into level-1. See the section below. |
| `redistribute_ipv4_kernel_level_2` | object | Redistribute into level-2. See the section below. |
| `redistribute_ipv4_nhrp_level_1` | object | See the section below. |
| `redistribute_ipv4_nhrp_level_2` | object | See the section below. |
| `redistribute_ipv4_ospf_level_1` | object | Redistribute into level-1. See the section below. |
| `redistribute_ipv4_ospf_level_2` | object | Redistribute into level-2. See the section below. |
| `redistribute_ipv4_rip_level_1` | object | Redistribute into level-1. See the section below. |
| `redistribute_ipv4_rip_level_2` | object | Redistribute into level-2. See the section below. |
| `redistribute_ipv4_static_level_1` | object | Redistribute into level-1. See the section below. |
| `redistribute_ipv4_static_level_2` | object | Redistribute into level-2. See the section below. |
| `redistribute_ipv6_babel_level_1` | object | Redistribute into level-1. See the section below. |
| `redistribute_ipv6_babel_level_2` | object | Redistribute into level-2. See the section below. |
| `redistribute_ipv6_bgp_level_1` | object | Redistribute into level-1. See the section below. |
| `redistribute_ipv6_bgp_level_2` | object | Redistribute into level-2. See the section below. |
| `redistribute_ipv6_connected_level_1` | object | Redistribute into level-1. See the section below. |
| `redistribute_ipv6_connected_level_2` | object | Redistribute into level-2. See the section below. |
| `redistribute_ipv6_kernel_level_1` | object | Redistribute into level-1. See the section below. |
| `redistribute_ipv6_kernel_level_2` | object | Redistribute into level-2. See the section below. |
| `redistribute_ipv6_ospf6_level_1` | object | Redistribute into level-1. See the section below. |
| `redistribute_ipv6_ospf6_level_2` | object | Redistribute into level-2. See the section below. |
| `redistribute_ipv6_ripng_level_1` | object | Redistribute into level-1. See the section below. |
| `redistribute_ipv6_ripng_level_2` | object | Redistribute into level-2. See the section below. |
| `redistribute_ipv6_static_level_1` | object | Redistribute into level-1. See the section below. |
| `redistribute_ipv6_static_level_2` | object | Redistribute into level-2. See the section below. |
| `segment_routing_global_block_high_label_value` | number | MPLS label upper bound. Rule: the range 16 to 1048575. |
| `segment_routing_global_block_low_label_value` | number | MPLS label lower bound. Rule: the range 16 to 1048575. |
| `segment_routing_local_block_high_label_value` | number | MPLS label upper bound. Rule: the range 16 to 1048575. |
| `segment_routing_local_block_low_label_value` | number | MPLS label lower bound. Rule: the range 16 to 1048575. |
| `segment_routing_maximum_label_depth` | number | Maximum MPLS labels allowed for this router. Rule: the range 1 to 16. |
| `segment_routing_prefix` | map of objects | Static IPv4/IPv6 prefix segment/label mapping. Key rule: the VyOS format ipv4-prefix or the VyOS format ipv6-prefix. See the section below. |
| `segment_routing_srv6_interface` | string | Interface for Segment-Routing over IPv6 (SRv6). |
| `segment_routing_srv6_locator` | string | Specify SRv6 locator. |
| `segment_routing_srv6_node_msd_max_end_d` | number | Maximum Segment Identifier for End-of-Data. |
| `segment_routing_srv6_node_msd_max_end_pop` | number | Maximum number of SIDs in Segment-Routing Header (SRH) for segment pop. |
| `segment_routing_srv6_node_msd_max_h_encaps` | number | Maximum Headend Encapsulation in MSD. |
| `segment_routing_srv6_node_msd_max_segs_left` | number | Maximum Segments left in MSD. |
| `set_attached_bit` | bool | Set attached bit to identify as L1/L2 router for inter-area traffic. |
| `set_overload_bit` | bool | Set overload bit to avoid any transit traffic. |
| `spf_delay_ietf_holddown` | number | Time with no received IGP events before considering IGP stable. Rule: the range 0 to 60000. |
| `spf_delay_ietf_init_delay` | number | Delay used while in QUIET state. Rule: the range 0 to 60000. |
| `spf_delay_ietf_long_delay` | number | Delay used while in LONG_WAIT. Rule: the range 0 to 60000. |
| `spf_delay_ietf_short_delay` | number | Delay used while in SHORT_WAIT state. Rule: the range 0 to 60000. |
| `spf_delay_ietf_time_to_learn` | number | Maximum duration needed to learn all the events related to a single failure. Rule: the range 0 to 60000. |
| `spf_interval` | number | Minimum interval between SPF calculations. Rule: the range 1 to 120. |
| `topology` | string | Configure IS-IS topologies. Rule: the pattern ^(?:(ipv4-multicast\|ipv4-mgmt\|ipv6-unicast\|ipv6-multicast\|ipv6-mgmt\|ipv6-dstsrc))$. |
| `traffic_engineering_address` | string | MPLS traffic engineering router ID. Rule: the VyOS format ipv4-address. |
| `traffic_engineering_enable` | bool | Enable MPLS traffic engineering extensions. |
| `traffic_engineering_export` | bool | Export Traffic Engineering Database, see options under protocols traffic-engineering. |

### `default_information_originate_ipv4_level_1`

| Attribute | Type | Description |
|---|---|---|
| `always` | bool | Always advertise default route. |
| `metric` | number | Set default metric for circuit. Rule: the range 0 to 16777215. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `default_information_originate_ipv4_level_2`

| Attribute | Type | Description |
|---|---|---|
| `always` | bool | Always advertise default route. |
| `metric` | number | Set default metric for circuit. Rule: the range 0 to 16777215. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `default_information_originate_ipv6_level_1`

| Attribute | Type | Description |
|---|---|---|
| `always` | bool | Always advertise default route. |
| `metric` | number | Set default metric for circuit. Rule: the range 0 to 16777215. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `default_information_originate_ipv6_level_2`

| Attribute | Type | Description |
|---|---|---|
| `always` | bool | Always advertise default route. |
| `metric` | number | Set default metric for circuit. Rule: the range 0 to 16777215. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `fast_reroute_lfa_local_load_sharing_disable`

| Attribute | Type | Description |
|---|---|---|
| `level_1` | bool | Match on IS-IS level-1 routes. |
| `level_2` | bool | Match on IS-IS level-2 routes. |

### `fast_reroute_lfa_local_tiebreaker_downstream_index.<key>`

| Attribute | Type | Description |
|---|---|---|
| `level_1` | bool | Match on IS-IS level-1 routes. |
| `level_2` | bool | Match on IS-IS level-2 routes. |

### `fast_reroute_lfa_local_tiebreaker_lowest_backup_metric_index.<key>`

| Attribute | Type | Description |
|---|---|---|
| `level_1` | bool | Match on IS-IS level-1 routes. |
| `level_2` | bool | Match on IS-IS level-2 routes. |

### `fast_reroute_lfa_local_tiebreaker_node_protecting_index.<key>`

| Attribute | Type | Description |
|---|---|---|
| `level_1` | bool | Match on IS-IS level-1 routes. |
| `level_2` | bool | Match on IS-IS level-2 routes. |

### `fast_reroute_lfa_remote_prefix_list.<key>`

| Attribute | Type | Description |
|---|---|---|
| `level_1` | bool | Match on IS-IS level-1 routes. |
| `level_2` | bool | Match on IS-IS level-2 routes. |

### `interfaces.<key>`

| Attribute | Type | Description |
|---|---|---|
| `bfd` | object | Enable Bidirectional Forwarding Detection (BFD). See the section below. |
| `circuit_type` | string | Configure circuit type for interface. Rule: the pattern ^(?:(level-1\|level-1-2\|level-2-only))$. |
| `fast_reroute_lfa_level_1_enable` | bool | Enable LFA. |
| `fast_reroute_lfa_level_1_exclude_interfaces` | set of string | Interface. |
| `fast_reroute_lfa_level_2_enable` | bool | Enable LFA. |
| `fast_reroute_lfa_level_2_exclude_interfaces` | set of string | Interface. |
| `fast_reroute_remote_lfa_level_1_maximum_metric` | number | Limit remote LFA node selection within the metric. |
| `fast_reroute_remote_lfa_level_1_tunnel_mpls_ldp` | bool | Use MPLS LDP tunnel to reach the remote LFA node. |
| `fast_reroute_remote_lfa_level_2_maximum_metric` | number | Limit remote LFA node selection within the metric. |
| `fast_reroute_remote_lfa_level_2_tunnel_mpls_ldp` | bool | Use MPLS LDP tunnel to reach the remote LFA node. |
| `fast_reroute_ti_lfa_level_1` | object | See the section below. |
| `fast_reroute_ti_lfa_level_2` | object | See the section below. |
| `hello_interval` | number | Set Hello interval. Rule: the range 1 to 600. |
| `hello_multiplier` | number | Set Hello interval. Rule: the range 2 to 100. |
| `hello_padding` | bool | Add padding to IS-IS hello packets. |
| `ldp_sync` | object | LDP-IGP synchronization configuration for interface. See the section below. |
| `metric` | number | Set default metric for circuit. Rule: the range 0 to 16777215. |
| `network_point_to_point` | bool | point-to-point network type. |
| `no_three_way_handshake` | bool | Disable three-way handshake. |
| `passive` | bool | Configure passive mode for interface. |
| `password_md5` | string, sensitive | MD5 authentication type. |
| `password_plaintext_password` | string, sensitive | Plain-text authentication type. |
| `priority` | number | Set priority for Designated Router election. Rule: the range 0 to 127. |
| `psnp_interval` | number | Set PSNP interval. Rule: the range 0 to 127. |

### `interfaces.<key>.bfd`

| Attribute | Type | Description |
|---|---|---|
| `profile` | string | Use settings from BFD profile. |

### `interfaces.<key>.fast_reroute_ti_lfa_level_1`

| Attribute | Type | Description |
|---|---|---|
| `node_protection` | object | See the section below. |

### `interfaces.<key>.fast_reroute_ti_lfa_level_1.node_protection`

| Attribute | Type | Description |
|---|---|---|
| `link_fallback` | bool | Enable link-protection fallback. |

### `interfaces.<key>.fast_reroute_ti_lfa_level_2`

| Attribute | Type | Description |
|---|---|---|
| `node_protection` | object | See the section below. |

### `interfaces.<key>.fast_reroute_ti_lfa_level_2.node_protection`

| Attribute | Type | Description |
|---|---|---|
| `link_fallback` | bool | Enable link-protection fallback. |

### `interfaces.<key>.ldp_sync`

| Attribute | Type | Description |
|---|---|---|
| `disable` | bool | Disable instance. |
| `holddown` | number | Hold down timer for LDP-IGP cost restoration. Rule: the range 0 to 10000. |

### `ldp_sync`

| Attribute | Type | Description |
|---|---|---|
| `holddown` | number | Hold down timer for LDP-IGP cost restoration. Rule: the range 0 to 10000. |

### `redistribute_ipv4_babel_level_1`

| Attribute | Type | Description |
|---|---|---|
| `metric` | number | Set default metric for circuit. Rule: the range 0 to 16777215. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `redistribute_ipv4_babel_level_2`

| Attribute | Type | Description |
|---|---|---|
| `metric` | number | Set default metric for circuit. Rule: the range 0 to 16777215. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `redistribute_ipv4_bgp_level_1`

| Attribute | Type | Description |
|---|---|---|
| `metric` | number | Set default metric for circuit. Rule: the range 0 to 16777215. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `redistribute_ipv4_bgp_level_2`

| Attribute | Type | Description |
|---|---|---|
| `metric` | number | Set default metric for circuit. Rule: the range 0 to 16777215. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `redistribute_ipv4_connected_level_1`

| Attribute | Type | Description |
|---|---|---|
| `metric` | number | Set default metric for circuit. Rule: the range 0 to 16777215. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `redistribute_ipv4_connected_level_2`

| Attribute | Type | Description |
|---|---|---|
| `metric` | number | Set default metric for circuit. Rule: the range 0 to 16777215. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `redistribute_ipv4_kernel_level_1`

| Attribute | Type | Description |
|---|---|---|
| `metric` | number | Set default metric for circuit. Rule: the range 0 to 16777215. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `redistribute_ipv4_kernel_level_2`

| Attribute | Type | Description |
|---|---|---|
| `metric` | number | Set default metric for circuit. Rule: the range 0 to 16777215. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `redistribute_ipv4_nhrp_level_1`

| Attribute | Type | Description |
|---|---|---|
| `metric` | number | Set default metric for circuit. |
| `route_map` | string | Specify route-map name to use. |

### `redistribute_ipv4_nhrp_level_2`

| Attribute | Type | Description |
|---|---|---|
| `metric` | number | Set default metric for circuit. |
| `route_map` | string | Specify route-map name to use. |

### `redistribute_ipv4_ospf_level_1`

| Attribute | Type | Description |
|---|---|---|
| `metric` | number | Set default metric for circuit. Rule: the range 0 to 16777215. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `redistribute_ipv4_ospf_level_2`

| Attribute | Type | Description |
|---|---|---|
| `metric` | number | Set default metric for circuit. Rule: the range 0 to 16777215. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `redistribute_ipv4_rip_level_1`

| Attribute | Type | Description |
|---|---|---|
| `metric` | number | Set default metric for circuit. Rule: the range 0 to 16777215. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `redistribute_ipv4_rip_level_2`

| Attribute | Type | Description |
|---|---|---|
| `metric` | number | Set default metric for circuit. Rule: the range 0 to 16777215. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `redistribute_ipv4_static_level_1`

| Attribute | Type | Description |
|---|---|---|
| `metric` | number | Set default metric for circuit. Rule: the range 0 to 16777215. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `redistribute_ipv4_static_level_2`

| Attribute | Type | Description |
|---|---|---|
| `metric` | number | Set default metric for circuit. Rule: the range 0 to 16777215. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `redistribute_ipv6_babel_level_1`

| Attribute | Type | Description |
|---|---|---|
| `metric` | number | Set default metric for circuit. Rule: the range 0 to 16777215. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `redistribute_ipv6_babel_level_2`

| Attribute | Type | Description |
|---|---|---|
| `metric` | number | Set default metric for circuit. Rule: the range 0 to 16777215. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `redistribute_ipv6_bgp_level_1`

| Attribute | Type | Description |
|---|---|---|
| `metric` | number | Set default metric for circuit. Rule: the range 0 to 16777215. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `redistribute_ipv6_bgp_level_2`

| Attribute | Type | Description |
|---|---|---|
| `metric` | number | Set default metric for circuit. Rule: the range 0 to 16777215. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `redistribute_ipv6_connected_level_1`

| Attribute | Type | Description |
|---|---|---|
| `metric` | number | Set default metric for circuit. Rule: the range 0 to 16777215. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `redistribute_ipv6_connected_level_2`

| Attribute | Type | Description |
|---|---|---|
| `metric` | number | Set default metric for circuit. Rule: the range 0 to 16777215. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `redistribute_ipv6_kernel_level_1`

| Attribute | Type | Description |
|---|---|---|
| `metric` | number | Set default metric for circuit. Rule: the range 0 to 16777215. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `redistribute_ipv6_kernel_level_2`

| Attribute | Type | Description |
|---|---|---|
| `metric` | number | Set default metric for circuit. Rule: the range 0 to 16777215. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `redistribute_ipv6_ospf6_level_1`

| Attribute | Type | Description |
|---|---|---|
| `metric` | number | Set default metric for circuit. Rule: the range 0 to 16777215. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `redistribute_ipv6_ospf6_level_2`

| Attribute | Type | Description |
|---|---|---|
| `metric` | number | Set default metric for circuit. Rule: the range 0 to 16777215. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `redistribute_ipv6_ripng_level_1`

| Attribute | Type | Description |
|---|---|---|
| `metric` | number | Set default metric for circuit. Rule: the range 0 to 16777215. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `redistribute_ipv6_ripng_level_2`

| Attribute | Type | Description |
|---|---|---|
| `metric` | number | Set default metric for circuit. Rule: the range 0 to 16777215. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `redistribute_ipv6_static_level_1`

| Attribute | Type | Description |
|---|---|---|
| `metric` | number | Set default metric for circuit. Rule: the range 0 to 16777215. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `redistribute_ipv6_static_level_2`

| Attribute | Type | Description |
|---|---|---|
| `metric` | number | Set default metric for circuit. Rule: the range 0 to 16777215. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `segment_routing_prefix.<key>`

| Attribute | Type | Description |
|---|---|---|
| `absolute_explicit_null` | bool | Request upstream neighbor to replace segment/label with explicit null label. |
| `absolute_no_php_flag` | bool | Do not request penultimate hop popping for segment/label. |
| `absolute_value` | number | Specify the absolute value of prefix segment/label ID. Rule: the range 16 to 1048575. |
| `index_explicit_null` | bool | Request upstream neighbor to replace segment/label with explicit null label. |
| `index_no_php_flag` | bool | Do not request penultimate hop popping for segment/label. |
| `index_value` | number | Specify the index value of prefix segment/label ID. Rule: the range 0 to 65535. |
