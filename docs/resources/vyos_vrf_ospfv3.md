---
page_title: "vyos_vrf_ospfv3 Resource"
subcategory: "VRF"
description: |-
  Configures OSPFv3 for IPv6 in a VRF.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_vrf_ospfv3

Configures OSPFv3 for IPv6 in a VRF.

VyOS path: `vrf name {vrf} protocols ospfv3`

## Example Usage

```hcl
resource "vyos_vrf" "customer" {
  name  = "customer-a"
  table = 201
}

resource "vyos_interface_ethernet" "customer" {
  name      = "eth2"
  addresses = ["2001:db8:30::1/64"]
  vrf       = vyos_vrf.customer.name
}

resource "vyos_vrf_ospfv3" "customer" {
  vrf                  = vyos_vrf.customer.name
  parameters_router_id = "10.0.30.1"
  interfaces           = { (vyos_interface_ethernet.customer.name) = { area = "0" } }
}
```

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- `vyos_vrf`, and the interfaces in it

## Schema

### Required

- `vrf` (String) Virtual Routing and Forwarding instance. A change replaces the resource. Value: a VRF name.

### Optional

- `areas` (Map of Object) OSPFv3 Area. Map key: 0 to 4294967295 or an IP address. See the [nested schema](#nested--areas).
- `auto_cost_reference_bandwidth` (Number) Reference bandwidth method to assign cost. Value: 1 to 4294967. VyOS default: `100`.
- `default_information_originate` (Object) Distribute a default route. See the [nested schema](#nested--default_information_originate).
- `distance_global` (Number) Administrative distance. Value: 1 to 255.
- `distance_ospfv3_external` (Number) Distance for external routes. Value: 1 to 255.
- `distance_ospfv3_inter_area` (Number) Distance for inter-area routes. Value: 1 to 255.
- `distance_ospfv3_intra_area` (Number) Distance for intra-area routes. Value: 1 to 255.
- `graceful_restart` (Object) Graceful Restart. See the [nested schema](#nested--graceful_restart).
- `interfaces` (Map of Object) Enable routing on an IPv6 interface. See the [nested schema](#nested--interfaces).
- `log_adjacency_changes` (Object) Log adjacency state changes. See the [nested schema](#nested--log_adjacency_changes).
- `parameters_router_id` (String) Override default router identifier. Value: an IPv4 address.
- `redistribute_babel` (Object) Redistribute Babel routes. See the [nested schema](#nested--redistribute_babel).
- `redistribute_bgp` (Object) Redistribute BGP routes. See the [nested schema](#nested--redistribute_bgp).
- `redistribute_connected` (Object) Redistribute connected routes. See the [nested schema](#nested--redistribute_connected).
- `redistribute_isis` (Object) Redistribute IS-IS routes. See the [nested schema](#nested--redistribute_isis).
- `redistribute_kernel` (Object) Redistribute kernel routes. See the [nested schema](#nested--redistribute_kernel).
- `redistribute_ripng` (Object) Redistribute RIPNG routes. See the [nested schema](#nested--redistribute_ripng).
- `redistribute_static` (Object) Redistribute static routes. See the [nested schema](#nested--redistribute_static).

<a id="nested--areas"></a>
### Nested schema for `areas.<key>`

Optional:

- `area_type_nssa` (Object) NSSA OSPFv3 area. See the [nested schema](#nested--areas--area_type_nssa).
- `area_type_stub` (Object) Stub OSPFv3 area. See the [nested schema](#nested--areas--area_type_stub).
- `export_list` (String) Name of export-list.
- `import_list` (String) Name of import-list.
- `ranges` (Map of Object) Specify IPv6 prefix (border routers only). Map key: an IPv6 network, for example `2001:db8::/32`. See the [nested schema](#nested--areas--ranges).

<a id="nested--areas--area_type_nssa"></a>
### Nested schema for `areas.<key>.area_type_nssa`

Optional:

- `default_information_originate` (Boolean) Originate Type 7 default into NSSA area.
- `no_summary` (Boolean) Do not inject inter-area routes into the stub.

<a id="nested--areas--area_type_stub"></a>
### Nested schema for `areas.<key>.area_type_stub`

Optional:

- `no_summary` (Boolean) Do not inject inter-area routes into the stub.

<a id="nested--areas--ranges"></a>
### Nested schema for `areas.<key>.ranges.<key>`

Optional:

- `advertise` (Boolean) Advertise this range.
- `not_advertise` (Boolean) Do not advertise this range.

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
- `helper_lsa_check_disable` (Boolean) Disable strict LSA check.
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
- `bfd` (Object) Enable Bidirectional Forwarding Detection (BFD). See the [nested schema](#nested--interfaces--bfd).
- `cost` (Number) Interface cost. Value: 1 to 65535.
- `dead_interval` (Number) Interval after which a neighbor is declared dead. Value: 1 to 65535. VyOS default: `40`.
- `hello_interval` (Number) Interval between hello packets. Value: 1 to 65535. VyOS default: `10`.
- `ifmtu` (Number) Interface MTU. Value: 1 to 65535.
- `instance_id` (Number) Instance ID. Value: 0 to 255. VyOS default: `0`.
- `mtu_ignore` (Boolean) Disable Maximum Transmission Unit (MTU) mismatch detection.
- `network` (String) Network type. Values: `broadcast` or `point-to-point`.
- `passive` (Boolean) Configure passive mode for interface.
- `priority` (Number) Router priority. Value: 0 to 255. VyOS default: `1`.
- `retransmit_interval` (Number) Interval between retransmitting lost link state advertisements. Value: 1 to 65535. VyOS default: `5`.
- `transmit_delay` (Number) Link state transmit delay. Value: 1 to 65535. VyOS default: `1`.

<a id="nested--interfaces--bfd"></a>
### Nested schema for `interfaces.<key>.bfd`

Optional:

- `profile` (String) Use settings from BFD profile.

<a id="nested--log_adjacency_changes"></a>
### Nested schema for `log_adjacency_changes`

Optional:

- `detail` (Boolean) Log all state changes.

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

<a id="nested--redistribute_ripng"></a>
### Nested schema for `redistribute_ripng`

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

## Import

The ID is the value of `vrf`.

```bash
tofu import vyos_vrf_ospfv3.customer 'customer-a'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_vrf_ospfv3.customer
  id = "customer-a"
}
```

## Related documents

- [`vyos_vrf`](vyos_vrf.md)
- [`vyos_ospfv3`](vyos_ospfv3.md)
