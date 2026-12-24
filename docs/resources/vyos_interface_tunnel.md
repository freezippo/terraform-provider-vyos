# vyos_interface_tunnel

<!-- cmd/gen makes this file. Do not change it. -->

Tunnel interface.

VyOS path: `interfaces tunnel {name}`

## Import

```bash
tofu import vyos_interface_tunnel.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Tunnel interface. A change replaces the resource. Rule: tunnel interface must be named tunN. |
| `addresses` | set of string | IP address. Rule: the VyOS format ip-host. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `disable` | bool | Administratively disable interface. |
| `disable_link_detect` | bool | Ignore link state changes. |
| `enable_multicast` | bool | Enable multicast operation over tunnel. |
| `encapsulation` | string, required | Encapsulation of this tunnel interface. Rule: Invalid encapsulation, must be one of: erspan, gre, gretap, ip6erspan, ip6gre, ip6gretap, ipip, sit, ipip6 or ip6ip6. |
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
| `ipv6_address_no_default_link_local` | bool | Remove the default link-local address from the interface. |
| `ipv6_adjust_mss` | string | Adjust TCP MSS value. Rule: the pattern ^(?:(clamp-mss-to-pmtu))$ or the range 536 to 65535. |
| `ipv6_base_reachable_time` | number | Base reachable time in seconds. Rule: Base reachable time must be between 1 and 86400 seconds. VyOS default: `30`. |
| `ipv6_disable_forwarding` | bool | Disable IP forwarding on this interface. |
| `ipv6_dup_addr_detect_transmits` | number | Number of NS messages to send while performing DAD. Rule: the range 0 to 9223372036854775807. VyOS default: `1`. |
| `ipv6_source_validation` | string | Source validation by reversed path (RFC3704). Rule: the pattern ^(?:(strict\|loose\|disable))$. |
| `mtu` | number | Maximum Transmission Unit (MTU). Rule: MTU must be between 68 and 16000. VyOS default: `1476`. |
| `parameters_erspan_direction` | string | Mirrored traffic direction. Rule: the pattern ^(?:(ingress\|egress))$. |
| `parameters_erspan_hw_id` | number | Unique identifier of an ERSPAN engine within a system. Rule: the range 0 to 1048575. |
| `parameters_erspan_index` | number | ERSPAN version 1 index field. Rule: the range 0 to 63. |
| `parameters_erspan_version` | number | Protocol version. Rule: the range 1 to 2. VyOS default: `1`. |
| `parameters_ip_ignore_df` | bool | Ignore the DF (don't fragment) bit. |
| `parameters_ip_key` | number | Tunnel key (only GRE tunnels). Rule: key must be between 0-4294967295. |
| `parameters_ip_no_pmtu_discovery` | bool | Disable path MTU discovery. |
| `parameters_ip_tos` | number | Specifies TOS value to use in outgoing packets. Rule: TOS must be between 0 and 99. VyOS default: `inherit`. |
| `parameters_ip_ttl` | number | Specifies TTL value to use in outgoing packets. Rule: TTL must be between 0 and 255. VyOS default: `64`. |
| `parameters_ipv6_encaplimit` | string | Set fixed encapsulation limit. Rule: Tunnel encaplimit must be 0-255 or none. VyOS default: `4`. |
| `parameters_ipv6_flowlabel` | string | Specifies the flow label to use in outgoing packets. Rule: Must be 'inherit' or a number. |
| `parameters_ipv6_hoplimit` | number | Hoplimit. Rule: hop limit must be between 0-255. VyOS default: `64`. |
| `parameters_ipv6_tclass` | string | Traffic class (Tclass). Rule: Must be 'inherit' or a number. VyOS default: `inherit`. |
| `remote` | string | Tunnel remote address. Rule: the VyOS format ip-address. |
| `sixrd_prefix` | string | 6rd network prefix. Rule: the VyOS format ipv6-prefix. |
| `sixrd_relay_prefix` | string | 6rd relay prefix. Rule: the VyOS format ipv4-prefix. |
| `source_address` | string | Source IP address used to initiate connection. Rule: the VyOS format ip-address. |
| `source_interface` | string | Interface used to establish connection. |
| `vrf` | string | VRF instance name. Rule: VRF instance name must be 15 characters or less and can not be named as regular network interfaces. A name must starts from a letter. |
