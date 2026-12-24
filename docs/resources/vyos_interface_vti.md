---
page_title: "vyos_interface_vti Resource"
subcategory: "Interfaces"
description: |-
  Makes a virtual tunnel interface (VTI) for a route-based IPsec VPN.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_interface_vti

Makes a virtual tunnel interface (VTI) for a route-based IPsec VPN. The routing table selects the traffic for the VPN.

VyOS path: `interfaces vti {name}`

## Example Usage

```hcl
# The tunnel interface for a route-based IPsec VPN. See vyos_ipsec_site_to_site_peer.
resource "vyos_interface_vti" "site_b" {
  name        = "vti1"
  description = "IPsec to site B"
  addresses   = ["10.0.255.5/30"]
  mtu         = 1400
}
```

## Notes

- The interface is up only while the IPsec peer has a connection.
- Set `options_disable_route_autoinstall = true` in `vyos_ipsec`.

## Schema

### Required

- `name` (String) Virtual Tunnel Interface (XFRM). A change replaces the resource. Value: `vti` and a number, for example `vti0`.

### Optional

- `addresses` (Set of String) IP address. Value: an address with a prefix length, for example `192.0.2.1/24`.
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `disable` (Boolean) Administratively disable interface.
- `ip_adjust_mss` (String) Adjust TCP MSS value. Values: `clamp-mss-to-pmtu` or 536 to 65535.
- `ip_arp_cache_timeout` (Number) ARP cache entry timeout in seconds. Value: 1 to 86400. VyOS default: `30`.
- `ip_disable_arp_filter` (Boolean) Disable ARP filter on this interface.
- `ip_disable_forwarding` (Boolean) Disable IP forwarding on this interface.
- `ip_enable_arp_accept` (Boolean) Enable ARP accept on this interface.
- `ip_enable_arp_announce` (Boolean) Enable ARP announce on this interface.
- `ip_enable_arp_ignore` (Boolean) Enable ARP ignore on this interface.
- `ip_enable_directed_broadcast` (Boolean) Enable directed broadcast forwarding on this interface.
- `ip_enable_proxy_arp` (Boolean) Enable proxy-arp on this interface.
- `ip_proxy_arp_pvlan` (Boolean) Enable private VLAN proxy ARP on this interface.
- `ip_source_validation` (String) Source validation by reversed path (RFC3704). Values: `strict`, `loose` or `disable`.
- `ipv6_accept_dad` (String) Accept Duplicate Address Detection. VyOS default: `1`.
- `ipv6_address_autoconf` (Boolean) Enable acquisition of IPv6 address using stateless autoconfig (SLAAC).
- `ipv6_address_eui64` (Set of String) Prefix for IPv6 address with MAC-based EUI-64. Value: an IPv6 network with the length 64, for example `2001:db8::/64`.
- `ipv6_address_no_default_link_local` (Boolean) Remove the default link-local address from the interface.
- `ipv6_adjust_mss` (String) Adjust TCP MSS value. Values: `clamp-mss-to-pmtu` or 536 to 65535.
- `ipv6_base_reachable_time` (Number) Base reachable time in seconds. Value: 1 to 86400. VyOS default: `30`.
- `ipv6_disable_forwarding` (Boolean) Disable IP forwarding on this interface.
- `ipv6_dup_addr_detect_transmits` (Number) Number of NS messages to send while performing DAD. Value: 0 to 9223372036854775807. VyOS default: `1`.
- `ipv6_source_validation` (String) Source validation by reversed path (RFC3704). Values: `strict`, `loose` or `disable`.
- `mtu` (Number) Maximum Transmission Unit (MTU). Value: 68 to 16000. VyOS default: `1500`.
- `vrf` (String) VRF instance name. Value: a VRF name.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_interface_vti.site_b 'vti1'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_interface_vti.site_b
  id = "vti1"
}
```

## Related documents

- [`vyos_ipsec_site_to_site_peer`](vyos_ipsec_site_to_site_peer.md)
- [`vyos_ipsec`](vyos_ipsec.md)
- [Guide: Site-to-site VPN](../guides/site-to-site-vpn.md)
