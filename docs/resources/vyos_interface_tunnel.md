---
page_title: "vyos_interface_tunnel Resource"
subcategory: "Interfaces"
description: |-
  Makes a tunnel without encryption, for example GRE, IPIP, SIT or ERSPAN.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_interface_tunnel

Makes a tunnel without encryption, for example GRE, IPIP, SIT or ERSPAN.

VyOS path: `interfaces tunnel {name}`

## Example Usage

```hcl
# A GRE tunnel to a different site.
resource "vyos_interface_tunnel" "site_b" {
  name              = "tun0"
  description       = "Site B"
  encapsulation     = "gre"
  source_address    = "203.0.113.2"
  remote            = "198.51.100.2"
  addresses         = ["10.0.255.1/30"]
  mtu               = 1400
  parameters_ip_key = 10
}
```

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- An interface with the address in `source_address`

## Notes

- A tunnel makes the maximum packet size smaller. Set `mtu`, or set `ip_adjust_mss` to correct the TCP connections.
- The traffic has no encryption. For traffic through the internet, use WireGuard or IPsec.

## Schema

### Required

- `encapsulation` (String) Encapsulation of this tunnel interface. Values: `erspan`, `gre`, `gretap`, `ip6erspan`, `ip6gre`, `ip6gretap`, `ip6ip6`, `ipip`, `ipip6` or `sit`.
- `name` (String) Tunnel interface. A change replaces the resource. Value: `tun` and a number, for example `tun0`.

### Optional

- `addresses` (Set of String) IP address. Value: an address with a prefix length, for example `192.0.2.1/24`.
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `disable` (Boolean) Administratively disable interface.
- `disable_link_detect` (Boolean) Ignore link state changes.
- `enable_multicast` (Boolean) Enable multicast operation over tunnel.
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
- `mtu` (Number) Maximum Transmission Unit (MTU). Value: 68 to 16000. VyOS default: `1476`.
- `parameters_erspan_direction` (String) Mirrored traffic direction. Values: `ingress` or `egress`.
- `parameters_erspan_hw_id` (Number) Unique identifier of an ERSPAN engine within a system. Value: 0 to 1048575.
- `parameters_erspan_index` (Number) ERSPAN version 1 index field. Value: 0 to 63.
- `parameters_erspan_version` (Number) Protocol version. Value: 1 to 2. VyOS default: `1`.
- `parameters_ip_ignore_df` (Boolean) Ignore the DF (don't fragment) bit.
- `parameters_ip_key` (Number) Tunnel key (only GRE tunnels). Value: 0 to 4294967295.
- `parameters_ip_no_pmtu_discovery` (Boolean) Disable path MTU discovery.
- `parameters_ip_tos` (Number) Specifies TOS value to use in outgoing packets. Value: 0 to 99. VyOS default: `inherit`.
- `parameters_ip_ttl` (Number) Specifies TTL value to use in outgoing packets. Value: 0 to 255. VyOS default: `64`.
- `parameters_ipv6_encaplimit` (String) Set fixed encapsulation limit. Values: `none` or 0 to 255. VyOS default: `4`.
- `parameters_ipv6_flowlabel` (String) Specifies the flow label to use in outgoing packets. Rule: Must be 'inherit' or a number.
- `parameters_ipv6_hoplimit` (Number) Hoplimit. Value: 0 to 255. VyOS default: `64`.
- `parameters_ipv6_tclass` (String) Traffic class (Tclass). Rule: Must be 'inherit' or a number. VyOS default: `inherit`.
- `remote` (String) Tunnel remote address. Value: an IP address.
- `sixrd_prefix` (String) 6rd network prefix. Value: an IPv6 network, for example `2001:db8::/32`.
- `sixrd_relay_prefix` (String) 6rd relay prefix. Value: an IPv4 network, for example `192.0.2.0/24`.
- `source_address` (String) Source IP address used to initiate connection. Value: an IP address.
- `source_interface` (String) Interface used to establish connection.
- `vrf` (String) VRF instance name. Value: a VRF name.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_interface_tunnel.site_b 'tun0'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_interface_tunnel.site_b
  id = "tun0"
}
```

## Related documents

- [`vyos_interface_wireguard`](vyos_interface_wireguard.md)
- [`vyos_interface_vti`](vyos_interface_vti.md)
