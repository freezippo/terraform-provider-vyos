---
page_title: "vyos_interface_openvpn Resource"
subcategory: "Interfaces"
description: |-
  Makes an OpenVPN interface as a server, a client or a site-to-site tunnel.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_interface_openvpn

Makes an OpenVPN interface as a server, a client or a site-to-site tunnel.

VyOS path: `interfaces openvpn {name}`

## Example Usage

```hcl
# A remote access server. Each user has a certificate from the CA.
resource "vyos_pki_ca" "vpn" {
  name        = "vpn"
  certificate = replace(file("ca.pem"), "/-----[^-]+-----|\\s/", "")
}

resource "vyos_pki_certificate" "vpn" {
  name        = "vpn-server"
  certificate = replace(file("server.pem"), "/-----[^-]+-----|\\s/", "")
  private_key = var.private_key
}

resource "vyos_pki_dh" "vpn" {
  name       = "vpn"
  parameters = replace(file("dh.pem"), "/-----[^-]+-----|\\s/", "")
}

resource "vyos_interface_openvpn" "users" {
  name        = "vtun0"
  description = "Remote users"
  mode        = "server"
  local_port  = 1194
  protocol    = "udp"

  tls_ca_certificates = [vyos_pki_ca.vpn.name]
  tls_certificate     = vyos_pki_certificate.vpn.name
  tls_dh_params       = vyos_pki_dh.vpn.name

  server_subnets      = ["10.0.210.0/24"]
  server_topology     = "subnet"
  server_name_servers = ["10.0.0.1"]
  server_push_routes  = { "10.0.0.0/16" = {} }

  # The key is the common name in the certificate of the user.
  server_clients = {
    alice = { ip = ["10.0.210.10"] }
  }
}
```

Declare `var.private_key` as an input variable with `sensitive = true`. Do not write secrets in the configuration.

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- The PKI resources

## Notes

- `shared_secret_key`, `tls_auth_key` and `tls_crypt_key` are names of `vyos_pki_openvpn_shared_secret` resources, not keys.
- A map key of `server_clients` is the common name in the certificate of the client.

## Schema

### Required

- `mode` (String) OpenVPN mode of operation. Values: `site-to-site`, `client` or `server`.
- `name` (String) OpenVPN Tunnel Interface. A change replaces the resource. Value: `vtun` and a number, for example `vtun0`.

### Optional

- `authentication_password` (String, Sensitive) Password used for authentication.
- `authentication_username` (String) Username used for authentication. Value: a text with a maximum of 128 ASCII characters.
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `device_type` (String) OpenVPN interface device-type. Values: `tun` or `tap`. VyOS default: `tun`.
- `disable` (Boolean) Administratively disable interface.
- `encryption_cipher` (String) Standard Data Encryption Algorithm. Values: `none`, `3des`, `aes128`, `aes128gcm`, `aes192`, `aes192gcm`, `aes256` or `aes256gcm`.
- `encryption_data_ciphers` (List of String) Cipher negotiation list for use in server or client mode.
- `encryption_data_ciphers_fallback` (String) Fallback cipher to use for site-to-site tunnels.
- `hash` (String) Hashing Algorithm. Values: `md5`, `sha1`, `sha256`, `sha384` or `sha512`.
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
- `keep_alive_failure_count` (Number) Maximum number of keepalive packet failures. Value: 0 to 1000. VyOS default: `60`.
- `keep_alive_interval` (Number) Keepalive packet interval in seconds. Value: 0 to 600. VyOS default: `10`.
- `local_addresses` (Map of Object) Local IP address of tunnel (IPv4 or IPv6). Map key: an IP address. See the [nested schema](#nested--local_addresses).
- `local_host` (String) Local IP address to accept connections (all if not set). Value: an IP address.
- `local_port` (Number) Local port number to accept connections. Value: 1 to 65535.
- `offload_dco` (Boolean) Enable data channel offload on this interface.
- `openvpn_option` (List of String) Additional OpenVPN options. You must use the syntax of openvpn.conf in this text-field. Using this without proper knowledge may result in a crashed OpenVPN server. Check system log to look for errors.
- `persistent_tunnel` (Boolean) Do not close and reopen interface (TUN/TAP device) on client restarts.
- `protocol` (String) OpenVPN communication protocol. Values: `udp`, `tcp-passive` or `tcp-active`. VyOS default: `udp`.
- `remote_addresses` (Set of String) IP address of remote end of tunnel. Value: an IP address.
- `remote_hosts` (List of String) Remote host to connect to (dynamic if not set).
- `remote_port` (Number) Remote port number to connect to. Value: 1 to 65535.
- `replace_default_route` (Object) OpenVPN tunnel to be used as the default route. See the [nested schema](#nested--replace_default_route).
- `server_bridge_disable` (Boolean) Disable instance.
- `server_bridge_gateway` (String) Gateway IP address. Value: an IPv4 address.
- `server_bridge_start` (String) First IP address in the pool. Value: an IPv4 address.
- `server_bridge_stop` (String) Last IP address in the pool. Value: an IPv4 address.
- `server_bridge_subnet_mask` (String) Subnet mask pushed to dynamic clients. Value: an IPv4 address.
- `server_client_ip_pool_disable` (Boolean) Disable instance.
- `server_client_ip_pool_start` (String) First IP address in the pool. Value: an IPv4 address.
- `server_client_ip_pool_stop` (String) Last IP address in the pool. Value: an IPv4 address.
- `server_client_ip_pool_subnet_mask` (String) Subnet mask pushed to dynamic clients. If not set the server subnet mask will be used. Only used with topology subnet or device type tap. Not used with bridged interfaces. Value: an IPv4 address.
- `server_client_ipv6_pool_base` (String) Client IPv6 pool base address with optional prefix length.
- `server_client_ipv6_pool_disable` (Boolean) Disable instance.
- `server_clients` (Map of Object) Client-specific settings. See the [nested schema](#nested--server_clients).
- `server_domain_name` (String) DNS suffix to be pushed to all clients.
- `server_max_connections` (Number) Number of maximum client connections. Value: 1 to 4096.
- `server_mfa_totp` (Object) Time-based one-time passwords. See the [nested schema](#nested--server_mfa_totp).
- `server_name_servers` (List of String) Domain Name Servers (DNS) addresses. Value: an IP address.
- `server_push_routes` (Map of Object) Route to be pushed to all clients. Map key: a network, for example `192.0.2.0/24`. See the [nested schema](#nested--server_push_routes).
- `server_reject_unconfigured_clients` (Boolean) Reject connections from clients that are not explicitly configured.
- `server_subnets` (Set of String) Server-mode subnet (from which client IPs are allocated). Value: a network, for example `192.0.2.0/24`.
- `server_topology` (String) Topology for clients. Values: `subnet`, `point-to-point` or `net30`. VyOS default: `subnet`.
- `shared_secret_key` (String) Secret key shared with remote end of tunnel.
- `tls_auth_key` (String) TLS shared secret key for tls-auth.
- `tls_ca_certificates` (Set of String) Certificate Authority chain in PKI configuration.
- `tls_certificate` (String) Certificate in PKI configuration.
- `tls_crypt_key` (String) Static key to use to authenticate control channel.
- `tls_dh_params` (String) Diffie Hellman parameters (server only).
- `tls_peer_fingerprints` (Set of String) Peer certificate SHA256 fingerprint. Rule: Peer certificate fingerprint must be a colon-separated SHA256 hex digest.
- `tls_role` (String) TLS negotiation role. Values: `active` or `passive`.
- `tls_tls_version_min` (String) Specify the minimum required TLS version. Values: `1.0`, `1.1`, `1.2` or `1.3`.
- `use_lzo_compression` (Boolean) Use fast LZO compression on this TUN/TAP interface.
- `vrf` (String) VRF instance name. Value: a VRF name.

<a id="nested--local_addresses"></a>
### Nested schema for `local_addresses.<key>`

Optional:

- `subnet_mask` (String) Subnet-mask for local IP address of tunnel (IPv4 only). Value: an IPv4 address.

<a id="nested--replace_default_route"></a>
### Nested schema for `replace_default_route`

Optional:

- `local` (String) Tunnel endpoints are on the same subnet.

<a id="nested--server_clients"></a>
### Nested schema for `server_clients.<key>`

Optional:

- `disable` (Boolean) Disable instance.
- `ip` (Set of String) IP address of the client. Value: an IP address.
- `push_routes` (Set of String) Route to be pushed to the client. Value: a network, for example `192.0.2.0/24`.
- `subnets` (Set of String) Subnet belonging to the client (iroute). Value: a network, for example `192.0.2.0/24`.

<a id="nested--server_mfa_totp"></a>
### Nested schema for `server_mfa_totp`

Optional:

- `challenge` (String) Expect password as result of a challenge response protocol. Values: `disable` or `enable`. VyOS default: `enable`.
- `digits` (Number) Number of digits to use for totp hash. Value: 1 to 65535. VyOS default: `6`.
- `drift` (Number) Time drift in seconds. Value: 1 to 65535. VyOS default: `0`.
- `slop` (Number) Maximum allowed clock slop in seconds. Value: 1 to 65535. VyOS default: `180`.
- `step` (Number) Step value for totp in seconds. Value: 1 to 65535. VyOS default: `30`.

<a id="nested--server_push_routes"></a>
### Nested schema for `server_push_routes.<key>`

Optional:

- `metric` (Number) Set metric for this route. Value: 0 to 4294967295. VyOS default: `0`.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_interface_openvpn.users 'vtun0'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_interface_openvpn.users
  id = "vtun0"
}
```

## Related documents

- [`vyos_pki_ca`](vyos_pki_ca.md)
- [`vyos_pki_certificate`](vyos_pki_certificate.md)
- [`vyos_pki_dh`](vyos_pki_dh.md)
- [`vyos_pki_openvpn_shared_secret`](vyos_pki_openvpn_shared_secret.md)
