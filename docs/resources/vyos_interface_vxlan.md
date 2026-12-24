# vyos_interface_vxlan

<!-- cmd/gen makes this file. Do not change it. -->

Virtual Extensible LAN (VXLAN) Interface.

VyOS path: `interfaces vxlan {name}`

## Import

```bash
tofu import vyos_interface_vxlan.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Virtual Extensible LAN (VXLAN) Interface. A change replaces the resource. Rule: VXLAN interface must be named vxlanN. |
| `addresses` | set of string | IP address. Rule: the VyOS format ip-host. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `disable` | bool | Administratively disable interface. |
| `gpe` | bool | Enable Generic Protocol extension (VXLAN-GPE). |
| `group` | string | Multicast group address for VXLAN interface. |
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
| `ipv6_address_interface_identifier` | string | SLAAC interface identifier. |
| `ipv6_address_no_default_link_local` | bool | Remove the default link-local address from the interface. |
| `ipv6_adjust_mss` | string | Adjust TCP MSS value. Rule: the pattern ^(?:(clamp-mss-to-pmtu))$ or the range 536 to 65535. |
| `ipv6_base_reachable_time` | number | Base reachable time in seconds. Rule: Base reachable time must be between 1 and 86400 seconds. VyOS default: `30`. |
| `ipv6_disable_forwarding` | bool | Disable IP forwarding on this interface. |
| `ipv6_dup_addr_detect_transmits` | number | Number of NS messages to send while performing DAD. Rule: the range 0 to 9223372036854775807. VyOS default: `1`. |
| `ipv6_source_validation` | string | Source validation by reversed path (RFC3704). Rule: the pattern ^(?:(strict\|loose\|disable))$. |
| `mac` | string | Media Access Control (MAC) address. Rule: the VyOS format mac-address. |
| `mtu` | number | Maximum Transmission Unit (MTU). Rule: MTU must be between 1200 and 16000. VyOS default: `1500`. |
| `parameters_external` | bool | Use external control plane. |
| `parameters_ip_df` | string | Usage of the DF (don't Fragment) bit in outgoing packets. Rule: the pattern ^(?:(set\|unset\|inherit))$. VyOS default: `unset`. |
| `parameters_ip_tos` | number | Specifies TOS value to use in outgoing packets. Rule: TOS must be between 0 and 99. VyOS default: `inherit`. |
| `parameters_ip_ttl` | number | Specifies TTL value to use in outgoing packets. Rule: TTL must be between 0 and 255. VyOS default: `16`. |
| `parameters_ipv6_flowlabel` | string | Specifies the flow label to use in outgoing packets. Rule: Must be 'inherit' or a number. |
| `parameters_neighbor_suppress` | bool | Enable neighbor discovery (ARP and ND) suppression. |
| `parameters_nolearning` | bool | Do not add unknown addresses into forwarding database. |
| `parameters_vni_filter` | bool | Enable VNI filter support. |
| `port` | number | Port number used by connection. Rule: Port number must be in range 1 to 65535. VyOS default: `4789`. |
| `remotes` | set of string | Tunnel remote address. Rule: the VyOS format ip-address. |
| `source_address` | string | Source IP address used to initiate connection. Rule: the VyOS format ip-address. |
| `source_interface` | string | Interface used to establish connection. |
| `vlan_to_vni` | map of objects | Configuring VLAN-to-VNI mappings for EVPN-VXLAN. See the section below. |
| `vni` | number | Virtual Network Identifier. Rule: the range 0 to 16777214. |
| `vrf` | string | VRF instance name. Rule: VRF instance name must be 15 characters or less and can not be named as regular network interfaces. A name must starts from a letter. |

### `vlan_to_vni.<key>`

| Attribute | Type | Description |
|---|---|---|
| `description` | string | Description. |
| `vni` | string, required | Virtual Network Identifier. |
