---
page_title: "vyos_interface_wireguard Resource"
subcategory: "Interfaces"
description: |-
  Makes a WireGuard interface with its peers.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_interface_wireguard

Makes a WireGuard interface with its peers. Use it for a VPN between sites or for remote users.

VyOS path: `interfaces wireguard {name}`

## Example Usage

```hcl
resource "vyos_interface_wireguard" "vpn" {
  name        = "wg0"
  description = "Site B and administrators"
  addresses   = ["10.0.200.1/24"]
  port        = 51820
  private_key = var.wireguard_private_key # wg genkey

  peers = {
    site-b = {
      public_key           = "eXaLw0zJHmEjzD5s0bVYeA4HfS3pT2x2WIbdJhKq5E4="
      address              = "198.51.100.2"
      port                 = 51820
      allowed_ips          = ["10.0.200.2/32", "10.1.0.0/16"]
      persistent_keepalive = 25
    }
    alice = {
      public_key  = "u8YbEh0ZrqqnMIUOJNfQkQ4gZB1mWGxG9vYQ7rHnGWg="
      allowed_ips = ["10.0.200.10/32"]
    }
  }
}

resource "vyos_static_route" "site_b" {
  prefix    = "10.1.0.0/16"
  interface = { (vyos_interface_wireguard.vpn.name) = {} }
}
```

Declare `var.wireguard_private_key` as an input variable with `sensitive = true`. Do not write secrets in the configuration.

## Notes

- To make the keys, use `wg genkey` and `wg pubkey`. The provider does not make keys.
- `allowed_ips` does not add routes. Add a `vyos_static_route` for the networks behind a peer.
- If a peer is behind NAT, set `persistent_keepalive = 25`.
- Accept the UDP port in `vyos_firewall_ipv4_input`.

## Schema

### Required

- `name` (String) WireGuard Interface. A change replaces the resource. Value: `wg` and a number, for example `wg0`.
- `private_key` (String, Sensitive) Base64 encoded private key.

### Optional

- `addresses` (Set of String) IP address. Value: an address with a prefix length, for example `192.0.2.1/24`.
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `disable` (Boolean) Administratively disable interface.
- `fwmark` (Number) A 32-bit fwmark value set on all outgoing packets. Value: 0 to 4294967295. VyOS default: `0`.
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
- `max_dns_retry` (String) Number of attempts to resolve the host name of a peer. VyOS default: `3`.
- `mtu` (Number) Maximum Transmission Unit (MTU). Value: 68 to 16000. VyOS default: `1420`.
- `peers` (Map of Object) peer alias. Map key: peer alias too long (limit 100 characters). See the [nested schema](#nested--peers).
- `per_client_thread` (Boolean) Process traffic from each client in a dedicated thread.
- `port` (Number) Port number used by connection. Value: 1 to 65535.
- `vrf` (String) VRF instance name. Value: a VRF name.

<a id="nested--peers"></a>
### Nested schema for `peers.<key>`

Required:

- `allowed_ips` (Set of String) IP addresses allowed to traverse the peer. Value: a network, for example `192.0.2.0/24`.
- `public_key` (String) base64 encoded public key.

Optional:

- `address` (String) IP address of tunnel endpoint.
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `disable` (Boolean) Disable instance.
- `host_name` (String) Host name of the peer. Use this or an address.
- `persistent_keepalive` (Number) Interval to send keepalive messages. Value: 1 to 65535.
- `port` (Number) Port number used by connection. Value: 1 to 65535.
- `preshared_key` (String, Sensitive) base64 encoded preshared key.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_interface_wireguard.vpn 'wg0'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_interface_wireguard.vpn
  id = "wg0"
}
```

## Related documents

- [`vyos_static_route`](vyos_static_route.md)
- [`vyos_firewall_ipv4_input`](vyos_firewall_ipv4_input.md)
- [Guide: Remote access VPN](../guides/remote-access-vpn.md)
