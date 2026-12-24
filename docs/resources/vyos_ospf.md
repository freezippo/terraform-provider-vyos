---
page_title: "vyos_ospf Resource"
subcategory: "Dynamic routing"
description: |-
  Configures OSPF for IPv4 with its areas and interfaces.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_ospf

Configures OSPF for IPv4 with its areas and interfaces.

VyOS path: `protocols ospf`

## Example Usage

```hcl
resource "vyos_ospf" "main" {
  parameters_router_id = "10.255.255.1"

  areas = {
    "0" = {}
    "1" = { area_type_stub = { no_summary = true } }
  }

  interfaces = {
    eth1 = { area = "0", passive = {} } # announce the network, but make no adjacency
    eth2 = {
      area                    = "0"
      cost                    = 10
      network                 = "point-to-point"
      authentication_md5_keys = { "1" = { md5_key = var.ospf_key } }
    }
  }

  default_information_originate = { metric = 10 }
  redistribute_static           = { metric_type = 1 }
}
```

Declare `var.ospf_key` as an input variable with `sensitive = true`. Do not write secrets in the configuration.

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- The interfaces, the access lists and the route maps

## Notes

- A router has only one resource of this type.
- Use `networks` in an area or `area` in an interface. VyOS rejects a configuration that contains the two.
- Set `parameters_router_id`. If you do not, the router ID can change when an address changes.

## Schema

### Optional

- `access_lists` (Map of Object) Access list to filter networks in routing updates. Map key: 0 to 4294967295. See the [nested schema](#nested--access_lists).
- `aggregation_timer` (Number) Delay timer. Value: 5 to 1800. VyOS default: `5`.
- `areas` (Map of Object) OSPF area settings. Map key: 0 to 4294967295 or an IP address. See the [nested schema](#nested--areas).
- `auto_cost_reference_bandwidth` (Number) Reference bandwidth method to assign cost. Value: 1 to 4294967. VyOS default: `100`.
- `capability_opaque` (Boolean) Opaque LSA.
- `default_information_originate` (Object) Distribute a default route. See the [nested schema](#nested--default_information_originate).
- `default_metric` (Number) Metric of redistributed routes. Value: 0 to 16777214.
- `distance_global` (Number) Administrative distance. Value: 1 to 255.
- `distance_ospf_external` (Number) Distance for external routes. Value: 1 to 255.
- `distance_ospf_inter_area` (Number) Distance for inter-area routes. Value: 1 to 255.
- `distance_ospf_intra_area` (Number) Distance for intra-area routes. Value: 1 to 255.
- `graceful_restart` (Object) Graceful Restart. See the [nested schema](#nested--graceful_restart).
- `interfaces` (Map of Object) Interface configuration. See the [nested schema](#nested--interfaces).
- `log_adjacency_changes` (Object) Log adjacency state changes. See the [nested schema](#nested--log_adjacency_changes).
- `max_metric_router_lsa_administrative` (Boolean) Administratively apply, for an indefinite period.
- `max_metric_router_lsa_on_shutdown` (Number) Advertise stub-router prior to full shutdown of OSPF. Value: 5 to 100.
- `max_metric_router_lsa_on_startup` (Number) Automatically advertise stub Router-LSA on startup of OSPF. Value: 5 to 86400.
- `maximum_paths` (Number) Maximum multiple paths (ECMP). Value: 1 to 64.
- `neighbors` (Map of Object) Specify neighbor router. Map key: an IPv4 address. See the [nested schema](#nested--neighbors).
- `parameters_abr_type` (String) OSPF ABR type. Values: `cisco`, `ibm`, `shortcut` or `standard`. VyOS default: `cisco`.
- `parameters_opaque_lsa` (Boolean) Enable the Opaque-LSA capability (rfc2370).
- `parameters_rfc1583_compatibility` (Boolean) Enable RFC1583 criteria for handling AS external routes.
- `parameters_router_id` (String) Override default router identifier. Value: an IPv4 address.
- `passive_interface` (String) Suppress routing updates on an interface. Value: `default`.
- `redistribute_babel` (Object) Redistribute Babel routes. See the [nested schema](#nested--redistribute_babel).
- `redistribute_bgp` (Object) Redistribute BGP routes. See the [nested schema](#nested--redistribute_bgp).
- `redistribute_connected` (Object) Redistribute connected routes. See the [nested schema](#nested--redistribute_connected).
- `redistribute_isis` (Object) Redistribute IS-IS routes. See the [nested schema](#nested--redistribute_isis).
- `redistribute_kernel` (Object) Redistribute Kernel routes. See the [nested schema](#nested--redistribute_kernel).
- `redistribute_nhrp` (Object) Redistribute NHRP routes. See the [nested schema](#nested--redistribute_nhrp).
- `redistribute_rip` (Object) Redistribute RIP routes. See the [nested schema](#nested--redistribute_rip).
- `redistribute_static` (Object) Redistribute statically configured routes. See the [nested schema](#nested--redistribute_static).
- `redistribute_table` (Map of Object) Redistribute non-main Kernel Routing Table. See the [nested schema](#nested--redistribute_table).
- `refresh_timers` (Number) Refresh timer. Value: 10 to 1800.
- `summary_addresses` (Map of Object) External summary address. Map key: an IPv4 network, for example `192.0.2.0/24`. See the [nested schema](#nested--summary_addresses).
- `timers_throttle_spf_delay` (Number) Delay from the first change received to SPF calculation. Value: 0 to 600000. VyOS default: `200`.
- `timers_throttle_spf_initial_holdtime` (Number) Initial hold time between consecutive SPF calculations. Value: 0 to 600000. VyOS default: `1000`.
- `timers_throttle_spf_max_holdtime` (Number) Maximum hold time. Value: 0 to 600000. VyOS default: `10000`.

<a id="nested--access_lists"></a>
### Nested schema for `access_lists.<key>`

Optional:

- `export` (Set of String) Filter for outgoing routing update. Values: `bgp`, `connected`, `isis`, `kernel`, `rip` or `static`.

<a id="nested--areas"></a>
### Nested schema for `areas.<key>`

Optional:

- `area_type_normal` (Boolean) Normal OSPF area.
- `area_type_nssa` (Object) Not-So-Stubby OSPF area. See the [nested schema](#nested--areas--area_type_nssa).
- `area_type_stub` (Object) Stub OSPF area. See the [nested schema](#nested--areas--area_type_stub).
- `authentication` (String) OSPF area authentication type. Values: `plaintext-password` or `md5`.
- `export_list` (Number) Set the filter for networks announced to other areas. Value: 0 to 4294967295.
- `import_list` (Number) Set the filter for networks from other areas announced. Value: 0 to 4294967295.
- `networks` (Set of String) OSPF network. Value: an IPv4 network, for example `192.0.2.0/24`.
- `ranges` (Map of Object) Summarize routes matching a prefix (border routers only). Map key: an IPv4 network, for example `192.0.2.0/24`. See the [nested schema](#nested--areas--ranges).
- `shortcut` (String) Area shortcut mode. Values: `default`, `disable` or `enable`.
- `virtual_links` (Map of Object) Virtual link. Map key: 0 to 4294967295 or an IP address. See the [nested schema](#nested--areas--virtual_links).

<a id="nested--areas--area_type_nssa"></a>
### Nested schema for `areas.<key>.area_type_nssa`

Optional:

- `default_cost` (Number) Summary-default cost of an NSSA area. Value: 0 to 16777215.
- `no_summary` (Boolean) Do not inject inter-area routes into stub.
- `translate` (String) Configure NSSA-ABR. Values: `always`, `candidate` or `never`. VyOS default: `candidate`.

<a id="nested--areas--area_type_stub"></a>
### Nested schema for `areas.<key>.area_type_stub`

Optional:

- `default_cost` (Number) Summary-default cost. Value: 0 to 16777215.
- `no_summary` (Boolean) Do not inject inter-area routes into the stub.

<a id="nested--areas--ranges"></a>
### Nested schema for `areas.<key>.ranges.<key>`

Optional:

- `cost` (Number) Metric for this range. Value: 0 to 16777215.
- `not_advertise` (Boolean) Do not advertise this range.
- `substitute` (String) Advertise area range as another prefix. Value: an IPv4 network, for example `192.0.2.0/24`.

<a id="nested--areas--virtual_links"></a>
### Nested schema for `areas.<key>.virtual_links.<key>`

Optional:

- `authentication_md5_keys` (Map of Object) MD5 key id. Map key: 1 to 255. See the [nested schema](#nested--areas--virtual_links--authentication_md5_keys).
- `authentication_null` (Boolean) Do not use authentication.
- `authentication_plaintext_password` (String, Sensitive) Plain text password. Value: a text without spaces and with a maximum of 8 characters.
- `dead_interval` (Number) Interval after which a neighbor is declared dead. Value: 1 to 65535. VyOS default: `40`.
- `hello_interval` (Number) Interval between hello packets. Value: 1 to 65535. VyOS default: `10`.
- `retransmit_interval` (Number) Interval between retransmitting lost link state advertisements. Value: 1 to 65535. VyOS default: `5`.
- `retransmit_window` (String) Time window for the retransmission in milliseconds. VyOS default: `50`.
- `transmit_delay` (Number) Link state transmit delay. Value: 1 to 65535. VyOS default: `1`.

<a id="nested--areas--virtual_links--authentication_md5_keys"></a>
### Nested schema for `areas.<key>.virtual_links.<key>.authentication_md5_keys.<key>`

Required:

- `md5_key` (String, Sensitive) MD5 authentication type. Value: a text without spaces and with a maximum of 16 characters.

<a id="nested--default_information_originate"></a>
### Nested schema for `default_information_originate`

Optional:

- `always` (Boolean) Always advertise a default route.
- `metric` (Number) OSPF default metric. Value: 0 to 16777214.
- `metric_type` (Number) OSPF metric type for default routes. Value: 1 to 2. VyOS default: `2`.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--graceful_restart"></a>
### Nested schema for `graceful_restart`

Optional:

- `grace_period` (Number) Maximum length of the grace period. Value: 5 to 1800. VyOS default: `120`.
- `helper_enable` (Object) Enable helper support. See the [nested schema](#nested--graceful_restart--helper_enable).
- `helper_no_strict_lsa_checking` (Boolean) Disable strict LSA check.
- `helper_planned_only` (Boolean) Supported only planned restart.
- `helper_supported_grace_time` (Number) Supported grace timer. Value: 10 to 1800.

<a id="nested--graceful_restart--helper_enable"></a>
### Nested schema for `graceful_restart.helper_enable`

Optional:

- `router_ids` (Set of String) Advertising Router-ID. Value: an IPv4 address.

<a id="nested--interfaces"></a>
### Nested schema for `interfaces.<key>`

Optional:

- `area` (String) Enable OSPF on this interface. Values: 0 to 4294967295 or an IP address.
- `authentication_md5_keys` (Map of Object) MD5 key id. Map key: 1 to 255. See the [nested schema](#nested--interfaces--authentication_md5_keys).
- `authentication_null` (Boolean) Do not use authentication.
- `authentication_plaintext_password` (String, Sensitive) Plain text password. Value: a text without spaces and with a maximum of 8 characters.
- `bandwidth` (Number) Interface bandwidth (Mbit/s). Value: 1 to 100000.
- `bfd` (Object) Enable Bidirectional Forwarding Detection (BFD). See the [nested schema](#nested--interfaces--bfd).
- `cost` (Number) Interface cost. Value: 1 to 65535.
- `dead_interval` (Number) Interval after which a neighbor is declared dead. Value: 1 to 65535. VyOS default: `40`.
- `hello_interval` (Number) Interval between hello packets. Value: 1 to 65535. VyOS default: `10`.
- `hello_multiplier` (Number) Hello multiplier factor. Value: 1 to 10.
- `ldp_sync` (Object) LDP-IGP synchronization configuration for interface. See the [nested schema](#nested--interfaces--ldp_sync).
- `mtu_ignore` (Boolean) Disable Maximum Transmission Unit (MTU) mismatch detection.
- `network` (String) Network type. Values: `broadcast`, `non-broadcast`, `point-to-multipoint` or `point-to-point`.
- `passive` (Object) Suppress routing updates on an interface. See the [nested schema](#nested--interfaces--passive).
- `priority` (Number) Router priority. Value: 0 to 255. VyOS default: `1`.
- `retransmit_interval` (Number) Interval between retransmitting lost link state advertisements. Value: 1 to 65535. VyOS default: `5`.
- `retransmit_window` (String) Time window for the retransmission in milliseconds. VyOS default: `50`.
- `transmit_delay` (Number) Link state transmit delay. Value: 1 to 65535. VyOS default: `1`.

<a id="nested--interfaces--authentication_md5_keys"></a>
### Nested schema for `interfaces.<key>.authentication_md5_keys.<key>`

Required:

- `md5_key` (String, Sensitive) MD5 authentication type. Value: a text without spaces and with a maximum of 16 characters.

<a id="nested--interfaces--bfd"></a>
### Nested schema for `interfaces.<key>.bfd`

Optional:

- `profile` (String) Use settings from BFD profile.

<a id="nested--interfaces--ldp_sync"></a>
### Nested schema for `interfaces.<key>.ldp_sync`

Optional:

- `disable` (Boolean) Disable instance.
- `holddown` (Number) Hold down timer for LDP-IGP cost restoration. Value: 0 to 10000.

<a id="nested--interfaces--passive"></a>
### Nested schema for `interfaces.<key>.passive`

Optional:

- `disable` (Boolean) Disable instance.

<a id="nested--log_adjacency_changes"></a>
### Nested schema for `log_adjacency_changes`

Optional:

- `detail` (Boolean) Log all state changes.

<a id="nested--neighbors"></a>
### Nested schema for `neighbors.<key>`

Optional:

- `poll_interval` (Number) Dead neighbor polling interval. Value: 1 to 65535. VyOS default: `60`.
- `priority` (Number) Neighbor priority in seconds. Value: 0 to 255. VyOS default: `0`.

<a id="nested--redistribute_babel"></a>
### Nested schema for `redistribute_babel`

Optional:

- `metric` (Number) OSPF default metric. Value: 0 to 16777214.
- `metric_type` (Number) OSPF metric type for default routes. Value: 1 to 2. VyOS default: `2`.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--redistribute_bgp"></a>
### Nested schema for `redistribute_bgp`

Optional:

- `metric` (Number) OSPF default metric. Value: 0 to 16777214.
- `metric_type` (Number) OSPF metric type for default routes. Value: 1 to 2. VyOS default: `2`.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--redistribute_connected"></a>
### Nested schema for `redistribute_connected`

Optional:

- `metric` (Number) OSPF default metric. Value: 0 to 16777214.
- `metric_type` (Number) OSPF metric type for default routes. Value: 1 to 2. VyOS default: `2`.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--redistribute_isis"></a>
### Nested schema for `redistribute_isis`

Optional:

- `metric` (Number) OSPF default metric. Value: 0 to 16777214.
- `metric_type` (Number) OSPF metric type for default routes. Value: 1 to 2. VyOS default: `2`.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--redistribute_kernel"></a>
### Nested schema for `redistribute_kernel`

Optional:

- `metric` (Number) OSPF default metric. Value: 0 to 16777214.
- `metric_type` (Number) OSPF metric type for default routes. Value: 1 to 2. VyOS default: `2`.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--redistribute_nhrp"></a>
### Nested schema for `redistribute_nhrp`

Optional:

- `metric` (Number) Metric of the routes.
- `metric_type` (Number) OSPF metric type: 1 or 2. VyOS default: `2`.
- `route_map` (String) Name of the route map.

<a id="nested--redistribute_rip"></a>
### Nested schema for `redistribute_rip`

Optional:

- `metric` (Number) OSPF default metric. Value: 0 to 16777214.
- `metric_type` (Number) OSPF metric type for default routes. Value: 1 to 2. VyOS default: `2`.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--redistribute_static"></a>
### Nested schema for `redistribute_static`

Optional:

- `metric` (Number) OSPF default metric. Value: 0 to 16777214.
- `metric_type` (Number) OSPF metric type for default routes. Value: 1 to 2. VyOS default: `2`.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--redistribute_table"></a>
### Nested schema for `redistribute_table.<key>`

Optional:

- `metric` (Number) OSPF default metric. Value: 0 to 16777214.
- `metric_type` (Number) OSPF metric type for default routes. Value: 1 to 2. VyOS default: `2`.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--summary_addresses"></a>
### Nested schema for `summary_addresses.<key>`

Optional:

- `no_advertise` (Boolean) Don not advertise summary route.
- `tag` (Number) Router tag. Value: 1 to 4294967295.

## Import

The ID is always `protocols ospf`.

```bash
tofu import vyos_ospf.main 'protocols ospf'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_ospf.main
  id = "protocols ospf"
}
```

## Related documents

- [`vyos_ospfv3`](vyos_ospfv3.md)
- [`vyos_vrf_ospf`](vyos_vrf_ospf.md)
- [`vyos_route_map`](vyos_route_map.md)
