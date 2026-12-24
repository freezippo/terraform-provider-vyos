# vyos_interface_bridge

<!-- cmd/gen makes this file. Do not change it. -->

Bridge Interface.

VyOS path: `interfaces bridge {name}`

## Import

```bash
tofu import vyos_interface_bridge.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Bridge Interface. A change replaces the resource. Rule: Bridge interface must be named brN. |
| `addresses` | set of string | IP address. Rule: the pattern ^(?:(dhcp\|dhcpv6))$ or the VyOS format ip-host. |
| `aging` | number | MAC address aging interval. Rule: the range 0 to 0 or the range 10 to 1000000. VyOS default: `300`. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `dhcp_options_client_id` | string | Identifier used by client to identify itself to the DHCP server. Rule: the pattern ^(?:[-_a-zA-Z0-9.\s]+)$ or the pattern ^(?:([a-fA-F0-9][a-fA-F0-9]:){2,}[a-fA-F0-9][a-fA-F0-9])$. |
| `dhcp_options_default_route_distance` | number | Distance for installed default route. Rule: the range 1 to 255. VyOS default: `210`. |
| `dhcp_options_host_name` | string | Override system host-name sent to DHCP server. Rule: Host-name must be alphanumeric and can contain hyphens. |
| `dhcp_options_mtu` | bool | Use MTU value from DHCP server - ignore interface setting. |
| `dhcp_options_no_default_route` | bool | Do not install default route to system. |
| `dhcp_options_reject` | set of string | IP addresses or subnets from which to reject DHCP leases. Rule: the VyOS format ipv4-address or the VyOS format ipv4-prefix. |
| `dhcp_options_user_class` | string | Identify to the DHCP server, user configurable option. Rule: the pattern ^(?:[-_a-zA-Z0-9.\s]+)$ or the pattern ^(?:([a-fA-F0-9][a-fA-F0-9]:){2,}[a-fA-F0-9][a-fA-F0-9])$. |
| `dhcp_options_vendor_class_id` | string | Identify the vendor client type to the DHCP server. Rule: the pattern ^(?:[-_a-zA-Z0-9.\s]+)$ or the pattern ^(?:([a-fA-F0-9][a-fA-F0-9]:){2,}[a-fA-F0-9][a-fA-F0-9])$. |
| `dhcpv6_options_duid` | string | DHCP unique identifier (DUID) to be sent by client. Rule: Invalid DUID, must be in the format h[[:h]...]. |
| `dhcpv6_options_no_release` | bool | Do not send a release message on client exit. |
| `dhcpv6_options_no_request_dns` | bool |  |
| `dhcpv6_options_no_request_domain_name` | bool |  |
| `dhcpv6_options_parameters_only` | bool | Acquire only config parameters, no address. |
| `dhcpv6_options_pd` | map of objects | DHCPv6 prefix delegation interface statement. Key rule: the range 0 to 9223372036854775807. See the section below. |
| `dhcpv6_options_rapid_commit` | bool | Wait for immediate reply instead of advertisements. |
| `dhcpv6_options_temporary` | bool | IPv6 temporary address. |
| `disable` | bool | Administratively disable interface. |
| `disable_link_detect` | bool | Ignore link state changes. |
| `enable_vlan` | bool | Enable VLAN aware bridge. |
| `forwarding_delay` | number | Forwarding delay. Rule: Forwarding delay must be between 0 and 200 seconds. VyOS default: `14`. |
| `hello_time` | number | Hello packet advertisement interval. Rule: Bridge Hello interval must be between 1 and 10 seconds. VyOS default: `2`. |
| `igmp_querier` | bool | Enable IGMP/MLD querier. |
| `igmp_snooping` | bool | Enable IGMP/MLD snooping. |
| `ip_adjust_mss` | string | Adjust TCP MSS value. Rule: the pattern ^(?:(clamp-mss-to-pmtu))$ or the range 536 to 65535. |
| `ip_arp_cache_timeout` | number | ARP cache entry timeout in seconds. Rule: ARP cache entry timeout must be between 1 and 86400 seconds. VyOS default: `30`. |
| `ip_disable_arp_filter` | bool | Disable ARP filter on this interface. |
| `ip_disable_forwarding` | bool | Disable IP forwarding on this interface. |
| `ip_enable_arp_accept` | bool | Enable ARP accept on this interface. |
| `ip_enable_arp_announce` | bool | Enable ARP announce on this interface. |
| `ip_enable_arp_ignore` | bool | Enable ARP ignore on this interface. |
| `ip_enable_directed_broadcast` | bool | Enable directed broadcast forwarding on this interface. |
| `ip_enable_proxy_arp` | bool | Enable proxy-arp on this interface. |
| `ip_proxy_arp_pvlan` | bool | Enable private VLAN proxy ARP on this interface. |
| `ip_source_validation` | string | Source validation by reversed path (RFC3704). Rule: the pattern ^(?:(strict\|loose\|disable))$. |
| `ipv6_accept_dad` | string | Accept Duplicate Address Detection. VyOS default: `1`. |
| `ipv6_address_autoconf` | bool | Enable acquisition of IPv6 address using stateless autoconfig (SLAAC). |
| `ipv6_address_eui64` | set of string | Prefix for IPv6 address with MAC-based EUI-64. Rule: EUI64 prefix length must be 64. |
| `ipv6_address_interface_identifier` | string |  |
| `ipv6_address_no_default_link_local` | bool | Remove the default link-local address from the interface. |
| `ipv6_adjust_mss` | string | Adjust TCP MSS value. Rule: the pattern ^(?:(clamp-mss-to-pmtu))$ or the range 536 to 65535. |
| `ipv6_base_reachable_time` | number | Base reachable time in seconds. Rule: Base reachable time must be between 1 and 86400 seconds. VyOS default: `30`. |
| `ipv6_disable_forwarding` | bool | Disable IP forwarding on this interface. |
| `ipv6_dup_addr_detect_transmits` | number | Number of NS messages to send while performing DAD. Rule: the range 0 to 9223372036854775807. VyOS default: `1`. |
| `ipv6_source_validation` | string | Source validation by reversed path (RFC3704). Rule: the pattern ^(?:(strict\|loose\|disable))$. |
| `mac` | string | Media Access Control (MAC) address. Rule: the VyOS format mac-address. |
| `max_age` | number | Interval at which neighbor bridges are removed. Rule: Bridge max aging value must be between 1 and 40 seconds. VyOS default: `20`. |
| `members` | map of objects | Member interface name. See the section below. |
| `mtu` | number | Maximum Transmission Unit (MTU). Rule: MTU must be between 68 and 16000. VyOS default: `1500`. |
| `priority` | number | Priority for this bridge. Rule: Bridge priority must be between 0 and 65535 (multiples of 4096). VyOS default: `32768`. |
| `protocol` | string | Protocol used for service VLAN (default: 802.1ad). Rule: Ethertype must be 802.1ad or 802.1q. VyOS default: `802.1q`. |
| `stp` | bool | Enable spanning tree protocol. |
| `vif` | map of objects | Virtual Local Area Network (VLAN) ID. Key rule: VLAN ID must be between 0 and 4094. See the section below. |
| `vrf` | string | VRF instance name. Rule: VRF instance name must be 15 characters or less and can not be named as regular network interfaces. A name must starts from a letter. |

### `dhcpv6_options_pd.<key>`

| Attribute | Type | Description |
|---|---|---|
| `interface` | map of objects | Delegate IPv6 prefix from provider to this interface. See the section below. |
| `length` | number | Request IPv6 prefix length from peer. Rule: the range 32 to 64. VyOS default: `64`. |

### `dhcpv6_options_pd.<key>.interface.<key>`

| Attribute | Type | Description |
|---|---|---|
| `address` | number | Local interface address assigned to interface (default: EUI-64). Rule: the range 0 to 9223372036854775807. |
| `sla_id` | number | Interface site-Level aggregator (SLA). Rule: the range 0 to 65535. |

### `members.<key>`

| Attribute | Type | Description |
|---|---|---|
| `allowed_vlans` | set of string | Specify VLAN id which is allowed in this trunk interface. |
| `bpdu_guard` | bool | Disable the port if it receives an STP packet. |
| `cost` | number | Bridge port cost. Rule: Path cost value must be between 1 and 65535. VyOS default: `100`. |
| `isolated` | bool | Port is isolated (also known as Private-VLAN). |
| `native_vlan` | number | Specify VLAN id which should natively be present on the link. Rule: VLAN ID must be between 1 and 4094. |
| `priority` | number | Bridge port priority. Rule: Port priority value must be between 0 and 63. VyOS default: `32`. |
| `root_guard` | bool | Do not let this port become the root port. |

### `vif.<key>`

| Attribute | Type | Description |
|---|---|---|
| `addresses` | set of string | IP address. Rule: the pattern ^(?:(dhcp\|dhcpv6))$ or the VyOS format ip-host. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `dhcp_options_client_id` | string | Identifier used by client to identify itself to the DHCP server. Rule: the pattern ^(?:[-_a-zA-Z0-9.\s]+)$ or the pattern ^(?:([a-fA-F0-9][a-fA-F0-9]:){2,}[a-fA-F0-9][a-fA-F0-9])$. |
| `dhcp_options_default_route_distance` | number | Distance for installed default route. Rule: the range 1 to 255. VyOS default: `210`. |
| `dhcp_options_host_name` | string | Override system host-name sent to DHCP server. Rule: Host-name must be alphanumeric and can contain hyphens. |
| `dhcp_options_mtu` | bool | Use MTU value from DHCP server - ignore interface setting. |
| `dhcp_options_no_default_route` | bool | Do not install default route to system. |
| `dhcp_options_reject` | set of string | IP addresses or subnets from which to reject DHCP leases. Rule: the VyOS format ipv4-address or the VyOS format ipv4-prefix. |
| `dhcp_options_user_class` | string | Identify to the DHCP server, user configurable option. Rule: the pattern ^(?:[-_a-zA-Z0-9.\s]+)$ or the pattern ^(?:([a-fA-F0-9][a-fA-F0-9]:){2,}[a-fA-F0-9][a-fA-F0-9])$. |
| `dhcp_options_vendor_class_id` | string | Identify the vendor client type to the DHCP server. Rule: the pattern ^(?:[-_a-zA-Z0-9.\s]+)$ or the pattern ^(?:([a-fA-F0-9][a-fA-F0-9]:){2,}[a-fA-F0-9][a-fA-F0-9])$. |
| `dhcpv6_options_duid` | string | DHCP unique identifier (DUID) to be sent by client. Rule: Invalid DUID, must be in the format h[[:h]...]. |
| `dhcpv6_options_no_release` | bool | Do not send a release message on client exit. |
| `dhcpv6_options_no_request_dns` | bool |  |
| `dhcpv6_options_no_request_domain_name` | bool |  |
| `dhcpv6_options_parameters_only` | bool | Acquire only config parameters, no address. |
| `dhcpv6_options_pd` | map of objects | DHCPv6 prefix delegation interface statement. Key rule: the range 0 to 9223372036854775807. See the section below. |
| `dhcpv6_options_rapid_commit` | bool | Wait for immediate reply instead of advertisements. |
| `dhcpv6_options_temporary` | bool | IPv6 temporary address. |
| `disable` | bool | Administratively disable interface. |
| `disable_link_detect` | bool | Ignore link state changes. |
| `egress_qos` | string | VLAN egress QoS. Rule: QoS mapping should be in the format of '0:7 2:3' with numbers 0-9. |
| `ingress_qos` | string | VLAN ingress QoS. Rule: QoS mapping should be in the format of '0:7 2:3' with numbers 0-9. |
| `ip_adjust_mss` | string | Adjust TCP MSS value. Rule: the pattern ^(?:(clamp-mss-to-pmtu))$ or the range 536 to 65535. |
| `ip_arp_cache_timeout` | number | ARP cache entry timeout in seconds. Rule: ARP cache entry timeout must be between 1 and 86400 seconds. VyOS default: `30`. |
| `ip_disable_arp_filter` | bool | Disable ARP filter on this interface. |
| `ip_disable_forwarding` | bool | Disable IP forwarding on this interface. |
| `ip_enable_arp_accept` | bool | Enable ARP accept on this interface. |
| `ip_enable_arp_announce` | bool | Enable ARP announce on this interface. |
| `ip_enable_arp_ignore` | bool | Enable ARP ignore on this interface. |
| `ip_enable_directed_broadcast` | bool | Enable directed broadcast forwarding on this interface. |
| `ip_enable_proxy_arp` | bool | Enable proxy-arp on this interface. |
| `ip_proxy_arp_pvlan` | bool | Enable private VLAN proxy ARP on this interface. |
| `ip_source_validation` | string | Source validation by reversed path (RFC3704). Rule: the pattern ^(?:(strict\|loose\|disable))$. |
| `ipv6_accept_dad` | string | Accept Duplicate Address Detection. VyOS default: `1`. |
| `ipv6_address_autoconf` | bool | Enable acquisition of IPv6 address using stateless autoconfig (SLAAC). |
| `ipv6_address_eui64` | set of string | Prefix for IPv6 address with MAC-based EUI-64. Rule: EUI64 prefix length must be 64. |
| `ipv6_address_interface_identifier` | string |  |
| `ipv6_address_no_default_link_local` | bool | Remove the default link-local address from the interface. |
| `ipv6_adjust_mss` | string | Adjust TCP MSS value. Rule: the pattern ^(?:(clamp-mss-to-pmtu))$ or the range 536 to 65535. |
| `ipv6_base_reachable_time` | number | Base reachable time in seconds. Rule: Base reachable time must be between 1 and 86400 seconds. VyOS default: `30`. |
| `ipv6_disable_forwarding` | bool | Disable IP forwarding on this interface. |
| `ipv6_dup_addr_detect_transmits` | number | Number of NS messages to send while performing DAD. Rule: the range 0 to 9223372036854775807. VyOS default: `1`. |
| `ipv6_source_validation` | string | Source validation by reversed path (RFC3704). Rule: the pattern ^(?:(strict\|loose\|disable))$. |
| `mac` | string | Media Access Control (MAC) address. Rule: the VyOS format mac-address. |
| `mirror_egress` | string | Mirror egress traffic to destination interface. |
| `mirror_ingress` | string | Mirror ingress traffic to destination interface. |
| `mtu` | number | Maximum Transmission Unit (MTU). Rule: MTU must be between 68 and 16000. |
| `vrf` | string | VRF instance name. Rule: VRF instance name must be 15 characters or less and can not be named as regular network interfaces. A name must starts from a letter. |

### `vif.<key>.dhcpv6_options_pd.<key>`

| Attribute | Type | Description |
|---|---|---|
| `interface` | map of objects | Delegate IPv6 prefix from provider to this interface. See the section below. |
| `length` | number | Request IPv6 prefix length from peer. Rule: the range 32 to 64. VyOS default: `64`. |

### `vif.<key>.dhcpv6_options_pd.<key>.interface.<key>`

| Attribute | Type | Description |
|---|---|---|
| `address` | number | Local interface address assigned to interface (default: EUI-64). Rule: the range 0 to 9223372036854775807. |
| `sla_id` | number | Interface site-Level aggregator (SLA). Rule: the range 0 to 65535. |
