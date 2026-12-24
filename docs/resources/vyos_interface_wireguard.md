# vyos_interface_wireguard

<!-- cmd/gen makes this file. Do not change it. -->

WireGuard Interface.

VyOS path: `interfaces wireguard {name}`

## Import

```bash
tofu import vyos_interface_wireguard.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | WireGuard Interface. A change replaces the resource. Rule: WireGuard interface must be named wgN. |
| `addresses` | set of string | IP address. Rule: the VyOS format ip-host. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `disable` | bool | Administratively disable interface. |
| `fwmark` | number | A 32-bit fwmark value set on all outgoing packets. Rule: the range 0 to 4294967295. VyOS default: `0`. |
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
| `max_dns_retry` | string | VyOS default: `3`. |
| `mtu` | number | Maximum Transmission Unit (MTU). Rule: MTU must be between 68 and 16000. VyOS default: `1420`. |
| `peers` | map of objects | peer alias. Key rule: peer alias too long (limit 100 characters). See the section below. |
| `per_client_thread` | bool | Process traffic from each client in a dedicated thread. |
| `port` | number | Port number used by connection. Rule: Port number must be in range 1 to 65535. |
| `private_key` | string, required, sensitive | Base64 encoded private key. |
| `vrf` | string | VRF instance name. Rule: VRF instance name must be 15 characters or less and can not be named as regular network interfaces. A name must starts from a letter. |

### `peers.<key>`

| Attribute | Type | Description |
|---|---|---|
| `address` | string | IP address of tunnel endpoint. |
| `allowed_ips` | set of string, required | IP addresses allowed to traverse the peer. Rule: the VyOS format ip-prefix. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `disable` | bool | Disable instance. |
| `host_name` | string |  |
| `persistent_keepalive` | number | Interval to send keepalive messages. Rule: the range 1 to 65535. |
| `port` | number | Port number used by connection. Rule: Port number must be in range 1 to 65535. |
| `preshared_key` | string, sensitive | base64 encoded preshared key. |
| `public_key` | string, required | base64 encoded public key. |
