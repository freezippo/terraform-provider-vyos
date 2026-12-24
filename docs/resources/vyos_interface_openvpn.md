# vyos_interface_openvpn

<!-- cmd/gen makes this file. Do not change it. -->

OpenVPN Tunnel Interface.

VyOS path: `interfaces openvpn {name}`

## Import

```bash
tofu import vyos_interface_openvpn.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | OpenVPN Tunnel Interface. A change replaces the resource. Rule: OpenVPN tunnel interface must be named vtunN. |
| `authentication_password` | string, sensitive | Password used for authentication. |
| `authentication_username` | string | Username used for authentication. Rule: Username is limited to ASCII characters only, with a total length of 128. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `device_type` | string | OpenVPN interface device-type. Rule: the pattern ^(?:(tun\|tap))$. VyOS default: `tun`. |
| `disable` | bool | Administratively disable interface. |
| `encryption_cipher` | string | Standard Data Encryption Algorithm. Rule: the pattern ^(?:(none\|3des\|aes128\|aes128gcm\|aes192\|aes192gcm\|aes256\|aes256gcm))$. |
| `encryption_data_ciphers` | list of string | Cipher negotiation list for use in server or client mode. |
| `encryption_data_ciphers_fallback` | string | Fallback cipher to use for site-to-site tunnels. |
| `hash` | string | Hashing Algorithm. Rule: the pattern ^(?:(md5\|sha1\|sha256\|sha384\|sha512))$. |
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
| `keep_alive_failure_count` | number | Maximum number of keepalive packet failures. Rule: the range 0 to 1000. VyOS default: `60`. |
| `keep_alive_interval` | number | Keepalive packet interval in seconds. Rule: the range 0 to 600. VyOS default: `10`. |
| `local_addresses` | map of objects | Local IP address of tunnel (IPv4 or IPv6). Key rule: the VyOS format ip-address. See the section below. |
| `local_host` | string | Local IP address to accept connections (all if not set). Rule: the VyOS format ip-address. |
| `local_port` | number | Local port number to accept connections. Rule: the range 1 to 65535. |
| `mode` | string, required | OpenVPN mode of operation. Rule: the pattern ^(?:(site-to-site\|client\|server))$. |
| `offload_dco` | bool | Enable data channel offload on this interface. |
| `openvpn_option` | list of string | Additional OpenVPN options. You must use the syntax of openvpn.conf in this text-field. Using this without proper knowledge may result in a crashed OpenVPN server. Check system log to look for errors. |
| `persistent_tunnel` | bool | Do not close and reopen interface (TUN/TAP device) on client restarts. |
| `protocol` | string | OpenVPN communication protocol. Rule: the pattern ^(?:(udp\|tcp-passive\|tcp-active))$. VyOS default: `udp`. |
| `remote_addresses` | set of string | IP address of remote end of tunnel. Rule: the VyOS format ip-address. |
| `remote_hosts` | list of string | Remote host to connect to (dynamic if not set). |
| `remote_port` | number | Remote port number to connect to. Rule: the range 1 to 65535. |
| `replace_default_route` | object | OpenVPN tunnel to be used as the default route. See the section below. |
| `server_bridge_disable` | bool | Disable instance. |
| `server_bridge_gateway` | string | Gateway IP address. Rule: the VyOS format ipv4-address. |
| `server_bridge_start` | string | First IP address in the pool. Rule: the VyOS format ipv4-address. |
| `server_bridge_stop` | string | Last IP address in the pool. Rule: the VyOS format ipv4-address. |
| `server_bridge_subnet_mask` | string | Subnet mask pushed to dynamic clients. Rule: the VyOS format ipv4-address. |
| `server_client_ip_pool_disable` | bool | Disable instance. |
| `server_client_ip_pool_start` | string | First IP address in the pool. Rule: the VyOS format ipv4-address. |
| `server_client_ip_pool_stop` | string | Last IP address in the pool. Rule: the VyOS format ipv4-address. |
| `server_client_ip_pool_subnet_mask` | string | Subnet mask pushed to dynamic clients. If not set the server subnet mask will be used. Only used with topology subnet or device type tap. Not used with bridged interfaces. Rule: the VyOS format ipv4-address. |
| `server_client_ipv6_pool_base` | string | Client IPv6 pool base address with optional prefix length. |
| `server_client_ipv6_pool_disable` | bool | Disable instance. |
| `server_clients` | map of objects | Client-specific settings. See the section below. |
| `server_domain_name` | string | DNS suffix to be pushed to all clients. |
| `server_max_connections` | number | Number of maximum client connections. Rule: the range 1 to 4096. |
| `server_mfa_totp` | object | Time-based one-time passwords. See the section below. |
| `server_name_servers` | list of string | Domain Name Servers (DNS) addresses. Rule: the VyOS format ip-address. |
| `server_push_routes` | map of objects | Route to be pushed to all clients. Key rule: the VyOS format ip-prefix. See the section below. |
| `server_reject_unconfigured_clients` | bool | Reject connections from clients that are not explicitly configured. |
| `server_subnets` | set of string | Server-mode subnet (from which client IPs are allocated). Rule: the VyOS format ip-prefix. |
| `server_topology` | string | Topology for clients. Rule: the pattern ^(?:(subnet\|point-to-point\|net30))$. VyOS default: `subnet`. |
| `shared_secret_key` | string | Secret key shared with remote end of tunnel. |
| `tls_auth_key` | string | TLS shared secret key for tls-auth. |
| `tls_ca_certificates` | set of string | Certificate Authority chain in PKI configuration. |
| `tls_certificate` | string | Certificate in PKI configuration. |
| `tls_crypt_key` | string | Static key to use to authenticate control channel. |
| `tls_dh_params` | string | Diffie Hellman parameters (server only). |
| `tls_peer_fingerprints` | set of string | Peer certificate SHA256 fingerprint. Rule: Peer certificate fingerprint must be a colon-separated SHA256 hex digest. |
| `tls_role` | string | TLS negotiation role. Rule: the pattern ^(?:(active\|passive))$. |
| `tls_tls_version_min` | string | Specify the minimum required TLS version. Rule: the pattern ^(?:(1.0\|1.1\|1.2\|1.3))$. |
| `use_lzo_compression` | bool | Use fast LZO compression on this TUN/TAP interface. |
| `vrf` | string | VRF instance name. Rule: VRF instance name must be 15 characters or less and can not be named as regular network interfaces. A name must starts from a letter. |

### `local_addresses.<key>`

| Attribute | Type | Description |
|---|---|---|
| `subnet_mask` | string | Subnet-mask for local IP address of tunnel (IPv4 only). Rule: the VyOS format ipv4-address. |

### `replace_default_route`

| Attribute | Type | Description |
|---|---|---|
| `local` | string | Tunnel endpoints are on the same subnet. |

### `server_clients.<key>`

| Attribute | Type | Description |
|---|---|---|
| `disable` | bool | Disable instance. |
| `ip` | set of string | IP address of the client. Rule: the VyOS format ip-address. |
| `push_routes` | set of string | Route to be pushed to the client. Rule: the VyOS format ip-prefix. |
| `subnets` | set of string | Subnet belonging to the client (iroute). Rule: the VyOS format ip-prefix. |

### `server_mfa_totp`

| Attribute | Type | Description |
|---|---|---|
| `challenge` | string | Expect password as result of a challenge response protocol. Rule: the pattern ^(?:(disable\|enable))$. VyOS default: `enable`. |
| `digits` | number | Number of digits to use for totp hash. Rule: the range 1 to 65535. VyOS default: `6`. |
| `drift` | number | Time drift in seconds. Rule: the range 1 to 65535. VyOS default: `0`. |
| `slop` | number | Maximum allowed clock slop in seconds. Rule: the range 1 to 65535. VyOS default: `180`. |
| `step` | number | Step value for totp in seconds. Rule: the range 1 to 65535. VyOS default: `30`. |

### `server_push_routes.<key>`

| Attribute | Type | Description |
|---|---|---|
| `metric` | number | Set metric for this route. Rule: the range 0 to 4294967295. VyOS default: `0`. |
