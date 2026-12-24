---
page_title: "vyos_interface_dummy Resource"
subcategory: "Interfaces"
description: |-
  Makes an interface that is always up and does not depend on a port.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_interface_dummy

Makes an interface that is always up and does not depend on a port. Use it for addresses of services, router IDs and tests.

VyOS path: `interfaces dummy {name}`

## Example Usage

```hcl
# A stable address that does not depend on a physical port, for example for BGP or for services.
resource "vyos_interface_dummy" "services" {
  name        = "dum0"
  description = "Service addresses"
  addresses   = ["10.255.0.1/32", "2001:db8:ffff::1/128"]
}
```

## Schema

### Required

- `name` (String) Dummy Interface. A change replaces the resource. Value: `dum` and a number, for example `dum0`.

### Optional

- `addresses` (Set of String) IP address. Value: an address with a prefix length, for example `192.0.2.1/24`.
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `disable` (Boolean) Administratively disable interface.
- `ip_disable_forwarding` (Boolean) Disable IP forwarding on this interface.
- `ip_source_validation` (String) Source validation by reversed path (RFC3704). Values: `strict`, `loose` or `disable`.
- `ipv6_address_eui64` (Set of String) Prefix for IPv6 address with MAC-based EUI-64. Value: an IPv6 network with the length 64, for example `2001:db8::/64`.
- `ipv6_address_no_default_link_local` (Boolean) Remove the default link-local address from the interface.
- `ipv6_disable_forwarding` (Boolean) Disable IP forwarding on this interface.
- `mac` (String) MAC address.
- `mtu` (Number) Maximum Transmission Unit (MTU). Value: 68 to 16000. VyOS default: `1500`.
- `vrf` (String) VRF instance name. Value: a VRF name.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_interface_dummy.services 'dum0'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_interface_dummy.services
  id = "dum0"
}
```

## Related documents

- [`vyos_interface_loopback`](vyos_interface_loopback.md)
- [`vyos_bgp`](vyos_bgp.md)
