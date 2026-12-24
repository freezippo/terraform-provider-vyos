# vyos_vrf_ospfv3

<!-- cmd/gen makes this file. Do not change it. -->

Open Shortest Path First (OSPF) for IPv6.

VyOS path: `vrf name {vrf} protocols ospfv3`

## Import

```bash
tofu import vyos_vrf_ospfv3.example '<vrf>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `vrf` | string, required | Virtual Routing and Forwarding instance. A change replaces the resource. Rule: VRF instance name must be 15 characters or less and can not be named as regular network interfaces. A name must starts from a letter. |
| `areas` | map of objects | OSPFv3 Area. Key rule: the range 0 to 4294967295 or the VyOS format ip-address. See the section below. |
| `auto_cost_reference_bandwidth` | number | Reference bandwidth method to assign cost. Rule: the range 1 to 4294967. VyOS default: `100`. |
| `default_information_originate` | object | Distribute a default route. See the section below. |
| `distance_global` | number | Administrative distance. Rule: the range 1 to 255. |
| `distance_ospfv3_external` | number | Distance for external routes. Rule: the range 1 to 255. |
| `distance_ospfv3_inter_area` | number | Distance for inter-area routes. Rule: the range 1 to 255. |
| `distance_ospfv3_intra_area` | number | Distance for intra-area routes. Rule: the range 1 to 255. |
| `graceful_restart` | object | Graceful Restart. See the section below. |
| `interfaces` | map of objects | Enable routing on an IPv6 interface. See the section below. |
| `log_adjacency_changes` | object | Log adjacency state changes. See the section below. |
| `parameters_router_id` | string | Override default router identifier. Rule: the VyOS format ipv4-address. |
| `redistribute_babel` | object | Redistribute Babel routes. See the section below. |
| `redistribute_bgp` | object | Redistribute BGP routes. See the section below. |
| `redistribute_connected` | object | Redistribute connected routes. See the section below. |
| `redistribute_isis` | object | Redistribute IS-IS routes. See the section below. |
| `redistribute_kernel` | object | Redistribute kernel routes. See the section below. |
| `redistribute_ripng` | object | Redistribute RIPNG routes. See the section below. |
| `redistribute_static` | object | Redistribute static routes. See the section below. |

### `areas.<key>`

| Attribute | Type | Description |
|---|---|---|
| `area_type_nssa` | object | NSSA OSPFv3 area. See the section below. |
| `area_type_stub` | object | Stub OSPFv3 area. See the section below. |
| `export_list` | string | Name of export-list. |
| `import_list` | string | Name of import-list. |
| `ranges` | map of objects | Specify IPv6 prefix (border routers only). Key rule: the VyOS format ipv6-prefix. See the section below. |

### `areas.<key>.area_type_nssa`

| Attribute | Type | Description |
|---|---|---|
| `default_information_originate` | bool | Originate Type 7 default into NSSA area. |
| `no_summary` | bool | Do not inject inter-area routes into the stub. |

### `areas.<key>.area_type_stub`

| Attribute | Type | Description |
|---|---|---|
| `no_summary` | bool | Do not inject inter-area routes into the stub. |

### `areas.<key>.ranges.<key>`

| Attribute | Type | Description |
|---|---|---|
| `advertise` | bool | Advertise this range. |
| `not_advertise` | bool | Do not advertise this range. |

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
| `helper_lsa_check_disable` | bool | Disable strict LSA check. |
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
| `bfd` | object | Enable Bidirectional Forwarding Detection (BFD). See the section below. |
| `cost` | number | Interface cost. Rule: the range 1 to 65535. |
| `dead_interval` | number | Interval after which a neighbor is declared dead. Rule: the range 1 to 65535. VyOS default: `40`. |
| `hello_interval` | number | Interval between hello packets. Rule: the range 1 to 65535. VyOS default: `10`. |
| `ifmtu` | number | Interface MTU. Rule: the range 1 to 65535. |
| `instance_id` | number | Instance ID. Rule: the range 0 to 255. VyOS default: `0`. |
| `mtu_ignore` | bool | Disable Maximum Transmission Unit (MTU) mismatch detection. |
| `network` | string | Network type. Rule: Must be broadcast or point-to-point. |
| `passive` | bool | Configure passive mode for interface. |
| `priority` | number | Router priority. Rule: the range 0 to 255. VyOS default: `1`. |
| `retransmit_interval` | number | Interval between retransmitting lost link state advertisements. Rule: the range 1 to 65535. VyOS default: `5`. |
| `transmit_delay` | number | Link state transmit delay. Rule: the range 1 to 65535. VyOS default: `1`. |

### `interfaces.<key>.bfd`

| Attribute | Type | Description |
|---|---|---|
| `profile` | string | Use settings from BFD profile. |

### `log_adjacency_changes`

| Attribute | Type | Description |
|---|---|---|
| `detail` | bool | Log all state changes. |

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

### `redistribute_ripng`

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
