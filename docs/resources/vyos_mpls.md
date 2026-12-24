---
page_title: "vyos_mpls Resource"
subcategory: "Dynamic routing"
description: |-
  Configures MPLS and the label distribution protocol (LDP).
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_mpls

Configures MPLS and the label distribution protocol (LDP).

VyOS path: `protocols mpls`

## Example Usage

```hcl
# LDP on the interfaces to the other core routers.
resource "vyos_mpls" "core" {
  interfaces                           = ["eth2", "eth3"]
  ldp_router_id                        = "10.255.255.1"
  ldp_discovery_transport_ipv4_address = "10.255.255.1"
  ldp_interfaces                       = { eth2 = {}, eth3 = {} }
  ldp_neighbor                         = { "10.255.255.2" = { password = var.ldp_password } }
}
```

Declare `var.ldp_password` as an input variable with `sensitive = true`. Do not write secrets in the configuration.

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- The interfaces, and a routing protocol that announces the router IDs

## Notes

- A router has only one resource of this type.
- Set `interfaces` and also `ldp_interfaces`. The first starts MPLS on the interface, the second starts LDP.

## Schema

### Optional

- `interfaces` (Set of String) Interface to use.
- `ldp_allocation_ipv4_access_list` (Number) Access-list number. Value: 1 to 2699.
- `ldp_allocation_ipv6_access_list6` (Number) Access-list6 number. Value: 1 to 2699.
- `ldp_discovery_hello_ipv4_holdtime` (Number) Hello IPv4 hold time. Value: 1 to 65535.
- `ldp_discovery_hello_ipv4_interval` (Number) Hello IPv4 interval. Value: 1 to 65535.
- `ldp_discovery_hello_ipv6_holdtime` (Number) Hello IPv6 hold time. Value: 1 to 65535.
- `ldp_discovery_hello_ipv6_interval` (Number) Hello IPv6 interval. Value: 1 to 65535.
- `ldp_discovery_session_ipv4_holdtime` (Number) Session IPv4 hold time. Value: 15 to 65535.
- `ldp_discovery_session_ipv6_holdtime` (Number) Session IPv6 hold time. Value: 15 to 65535.
- `ldp_discovery_transport_ipv4_address` (String) Transport IPv4 address. Value: an IPv4 address.
- `ldp_discovery_transport_ipv6_address` (String) Transport IPv6 address. Value: an IPv6 address.
- `ldp_export_ipv4_explicit_null` (Boolean) Explicit-Null Label.
- `ldp_export_ipv4_export_filter_filter_access_list` (Number) Access-list number to apply FEC filtering. Value: 1 to 2699.
- `ldp_export_ipv4_export_filter_neighbor_access_list` (Number) Access-list number for IPv4 neighbor selection to apply filtering. Value: 1 to 2699.
- `ldp_export_ipv6_explicit_null` (Boolean) Explicit-Null Label.
- `ldp_export_ipv6_export_filter_filter_access_list6` (Number) Access-list6 number to apply FEC filtering. Value: 1 to 2699.
- `ldp_export_ipv6_export_filter_neighbor_access_list6` (Number) Access-list6 number for IPv6 neighbor selection to apply filtering. Value: 1 to 2699.
- `ldp_import_ipv4_import_filter_filter_access_list` (Number) Access-list number to apply FEC filtering. Value: 1 to 2699.
- `ldp_import_ipv4_import_filter_neighbor_access_list` (Number) Access-list number for IPv4 neighbor selection to apply filtering. Value: 1 to 2699.
- `ldp_import_ipv6_import_filter_filter_access_list6` (Number) Access-list6 number to apply FEC filtering. Value: 1 to 2699.
- `ldp_import_ipv6_import_filter_neighbor_access_list6` (Number) Access-list6 number for IPv6 neighbor selection to apply filtering. Value: 1 to 2699.
- `ldp_interfaces` (Map of Object) Interface to use. See the [nested schema](#nested--ldp_interfaces).
- `ldp_neighbor` (Map of Object) LDP neighbor parameters. Map key: an IPv4 address. See the [nested schema](#nested--ldp_neighbor).
- `ldp_parameters_cisco_interop_tlv` (Boolean) Enable Cisco non-compliant format capability TLV.
- `ldp_parameters_ordered_control` (Boolean) Enable LDP ordered label distribution control mode.
- `ldp_parameters_transport_prefer_ipv4` (Boolean) Prefer IPv4 for TCP peer transport connection.
- `ldp_router_id` (String) Override default router identifier. Value: an IPv4 address.
- `ldp_targeted_neighbor_ipv4_addresses` (Set of String) Neighbor/session address. Value: an IPv4 address.
- `ldp_targeted_neighbor_ipv4_enable` (Boolean) Accept and respond to targeted hellos.
- `ldp_targeted_neighbor_ipv4_hello_holdtime` (Number) Hello hold time. Value: 1 to 65535.
- `ldp_targeted_neighbor_ipv4_hello_interval` (Number) Hello interval. Value: 1 to 65535.
- `ldp_targeted_neighbor_ipv6_addresses` (Set of String) Neighbor/session address. Value: an IPv6 address.
- `ldp_targeted_neighbor_ipv6_enable` (Boolean) Accept and respond to targeted hellos.
- `ldp_targeted_neighbor_ipv6_hello_holdtime` (Number) Hello hold time. Value: 1 to 65535.
- `ldp_targeted_neighbor_ipv6_hello_interval` (Number) Hello interval. Value: 1 to 65535.
- `parameters_maximum_ttl` (Number) Maximum TTL for MPLS packets. Value: 1 to 255.
- `parameters_no_propagate_ttl` (Boolean) Disable copy of IP TTL to MPLS TTL.

<a id="nested--ldp_interfaces"></a>
### Nested schema for `ldp_interfaces.<key>`

Optional:

- `disable_establish_hello` (Boolean) Disable response to hello packet with an additional hello LDP packet.

<a id="nested--ldp_neighbor"></a>
### Nested schema for `ldp_neighbor.<key>`

Optional:

- `password` (String, Sensitive) Neighbor password.
- `session_holdtime` (Number) Session IPv4 hold time. Value: 15 to 65535.
- `ttl_security` (String) Neighbor TTL security.

## Import

The ID is always `protocols mpls`.

```bash
tofu import vyos_mpls.core 'protocols mpls'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_mpls.core
  id = "protocols mpls"
}
```

## Related documents

- [`vyos_isis`](vyos_isis.md)
- [`vyos_ospf`](vyos_ospf.md)
