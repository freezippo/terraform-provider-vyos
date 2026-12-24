# vyos_vrf_ospf

<!-- cmd/gen makes this file. Do not change it. -->

Open Shortest Path First (OSPF).

VyOS path: `vrf name {vrf} protocols ospf`

## Import

```bash
tofu import vyos_vrf_ospf.example '<vrf>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `vrf` | string, required | Virtual Routing and Forwarding instance. A change replaces the resource. Rule: VRF instance name must be 15 characters or less and can not be named as regular network interfaces. A name must starts from a letter. |
| `access_lists` | map of objects | Access list to filter networks in routing updates. Key rule: the range 0 to 4294967295. See the section below. |
| `aggregation_timer` | number | Delay timer. Rule: the range 5 to 1800. VyOS default: `5`. |
| `areas` | map of objects | OSPF area settings. Key rule: the range 0 to 4294967295 or the VyOS format ip-address. See the section below. |
| `auto_cost_reference_bandwidth` | number | Reference bandwidth method to assign cost. Rule: the range 1 to 4294967. VyOS default: `100`. |
| `capability_opaque` | bool | Opaque LSA. |
| `default_information_originate` | object | Distribute a default route. See the section below. |
| `default_metric` | number | Metric of redistributed routes. Rule: the range 0 to 16777214. |
| `distance_global` | number | Administrative distance. Rule: the range 1 to 255. |
| `distance_ospf_external` | number | Distance for external routes. Rule: the range 1 to 255. |
| `distance_ospf_inter_area` | number | Distance for inter-area routes. Rule: the range 1 to 255. |
| `distance_ospf_intra_area` | number | Distance for intra-area routes. Rule: the range 1 to 255. |
| `graceful_restart` | object | Graceful Restart. See the section below. |
| `interfaces` | map of objects | Interface configuration. See the section below. |
| `log_adjacency_changes` | object | Log adjacency state changes. See the section below. |
| `max_metric_router_lsa_administrative` | bool | Administratively apply, for an indefinite period. |
| `max_metric_router_lsa_on_shutdown` | number | Advertise stub-router prior to full shutdown of OSPF. Rule: the range 5 to 100. |
| `max_metric_router_lsa_on_startup` | number | Automatically advertise stub Router-LSA on startup of OSPF. Rule: the range 5 to 86400. |
| `maximum_paths` | number | Maximum multiple paths (ECMP). Rule: the range 1 to 64. |
| `neighbors` | map of objects | Specify neighbor router. Key rule: the VyOS format ipv4-address. See the section below. |
| `parameters_abr_type` | string | OSPF ABR type. Rule: the pattern ^(?:(cisco\|ibm\|shortcut\|standard))$. VyOS default: `cisco`. |
| `parameters_opaque_lsa` | bool | Enable the Opaque-LSA capability (rfc2370). |
| `parameters_rfc1583_compatibility` | bool | Enable RFC1583 criteria for handling AS external routes. |
| `parameters_router_id` | string | Override default router identifier. Rule: the VyOS format ipv4-address. |
| `passive_interface` | string | Suppress routing updates on an interface. Rule: the pattern ^(?:(default))$. |
| `redistribute_babel` | object | Redistribute Babel routes. See the section below. |
| `redistribute_bgp` | object | Redistribute BGP routes. See the section below. |
| `redistribute_connected` | object | Redistribute connected routes. See the section below. |
| `redistribute_isis` | object | Redistribute IS-IS routes. See the section below. |
| `redistribute_kernel` | object | Redistribute Kernel routes. See the section below. |
| `redistribute_nhrp` | object | See the section below. |
| `redistribute_rip` | object | Redistribute RIP routes. See the section below. |
| `redistribute_static` | object | Redistribute statically configured routes. See the section below. |
| `redistribute_table` | map of objects | Redistribute non-main Kernel Routing Table. See the section below. |
| `refresh_timers` | number | Refresh timer. Rule: the range 10 to 1800. |
| `summary_addresses` | map of objects | External summary address. Key rule: the VyOS format ipv4-prefix. See the section below. |
| `timers_throttle_spf_delay` | number | Delay from the first change received to SPF calculation. Rule: the range 0 to 600000. VyOS default: `200`. |
| `timers_throttle_spf_initial_holdtime` | number | Initial hold time between consecutive SPF calculations. Rule: the range 0 to 600000. VyOS default: `1000`. |
| `timers_throttle_spf_max_holdtime` | number | Maximum hold time. Rule: the range 0 to 600000. VyOS default: `10000`. |

### `access_lists.<key>`

| Attribute | Type | Description |
|---|---|---|
| `export` | set of string | Filter for outgoing routing update. Rule: Must be bgp, connected, kernel, rip, or static. |

### `areas.<key>`

| Attribute | Type | Description |
|---|---|---|
| `area_type_normal` | bool | Normal OSPF area. |
| `area_type_nssa` | object | Not-So-Stubby OSPF area. See the section below. |
| `area_type_stub` | object | Stub OSPF area. See the section below. |
| `authentication` | string | OSPF area authentication type. Rule: the pattern ^(?:(plaintext-password\|md5))$. |
| `export_list` | number | Set the filter for networks announced to other areas. Rule: the range 0 to 4294967295. |
| `import_list` | number | Set the filter for networks from other areas announced. Rule: the range 0 to 4294967295. |
| `networks` | set of string | OSPF network. Rule: the VyOS format ipv4-prefix. |
| `ranges` | map of objects | Summarize routes matching a prefix (border routers only). Key rule: the VyOS format ipv4-prefix. See the section below. |
| `shortcut` | string | Area shortcut mode. Rule: the pattern ^(?:(default\|disable\|enable))$. |
| `virtual_links` | map of objects | Virtual link. Key rule: the range 0 to 4294967295 or the VyOS format ip-address. See the section below. |

### `areas.<key>.area_type_nssa`

| Attribute | Type | Description |
|---|---|---|
| `default_cost` | number | Summary-default cost of an NSSA area. Rule: the range 0 to 16777215. |
| `no_summary` | bool | Do not inject inter-area routes into stub. |
| `translate` | string | Configure NSSA-ABR. Rule: the pattern ^(?:(always\|candidate\|never))$. VyOS default: `candidate`. |

### `areas.<key>.area_type_stub`

| Attribute | Type | Description |
|---|---|---|
| `default_cost` | number | Summary-default cost. Rule: the range 0 to 16777215. |
| `no_summary` | bool | Do not inject inter-area routes into the stub. |

### `areas.<key>.ranges.<key>`

| Attribute | Type | Description |
|---|---|---|
| `cost` | number | Metric for this range. Rule: the range 0 to 16777215. |
| `not_advertise` | bool | Do not advertise this range. |
| `substitute` | string | Advertise area range as another prefix. Rule: the VyOS format ipv4-prefix. |

### `areas.<key>.virtual_links.<key>`

| Attribute | Type | Description |
|---|---|---|
| `authentication_md5_keys` | map of objects | MD5 key id. Key rule: the range 1 to 255. See the section below. |
| `authentication_null` | bool | Do not use authentication. |
| `authentication_plaintext_password` | string, sensitive | Plain text password. Rule: Password must be 8 characters or less. |
| `dead_interval` | number | Interval after which a neighbor is declared dead. Rule: the range 1 to 65535. VyOS default: `40`. |
| `hello_interval` | number | Interval between hello packets. Rule: the range 1 to 65535. VyOS default: `10`. |
| `retransmit_interval` | number | Interval between retransmitting lost link state advertisements. Rule: the range 1 to 65535. VyOS default: `5`. |
| `retransmit_window` | string | Time window for the retransmission in milliseconds. VyOS default: `50`. |
| `transmit_delay` | number | Link state transmit delay. Rule: the range 1 to 65535. VyOS default: `1`. |

### `areas.<key>.virtual_links.<key>.authentication_md5_keys.<key>`

| Attribute | Type | Description |
|---|---|---|
| `md5_key` | string, required, sensitive | MD5 authentication type. Rule: Password must be 16 characters or less. |

### `default_information_originate`

| Attribute | Type | Description |
|---|---|---|
| `always` | bool | Always advertise a default route. |
| `metric` | number | OSPF default metric. Rule: the range 0 to 16777214. |
| `metric_type` | number | OSPF metric type for default routes. Rule: the range 1 to 2. VyOS default: `2`. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `graceful_restart`

| Attribute | Type | Description |
|---|---|---|
| `grace_period` | number | Maximum length of the grace period. Rule: the range 5 to 1800. VyOS default: `120`. |
| `helper_enable` | object | Enable helper support. See the section below. |
| `helper_no_strict_lsa_checking` | bool | Disable strict LSA check. |
| `helper_planned_only` | bool | Supported only planned restart. |
| `helper_supported_grace_time` | number | Supported grace timer. Rule: the range 10 to 1800. |

### `graceful_restart.helper_enable`

| Attribute | Type | Description |
|---|---|---|
| `router_ids` | set of string | Advertising Router-ID. Rule: the VyOS format ipv4-address. |

### `interfaces.<key>`

| Attribute | Type | Description |
|---|---|---|
| `area` | string | Enable OSPF on this interface. Rule: the range 0 to 4294967295 or the VyOS format ip-address. |
| `authentication_md5_keys` | map of objects | MD5 key id. Key rule: the range 1 to 255. See the section below. |
| `authentication_null` | bool | Do not use authentication. |
| `authentication_plaintext_password` | string, sensitive | Plain text password. Rule: Password must be 8 characters or less. |
| `bandwidth` | number | Interface bandwidth (Mbit/s). Rule: the range 1 to 100000. |
| `bfd` | object | Enable Bidirectional Forwarding Detection (BFD). See the section below. |
| `cost` | number | Interface cost. Rule: the range 1 to 65535. |
| `dead_interval` | number | Interval after which a neighbor is declared dead. Rule: the range 1 to 65535. VyOS default: `40`. |
| `hello_interval` | number | Interval between hello packets. Rule: the range 1 to 65535. VyOS default: `10`. |
| `hello_multiplier` | number | Hello multiplier factor. Rule: the range 1 to 10. |
| `ldp_sync` | object | LDP-IGP synchronization configuration for interface. See the section below. |
| `mtu_ignore` | bool | Disable Maximum Transmission Unit (MTU) mismatch detection. |
| `network` | string | Network type. Rule: Must be broadcast, non-broadcast, point-to-multipoint or point-to-point. |
| `passive` | object | Suppress routing updates on an interface. See the section below. |
| `priority` | number | Router priority. Rule: the range 0 to 255. VyOS default: `1`. |
| `retransmit_interval` | number | Interval between retransmitting lost link state advertisements. Rule: the range 1 to 65535. VyOS default: `5`. |
| `retransmit_window` | string | Time window for the retransmission in milliseconds. VyOS default: `50`. |
| `transmit_delay` | number | Link state transmit delay. Rule: the range 1 to 65535. VyOS default: `1`. |

### `interfaces.<key>.authentication_md5_keys.<key>`

| Attribute | Type | Description |
|---|---|---|
| `md5_key` | string, required, sensitive | MD5 authentication type. Rule: Password must be 16 characters or less. |

### `interfaces.<key>.bfd`

| Attribute | Type | Description |
|---|---|---|
| `profile` | string | Use settings from BFD profile. |

### `interfaces.<key>.ldp_sync`

| Attribute | Type | Description |
|---|---|---|
| `disable` | bool | Disable instance. |
| `holddown` | number | Hold down timer for LDP-IGP cost restoration. Rule: the range 0 to 10000. |

### `interfaces.<key>.passive`

| Attribute | Type | Description |
|---|---|---|
| `disable` | bool | Disable instance. |

### `log_adjacency_changes`

| Attribute | Type | Description |
|---|---|---|
| `detail` | bool | Log all state changes. |

### `neighbors.<key>`

| Attribute | Type | Description |
|---|---|---|
| `poll_interval` | number | Dead neighbor polling interval. Rule: the range 1 to 65535. VyOS default: `60`. |
| `priority` | number | Neighbor priority in seconds. Rule: the range 0 to 255. VyOS default: `0`. |

### `redistribute_babel`

| Attribute | Type | Description |
|---|---|---|
| `metric` | number | OSPF default metric. Rule: the range 0 to 16777214. |
| `metric_type` | number | OSPF metric type for default routes. Rule: the range 1 to 2. VyOS default: `2`. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `redistribute_bgp`

| Attribute | Type | Description |
|---|---|---|
| `metric` | number | OSPF default metric. Rule: the range 0 to 16777214. |
| `metric_type` | number | OSPF metric type for default routes. Rule: the range 1 to 2. VyOS default: `2`. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `redistribute_connected`

| Attribute | Type | Description |
|---|---|---|
| `metric` | number | OSPF default metric. Rule: the range 0 to 16777214. |
| `metric_type` | number | OSPF metric type for default routes. Rule: the range 1 to 2. VyOS default: `2`. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `redistribute_isis`

| Attribute | Type | Description |
|---|---|---|
| `metric` | number | OSPF default metric. Rule: the range 0 to 16777214. |
| `metric_type` | number | OSPF metric type for default routes. Rule: the range 1 to 2. VyOS default: `2`. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `redistribute_kernel`

| Attribute | Type | Description |
|---|---|---|
| `metric` | number | OSPF default metric. Rule: the range 0 to 16777214. |
| `metric_type` | number | OSPF metric type for default routes. Rule: the range 1 to 2. VyOS default: `2`. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `redistribute_nhrp`

| Attribute | Type | Description |
|---|---|---|
| `metric` | number | Metric of the routes. |
| `metric_type` | number | OSPF metric type: 1 or 2. VyOS default: `2`. |
| `route_map` | string | Name of the route map. |

### `redistribute_rip`

| Attribute | Type | Description |
|---|---|---|
| `metric` | number | OSPF default metric. Rule: the range 0 to 16777214. |
| `metric_type` | number | OSPF metric type for default routes. Rule: the range 1 to 2. VyOS default: `2`. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `redistribute_static`

| Attribute | Type | Description |
|---|---|---|
| `metric` | number | OSPF default metric. Rule: the range 0 to 16777214. |
| `metric_type` | number | OSPF metric type for default routes. Rule: the range 1 to 2. VyOS default: `2`. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `redistribute_table.<key>`

| Attribute | Type | Description |
|---|---|---|
| `metric` | number | OSPF default metric. Rule: the range 0 to 16777214. |
| `metric_type` | number | OSPF metric type for default routes. Rule: the range 1 to 2. VyOS default: `2`. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `summary_addresses.<key>`

| Attribute | Type | Description |
|---|---|---|
| `no_advertise` | bool | Don not advertise summary route. |
| `tag` | number | Router tag. Rule: the range 1 to 4294967295. |
