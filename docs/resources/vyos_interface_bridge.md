---
page_title: "vyos_interface_bridge Resource"
subcategory: "Interfaces"
description: |-
  Connects two or more interfaces to one Ethernet network (layer 2).
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_interface_bridge

Connects two or more interfaces to one Ethernet network (layer 2). The bridge can know VLANs.

VyOS path: `interfaces bridge {name}`

## Example Usage

```hcl
# A bridge that knows VLANs: eth2 is a trunk port, eth3 is an access port for VLAN 10.
resource "vyos_interface_bridge" "lan" {
  name        = "br0"
  description = "LAN bridge"
  enable_vlan = true
  stp         = true

  members = {
    eth2 = { allowed_vlans = ["10", "20"] }
    eth3 = { native_vlan = 10 }
  }

  vif = {
    "10" = { addresses = ["10.0.10.1/24"] }
    "20" = { addresses = ["10.0.20.1/24"] }
  }
}
```

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- The member interfaces. A member must not have an address.

## Notes

- With `enable_vlan = true`, set `allowed_vlans` for a trunk port and `native_vlan` for an access port.
- `vif` contains the VLAN interfaces. The map key is the VLAN ID. Other resources use the name with a dot, for example `eth1.10`.

## Schema

### Required

- `name` (String) Bridge Interface. A change replaces the resource. Value: `br` and a number, for example `br0`.

### Optional

- `addresses` (Set of String) IP address. Values: `dhcp`, `dhcpv6` or an address with a prefix length, for example `192.0.2.1/24`.
- `aging` (Number) MAC address aging interval. Values: 0 to 0 or 10 to 1000000. VyOS default: `300`.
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
- `dhcpv6_options_pd` (Map of Object) DHCPv6 prefix delegation interface statement. Map key: 0 to 9223372036854775807. See the [nested schema](#nested--dhcpv6_options_pd).
- `dhcpv6_options_rapid_commit` (Boolean) Wait for immediate reply instead of advertisements.
- `dhcpv6_options_temporary` (Boolean) IPv6 temporary address.
- `disable` (Boolean) Administratively disable interface.
- `disable_link_detect` (Boolean) Ignore link state changes.
- `enable_vlan` (Boolean) Enable VLAN aware bridge.
- `forwarding_delay` (Number) Forwarding delay. Value: 0 to 200. VyOS default: `14`.
- `hello_time` (Number) Hello packet advertisement interval. Value: 1 to 10. VyOS default: `2`.
- `igmp_querier` (Boolean) Enable IGMP/MLD querier.
- `igmp_snooping` (Boolean) Enable IGMP/MLD snooping.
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
- `max_age` (Number) Interval at which neighbor bridges are removed. Value: 1 to 40. VyOS default: `20`.
- `members` (Map of Object) Member interface name. See the [nested schema](#nested--members).
- `mtu` (Number) Maximum Transmission Unit (MTU). Value: 68 to 16000. VyOS default: `1500`.
- `priority` (Number) Priority for this bridge. Value: 0 to 65535. VyOS default: `32768`.
- `protocol` (String) Protocol used for service VLAN (default: 802.1ad). Values: `802.1q` or `802.1ad`. VyOS default: `802.1q`.
- `stp` (Boolean) Enable spanning tree protocol.
- `vif` (Map of Object) Virtual Local Area Network (VLAN) ID. Map key: 0 to 4094. See the [nested schema](#nested--vif).
- `vrf` (String) VRF instance name. Value: a VRF name.

<a id="nested--dhcpv6_options_pd"></a>
### Nested schema for `dhcpv6_options_pd.<key>`

Optional:

- `interface` (Map of Object) Delegate IPv6 prefix from provider to this interface. See the [nested schema](#nested--dhcpv6_options_pd--interface).
- `length` (Number) Request IPv6 prefix length from peer. Value: 32 to 64. VyOS default: `64`.

<a id="nested--dhcpv6_options_pd--interface"></a>
### Nested schema for `dhcpv6_options_pd.<key>.interface.<key>`

Optional:

- `address` (Number) Local interface address assigned to interface (default: EUI-64). Value: 0 to 9223372036854775807.
- `sla_id` (Number) Interface site-Level aggregator (SLA). Value: 0 to 65535.

<a id="nested--members"></a>
### Nested schema for `members.<key>`

Optional:

- `allowed_vlans` (Set of String) Specify VLAN id which is allowed in this trunk interface.
- `bpdu_guard` (Boolean) Disable the port if it receives an STP packet.
- `cost` (Number) Bridge port cost. Value: 1 to 65535. VyOS default: `100`.
- `isolated` (Boolean) Port is isolated (also known as Private-VLAN).
- `native_vlan` (Number) Specify VLAN id which should natively be present on the link. Value: 1 to 4094.
- `priority` (Number) Bridge port priority. Value: 1 to 63. VyOS default: `32`.
- `root_guard` (Boolean) Do not let this port become the root port.

<a id="nested--vif"></a>
### Nested schema for `vif.<key>`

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
- `dhcpv6_options_pd` (Map of Object) DHCPv6 prefix delegation interface statement. Map key: 0 to 9223372036854775807. See the [nested schema](#nested--vif--dhcpv6_options_pd).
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
- `mirror_egress` (String) Mirror egress traffic to destination interface.
- `mirror_ingress` (String) Mirror ingress traffic to destination interface.
- `mtu` (Number) Maximum Transmission Unit (MTU). Value: 68 to 16000.
- `vrf` (String) VRF instance name. Value: a VRF name.

<a id="nested--vif--dhcpv6_options_pd"></a>
### Nested schema for `vif.<key>.dhcpv6_options_pd.<key>`

Optional:

- `interface` (Map of Object) Delegate IPv6 prefix from provider to this interface. See the [nested schema](#nested--vif--dhcpv6_options_pd--interface).
- `length` (Number) Request IPv6 prefix length from peer. Value: 32 to 64. VyOS default: `64`.

<a id="nested--vif--dhcpv6_options_pd--interface"></a>
### Nested schema for `vif.<key>.dhcpv6_options_pd.<key>.interface.<key>`

Optional:

- `address` (Number) Local interface address assigned to interface (default: EUI-64). Value: 0 to 9223372036854775807.
- `sla_id` (Number) Interface site-Level aggregator (SLA). Value: 0 to 65535.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_interface_bridge.lan 'br0'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_interface_bridge.lan
  id = "br0"
}
```

## Related documents

- [`vyos_interface_vxlan`](vyos_interface_vxlan.md)
- [`vyos_firewall_bridge_forward`](vyos_firewall_bridge_forward.md)
