# vyos_openconnect

<!-- cmd/gen makes this file. Do not change it. -->

SSL VPN OpenConnect, AnyConnect compatible server.

VyOS path: `vpn openconnect`

## Import

```bash
tofu import vyos_openconnect.example 'vpn openconnect'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `accounting_mode_radius` | bool | Use RADIUS server for accounting. |
| `accounting_radius_servers` | map of objects | RADIUS server configuration. Key rule: the VyOS format ipv4-address. See the section below. |
| `authentication_groups` | set of string | Group that a client is allowed to select (from a list). Maps to RADIUS Class attribute. |
| `authentication_identity_based_config_default_config` | string | Default configuration if discrete config could not be found. |
| `authentication_identity_based_config_directory` | string | Directory to containing configuration files. |
| `authentication_identity_based_config_disable` | bool | Disable instance. |
| `authentication_identity_based_config_mode` | string | Select per user or per group configuration file - ignored if authentication group is configured. Rule: Invalid mode, must be either user or group. |
| `authentication_local_users` | map of objects | Username used for authentication. See the section below. |
| `authentication_mode_certificate_user_identifier_field` | string | Certificate field to identify users by. |
| `authentication_mode_local` | string | Use local username/password configuration (OTP supported). Rule: Invalid authentication mode. Must be one of: password, otp or password-otp. |
| `authentication_mode_radius` | bool | Use RADIUS server for user autentication. |
| `authentication_radius_groupconfig` | string | If the groupconfig option is set, then config-per-user will be overriden, and all configuration will be read from RADIUS. |
| `authentication_radius_servers` | map of objects | RADIUS server configuration. Key rule: the VyOS format ipv4-address. See the section below. |
| `authentication_radius_source_address` | string | IPv4 source address used to initiate connection. Rule: the VyOS format ipv4-address. |
| `authentication_radius_timeout` | number | Session timeout. Rule: Timeout must be between 1 and 240 seconds. VyOS default: `2`. |
| `http_security_headers` | bool | Enable HTTP security headers. |
| `listen_address` | string | Local IPv4 addresses to listen on. Rule: the VyOS format ipv4-address. VyOS default: `0.0.0.0`. |
| `listen_ports_tcp` | number | tcp port number to accept connections. Rule: the range 1 to 65535. VyOS default: `443`. |
| `listen_ports_udp` | number | udp port number to accept connections. Rule: the range 1 to 65535. VyOS default: `443`. |
| `network_settings_client_ip_settings_subnet` | string | Client IP subnet (CIDR notation). Rule: Not a valid CIDR formatted prefix. |
| `network_settings_client_ipv6_pool_mask` | number | Prefix length used for individual client. Rule: the range 48 to 128. VyOS default: `64`. |
| `network_settings_client_ipv6_pool_prefix` | string | Pool of addresses used to assign to clients. Rule: the VyOS format ipv6-prefix. |
| `network_settings_name_servers` | list of string | Domain Name Servers (DNS) addresses. Rule: the VyOS format ip-address. |
| `network_settings_push_routes` | set of string | Route to be pushed to the client. Rule: the VyOS format ip-prefix. |
| `network_settings_split_dns` | set of string | Domains over which the provided DNS should be used. Rule: the VyOS format fqdn. |
| `network_settings_tunnel_all_dns` | string | If the tunnel-all-dns option is set to yes, tunnel all DNS queries via the VPN. This is the default when a default route is set. Rule: the pattern ^(?:(yes\|no))$. VyOS default: `no`. |
| `ssl_ca_certificates` | set of string | Certificate Authority chain in PKI configuration. |
| `ssl_certificate` | string, required | Certificate in PKI configuration. |
| `ssl_passphrase` | string, sensitive | Private key passphrase. |
| `tls_version_min` | string | Specify the minimum required TLS version. Rule: the pattern ^(?:(1.0\|1.1\|1.2\|1.3))$. VyOS default: `1.2`. |

### `accounting_radius_servers.<key>`

| Attribute | Type | Description |
|---|---|---|
| `disable` | bool | Disable instance. |
| `key` | string, sensitive | Shared secret key. Rule: Password must be less then 128 characters. |
| `port` | number | Accounting port. Rule: the range 1 to 65535. VyOS default: `1813`. |

### `authentication_local_users.<key>`

| Attribute | Type | Description |
|---|---|---|
| `disable` | bool | Disable instance. |
| `otp_interval` | number | Time tokens interval in seconds. Rule: Time token interval must be between 5 and 86400 seconds. VyOS default: `30`. |
| `otp_key` | string, sensitive | Token Key Secret key for the token algorithm (see RFC 4226). |
| `otp_otp_length` | number | Number of digits in OTP code. Rule: Number of digits in OTP code must be between 6 and 8. VyOS default: `6`. |
| `otp_token_type` | string | Token type. Rule: the pattern ^(?:(hotp-time\|hotp-event))$. VyOS default: `hotp-time`. |
| `password` | string, sensitive | Password used for authentication. |

### `authentication_radius_servers.<key>`

| Attribute | Type | Description |
|---|---|---|
| `disable` | bool | Disable instance. |
| `key` | string, sensitive | Shared secret key. Rule: Password must be less then 128 characters. |
| `port` | number | Port number used by connection. Rule: Port number must be in range 1 to 65535. VyOS default: `1812`. |
