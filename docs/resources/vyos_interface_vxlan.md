---
page_title: "vyos_interface_vxlan Resource"
subcategory: "Interfaces"
description: |-
  Makes a VXLAN interface.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_interface_vxlan

Makes a VXLAN interface. It transports an Ethernet network through an IP network.

VyOS path: `interfaces vxlan {name}`

## Example Usage

```hcl
# A VXLAN segment between two routers, with static remote addresses.
resource "vyos_interface_vxlan" "servers" {
  name           = "vxlan100"
  description    = "Servers at the two sites"
  vni            = 100
  source_address = "10.255.0.1"
  remotes        = ["10.255.0.2"]
  mtu            = 1450
}
```

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- An interface with the address in `source_address`

## Notes

- To connect local ports to the VXLAN, make a bridge with the VXLAN interface and the ports.
- VXLAN adds 50 bytes to each packet on IPv4. Set `mtu` accordingly.
- The traffic has no encryption.

## Schema

### Required

- `name` (String) Virtual Extensible LAN (VXLAN) Interface. A change replaces the resource. Value: `vxlan` and a number, for example `vxlan0`.

### Optional

- `addresses` (Set of String) IP address. Value: an address with a prefix length, for example `192.0.2.1/24`.
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `disable` (Boolean) Administratively disable interface.
- `gpe` (Boolean) Enable Generic Protocol extension (VXLAN-GPE).
- `group` (String) Multicast group address for VXLAN interface.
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
- `ipv6_address_interface_identifier` (String) SLAAC interface identifier.
- `ipv6_address_no_default_link_local` (Boolean) Remove the default link-local address from the interface.
- `ipv6_adjust_mss` (String) Adjust TCP MSS value. Values: `clamp-mss-to-pmtu` or 536 to 65535.
- `ipv6_base_reachable_time` (Number) Base reachable time in seconds. Value: 1 to 86400. VyOS default: `30`.
- `ipv6_disable_forwarding` (Boolean) Disable IP forwarding on this interface.
- `ipv6_dup_addr_detect_transmits` (Number) Number of NS messages to send while performing DAD. Value: 0 to 9223372036854775807. VyOS default: `1`.
- `ipv6_source_validation` (String) Source validation by reversed path (RFC3704). Values: `strict`, `loose` or `disable`.
- `mac` (String) Media Access Control (MAC) address. Value: a MAC address.
- `mtu` (Number) Maximum Transmission Unit (MTU). Value: 1200 to 16000. VyOS default: `1500`.
- `parameters_external` (Boolean) Use external control plane.
- `parameters_ip_df` (String) Usage of the DF (don't Fragment) bit in outgoing packets. Values: `set`, `unset` or `inherit`. VyOS default: `unset`.
- `parameters_ip_tos` (Number) Specifies TOS value to use in outgoing packets. Value: 0 to 99. VyOS default: `inherit`.
- `parameters_ip_ttl` (Number) Specifies TTL value to use in outgoing packets. Value: 0 to 255. VyOS default: `16`.
- `parameters_ipv6_flowlabel` (String) Specifies the flow label to use in outgoing packets. Rule: Must be 'inherit' or a number.
- `parameters_neighbor_suppress` (Boolean) Enable neighbor discovery (ARP and ND) suppression.
- `parameters_nolearning` (Boolean) Do not add unknown addresses into forwarding database.
- `parameters_vni_filter` (Boolean) Enable VNI filter support.
- `port` (Number) Port number used by connection. Value: 1 to 65535. VyOS default: `4789`.
- `remotes` (Set of String) Tunnel remote address. Value: an IP address.
- `source_address` (String) Source IP address used to initiate connection. Value: an IP address.
- `source_interface` (String) Interface used to establish connection.
- `vlan_to_vni` (Map of Object) Configuring VLAN-to-VNI mappings for EVPN-VXLAN. See the [nested schema](#nested--vlan_to_vni).
- `vni` (Number) Virtual Network Identifier. Value: 0 to 16777214.
- `vrf` (String) VRF instance name. Value: a VRF name.

<a id="nested--vlan_to_vni"></a>
### Nested schema for `vlan_to_vni.<key>`

Required:

- `vni` (String) Virtual Network Identifier.

Optional:

- `description` (String) Description.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_interface_vxlan.servers 'vxlan100'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_interface_vxlan.servers
  id = "vxlan100"
}
```

## Related documents

- [`vyos_interface_bridge`](vyos_interface_bridge.md)
