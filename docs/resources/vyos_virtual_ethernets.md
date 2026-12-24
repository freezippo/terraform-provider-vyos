---
page_title: "vyos_virtual_ethernets Resource"
subcategory: "Interfaces"
description: |-
  Makes pairs of virtual Ethernet interfaces.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_virtual_ethernets

Makes pairs of virtual Ethernet interfaces. The two ends of a pair operate as a cable, for example between two VRFs.

VyOS path: `interfaces`

## Example Usage

```hcl
# A cable between the default VRF and the VRF "guests".
resource "vyos_vrf" "guests" {
  name  = "guests"
  table = 200
}

resource "vyos_virtual_ethernets" "main" {
  interfaces = {
    veth10 = { peer_name = "veth11", addresses = ["10.0.254.1/30"] }
    veth11 = { peer_name = "veth10", addresses = ["10.0.254.2/30"], vrf = vyos_vrf.guests.name }
  }
}
```

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- `vyos_vrf`, if you set `vrf`

## Notes

- This resource manages only the attributes below. It ignores all other nodes of the path. The destroy operation removes only these attributes.
- A router has only one resource of this type.
- This resource contains all virtual Ethernet interfaces, because the two ends refer to each other. Write `peer_name` as text.
- VyOS does not change existing pairs. To connect them differently, use new names, or remove the pairs, apply, and add them again.
- If an interface is a bridge member, remove it from the bridge and apply before you remove the pair.
- Use names with the same number of digits. VyOS rejects the removal of `veth1` if `veth10` exists.

## Schema

### Required

- `interfaces` (Map of Object) Virtual Ethernet (veth) Interface. Map key: `veth` and a number, for example `veth0`. See the [nested schema](#nested--interfaces).

<a id="nested--interfaces"></a>
### Nested schema for `interfaces.<key>`

Required:

- `peer_name` (String) Virtual ethernet peer interface name. Value: `veth` and a number, for example `veth0`.

Optional:

- `addresses` (Set of String) IP address. Values: `dhcp`, `dhcpv6` or an address with a prefix length, for example `192.0.2.1/24`.
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `dhcp_options_client_id` (String) Identifier used by client to identify itself to the DHCP server. Values: a text with letters, digits, spaces, `-`, `_` and `.` or hexadecimal bytes, for example `01:23:ab`.
- `dhcp_options_default_route_distance` (Number) Distance for installed default route. Value: 1 to 255. VyOS default: `210`.
- `dhcp_options_host_name` (String) Override system host-name sent to DHCP server. Value: a host name with letters, digits, `-` and `.`.
- `dhcp_options_mtu` (Boolean) Use MTU value from DHCP server - ignore interface setting.
- `dhcp_options_no_default_route` (Boolean) Do not install default route to system.
- `dhcp_options_reject` (Set of String) IP addresses or subnets from which to reject DHCP leases. Values: an IPv4 address or an IPv4 network, for example `192.0.2.0/24`.
- `dhcp_options_user_class` (String) Identify to the DHCP server, user configurable option. Values: a text with letters, digits, spaces, `-`, `_` and `.` or hexadecimal bytes, for example `01:23:ab`.
- `dhcp_options_vendor_class_id` (String) Identify the vendor client type to the DHCP server. Values: a text with letters, digits, spaces, `-`, `_` and `.` or hexadecimal bytes, for example `01:23:ab`.
- `dhcpv6_options_duid` (String) DHCP unique identifier (DUID) to be sent by client. Value: a DUID in hexadecimal bytes, for example `00:01:00:01:12:34:56:78`.
- `dhcpv6_options_no_release` (Boolean) Do not send a release message on client exit.
- `dhcpv6_options_no_request_dns` (Boolean) Do not request DNS servers.
- `dhcpv6_options_no_request_domain_name` (Boolean) Do not request the domain name.
- `dhcpv6_options_parameters_only` (Boolean) Acquire only config parameters, no address.
- `dhcpv6_options_pd` (Map of Object) DHCPv6 prefix delegation interface statement. Map key: 0 to 9223372036854775807. See the [nested schema](#nested--interfaces--dhcpv6_options_pd).
- `dhcpv6_options_rapid_commit` (Boolean) Wait for immediate reply instead of advertisements.
- `dhcpv6_options_temporary` (Boolean) IPv6 temporary address.
- `disable` (Boolean) Administratively disable interface.
- `mtu` (String) Maximum transmission unit (MTU). VyOS default: `1500`.
- `netns` (String) Network namespace name.
- `vif` (Map of Object) Virtual Local Area Network (VLAN) ID. Map key: 0 to 4094. See the [nested schema](#nested--interfaces--vif).
- `vrf` (String) VRF instance name. Value: a VRF name.

<a id="nested--interfaces--dhcpv6_options_pd"></a>
### Nested schema for `interfaces.<key>.dhcpv6_options_pd.<key>`

Optional:

- `interface` (Map of Object) Delegate IPv6 prefix from provider to this interface. See the [nested schema](#nested--interfaces--dhcpv6_options_pd--interface).
- `length` (Number) Request IPv6 prefix length from peer. Value: 32 to 64. VyOS default: `64`.

<a id="nested--interfaces--dhcpv6_options_pd--interface"></a>
### Nested schema for `interfaces.<key>.dhcpv6_options_pd.<key>.interface.<key>`

Optional:

- `address` (Number) Local interface address assigned to interface (default: EUI-64). Value: 0 to 9223372036854775807.
- `sla_id` (Number) Interface site-Level aggregator (SLA). Value: 0 to 65535.

<a id="nested--interfaces--vif"></a>
### Nested schema for `interfaces.<key>.vif.<key>`

Optional:

- `addresses` (Set of String) IP address. Values: `dhcp`, `dhcpv6` or an address with a prefix length, for example `192.0.2.1/24`.
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `dhcp_options_client_id` (String) Identifier used by client to identify itself to the DHCP server. Values: a text with letters, digits, spaces, `-`, `_` and `.` or hexadecimal bytes, for example `01:23:ab`.
- `dhcp_options_default_route_distance` (Number) Distance for installed default route. Value: 1 to 255. VyOS default: `210`.
- `dhcp_options_host_name` (String) Override system host-name sent to DHCP server. Value: a host name with letters, digits, `-` and `.`.
- `dhcp_options_mtu` (Boolean) Use MTU value from DHCP server - ignore interface setting.
- `dhcp_options_no_default_route` (Boolean) Do not install default route to system.
- `dhcp_options_reject` (Set of String) IP addresses or subnets from which to reject DHCP leases. Values: an IPv4 address or an IPv4 network, for example `192.0.2.0/24`.
- `dhcp_options_user_class` (String) Identify to the DHCP server, user configurable option. Values: a text with letters, digits, spaces, `-`, `_` and `.` or hexadecimal bytes, for example `01:23:ab`.
- `dhcp_options_vendor_class_id` (String) Identify the vendor client type to the DHCP server. Values: a text with letters, digits, spaces, `-`, `_` and `.` or hexadecimal bytes, for example `01:23:ab`.
- `dhcpv6_options_duid` (String) DHCP unique identifier (DUID) to be sent by client. Value: a DUID in hexadecimal bytes, for example `00:01:00:01:12:34:56:78`.
- `dhcpv6_options_no_release` (Boolean) Do not send a release message on client exit.
- `dhcpv6_options_no_request_dns` (Boolean) Do not request DNS servers.
- `dhcpv6_options_no_request_domain_name` (Boolean) Do not request the domain name.
- `dhcpv6_options_parameters_only` (Boolean) Acquire only config parameters, no address.
- `dhcpv6_options_pd` (Map of Object) DHCPv6 prefix delegation interface statement. Map key: 0 to 9223372036854775807. See the [nested schema](#nested--interfaces--vif--dhcpv6_options_pd).
- `dhcpv6_options_rapid_commit` (Boolean) Wait for immediate reply instead of advertisements.
- `dhcpv6_options_temporary` (Boolean) IPv6 temporary address.
- `disable` (Boolean) Administratively disable interface.
- `disable_link_detect` (Boolean) Ignore link state changes.
- `egress_qos` (String) VLAN egress QoS. Value: a mapping of the priorities, for example `0:7 2:3`.
- `ingress_qos` (String) VLAN ingress QoS. Value: a mapping of the priorities, for example `0:7 2:3`.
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
- `ipv6_address_interface_identifier` (String) Interface identifier for the address from SLAAC.
- `ipv6_address_no_default_link_local` (Boolean) Remove the default link-local address from the interface.
- `ipv6_adjust_mss` (String) Adjust TCP MSS value. Values: `clamp-mss-to-pmtu` or 536 to 65535.
- `ipv6_base_reachable_time` (Number) Base reachable time in seconds. Value: 1 to 86400. VyOS default: `30`.
- `ipv6_disable_forwarding` (Boolean) Disable IP forwarding on this interface.
- `ipv6_dup_addr_detect_transmits` (Number) Number of NS messages to send while performing DAD. Value: 0 to 9223372036854775807. VyOS default: `1`.
- `ipv6_source_validation` (String) Source validation by reversed path (RFC3704). Values: `strict`, `loose` or `disable`.
- `mac` (String) Media Access Control (MAC) address. Value: a MAC address.
- `mtu` (Number) Maximum Transmission Unit (MTU). Value: 68 to 16000.
- `vrf` (String) VRF instance name. Value: a VRF name.

<a id="nested--interfaces--vif--dhcpv6_options_pd"></a>
### Nested schema for `interfaces.<key>.vif.<key>.dhcpv6_options_pd.<key>`

Optional:

- `interface` (Map of Object) Delegate IPv6 prefix from provider to this interface. See the [nested schema](#nested--interfaces--vif--dhcpv6_options_pd--interface).
- `length` (Number) Request IPv6 prefix length from peer. Value: 32 to 64. VyOS default: `64`.

<a id="nested--interfaces--vif--dhcpv6_options_pd--interface"></a>
### Nested schema for `interfaces.<key>.vif.<key>.dhcpv6_options_pd.<key>.interface.<key>`

Optional:

- `address` (Number) Local interface address assigned to interface (default: EUI-64). Value: 0 to 9223372036854775807.
- `sla_id` (Number) Interface site-Level aggregator (SLA). Value: 0 to 65535.

## Import

The ID is always `interfaces`.

```bash
tofu import vyos_virtual_ethernets.main 'interfaces'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_virtual_ethernets.main
  id = "interfaces"
}
```

## Related documents

- [`vyos_vrf`](vyos_vrf.md)
- [`vyos_interface_bridge`](vyos_interface_bridge.md)
