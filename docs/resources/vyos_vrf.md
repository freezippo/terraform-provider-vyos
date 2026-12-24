---
page_title: "vyos_vrf Resource"
subcategory: "VRF"
description: |-
  Makes a VRF, which is an independent routing instance.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_vrf

Makes a VRF, which is an independent routing instance. The interfaces in it do not see the routes of other VRFs.

VyOS path: `vrf name {name}`

## Example Usage

```hcl
resource "vyos_vrf" "guests" {
  name        = "guests"
  description = "Guest networks"
  table       = 200
}

resource "vyos_interface_ethernet" "guests" {
  name      = "eth2"
  addresses = ["10.0.20.1/24"]
  vrf       = vyos_vrf.guests.name
}
```

## Notes

- VyOS cannot change `table`. To change it, remove the VRF and make it again.
- To change the name, first remove `vrf` from the interfaces and apply. Then change the name. `create_before_destroy` operates only if the new VRF has a different `table`.
- To put an interface in the VRF, set `vrf` in the resource of the interface.
- For a protocol in a VRF that has no resource, use `vyos_config`.

## Schema

### Required

- `name` (String) Virtual Routing and Forwarding instance. A change replaces the resource. Value: a VRF name.
- `table` (Number) Routing table associated with this instance. Value: 100 to 65535.

### Optional

- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `disable` (Boolean) Administratively disable interface.
- `ip_disable_forwarding` (Boolean) Disable IP forwarding on this interface.
- `ip_nht_no_resolve_via_default` (Boolean) Do not resolve via default route.
- `ip_protocol` (Map of Object) Filter routing info exchanged between routing protocol and zebra. Map key: `any`, `babel`, `bgp`, `connected`, `eigrp`, `isis`, `kernel`, `ospf`, `rip`, `static` or `table`. See the [nested schema](#nested--ip_protocol).
- `ipv6_disable_forwarding` (Boolean) Disable IP forwarding on this interface.
- `ipv6_nht_no_resolve_via_default` (Boolean) Do not resolve via default route.
- `ipv6_protocol` (Map of Object) Filter routing info exchanged between routing protocol and zebra. Map key: `any`, `babel`, `bgp`, `connected`, `isis`, `kernel`, `ospfv3`, `ripng`, `static` or `table`. See the [nested schema](#nested--ipv6_protocol).
- `vni` (Number) Virtual Network Identifier. Value: 0 to 16777214.

<a id="nested--ip_protocol"></a>
### Nested schema for `ip_protocol.<key>`

Optional:

- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--ipv6_protocol"></a>
### Nested schema for `ipv6_protocol.<key>`

Optional:

- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_vrf.guests 'guests'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_vrf.guests
  id = "guests"
}
```

## Related documents

- [`vyos_vrf_static_route`](vyos_vrf_static_route.md)
- [`vyos_vrf_bgp`](vyos_vrf_bgp.md)
- [`vyos_vrf_ospf`](vyos_vrf_ospf.md)
