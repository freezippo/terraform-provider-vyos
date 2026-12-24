---
page_title: "vyos_openconnect Resource"
subcategory: "VPN"
description: |-
  Configures an SSL VPN for remote users with the OpenConnect or Cisco AnyConnect client.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_openconnect

Configures an SSL VPN for remote users with the OpenConnect or Cisco AnyConnect client.

VyOS path: `vpn openconnect`

> **Warning:** The HTTPS API of VyOS uses TCP port 443. This service has the same default port. Set a different port or a different listen address, or you can lose the access for OpenTofu.

## Example Usage

```hcl
resource "vyos_pki_ca" "vpn" {
  name        = "vpn"
  certificate = replace(file("ca.pem"), "/-----[^-]+-----|\\s/", "")
}

resource "vyos_pki_certificate" "vpn" {
  name        = "vpn-server"
  certificate = replace(file("server.pem"), "/-----[^-]+-----|\\s/", "")
  private_key = var.private_key
}

resource "vyos_openconnect" "main" {
  # The default port is 443. The HTTPS API uses the same port.
  listen_ports_tcp = 4443
  listen_ports_udp = 4443

  ssl_ca_certificates = [vyos_pki_ca.vpn.name]
  ssl_certificate     = vyos_pki_certificate.vpn.name

  authentication_mode_local  = "password"
  authentication_local_users = { alice = { password = var.alice_password } }

  network_settings_client_ip_settings_subnet = "10.0.230.0/24"
  network_settings_name_servers              = ["10.0.0.1"]
  network_settings_push_routes               = ["10.0.0.0/16"]
}
```

Declare `var.alice_password` and `var.private_key` as an input variable with `sensitive = true`. Do not write secrets in the configuration.

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- The PKI resources

## Notes

- A router has only one resource of this type.
- The passwords of the local users are sensitive in the plan, but the state contains them. Use state encryption.

## Schema

### Required

- `ssl_certificate` (String) Certificate in PKI configuration.

### Optional

- `accounting_mode_radius` (Boolean) Use RADIUS server for accounting.
- `accounting_radius_servers` (Map of Object) RADIUS server configuration. Map key: an IPv4 address. See the [nested schema](#nested--accounting_radius_servers).
- `authentication_groups` (Set of String) Group that a client is allowed to select (from a list). Maps to RADIUS Class attribute.
- `authentication_identity_based_config_default_config` (String) Default configuration if discrete config could not be found.
- `authentication_identity_based_config_directory` (String) Directory to containing configuration files.
- `authentication_identity_based_config_disable` (Boolean) Disable instance.
- `authentication_identity_based_config_mode` (String) Select per user or per group configuration file - ignored if authentication group is configured. Values: `user` or `group`.
- `authentication_local_users` (Map of Object) Username used for authentication. See the [nested schema](#nested--authentication_local_users).
- `authentication_mode_certificate_user_identifier_field` (String) Certificate field to identify users by.
- `authentication_mode_local` (String) Use local username/password configuration (OTP supported). Values: `password`, `otp` or `password-otp`.
- `authentication_mode_radius` (Boolean) Use RADIUS server for user autentication.
- `authentication_radius_groupconfig` (String) If the groupconfig option is set, then config-per-user will be overriden, and all configuration will be read from RADIUS.
- `authentication_radius_servers` (Map of Object) RADIUS server configuration. Map key: an IPv4 address. See the [nested schema](#nested--authentication_radius_servers).
- `authentication_radius_source_address` (String) IPv4 source address used to initiate connection. Value: an IPv4 address.
- `authentication_radius_timeout` (Number) Session timeout. Value: 1 to 240. VyOS default: `2`.
- `http_security_headers` (Boolean) Enable HTTP security headers.
- `listen_address` (String) Local IPv4 addresses to listen on. Value: an IPv4 address. VyOS default: `0.0.0.0`.
- `listen_ports_tcp` (Number) tcp port number to accept connections. Value: 1 to 65535. VyOS default: `443`.
- `listen_ports_udp` (Number) udp port number to accept connections. Value: 1 to 65535. VyOS default: `443`.
- `network_settings_client_ip_settings_subnet` (String) Client IP subnet (CIDR notation). Value: an IPv4 network, for example `192.0.2.0/24`.
- `network_settings_client_ipv6_pool_mask` (Number) Prefix length used for individual client. Value: 48 to 128. VyOS default: `64`.
- `network_settings_client_ipv6_pool_prefix` (String) Pool of addresses used to assign to clients. Value: an IPv6 network, for example `2001:db8::/32`.
- `network_settings_name_servers` (List of String) Domain Name Servers (DNS) addresses. Value: an IP address.
- `network_settings_push_routes` (Set of String) Route to be pushed to the client. Value: a network, for example `192.0.2.0/24`.
- `network_settings_split_dns` (Set of String) Domains over which the provided DNS should be used. Value: a domain name.
- `network_settings_tunnel_all_dns` (String) If the tunnel-all-dns option is set to yes, tunnel all DNS queries via the VPN. This is the default when a default route is set. Values: `yes` or `no`. VyOS default: `no`.
- `ssl_ca_certificates` (Set of String) Certificate Authority chain in PKI configuration.
- `ssl_passphrase` (String, Sensitive) Private key passphrase.
- `tls_version_min` (String) Specify the minimum required TLS version. Values: `1.0`, `1.1`, `1.2` or `1.3`. VyOS default: `1.2`.

<a id="nested--accounting_radius_servers"></a>
### Nested schema for `accounting_radius_servers.<key>`

Optional:

- `disable` (Boolean) Disable instance.
- `key` (String, Sensitive) Shared secret key. Value: a text with a maximum of 128 ASCII characters.
- `port` (Number) Accounting port. Value: 1 to 65535. VyOS default: `1813`.

<a id="nested--authentication_local_users"></a>
### Nested schema for `authentication_local_users.<key>`

Optional:

- `disable` (Boolean) Disable instance.
- `otp_interval` (Number) Time tokens interval in seconds. Value: 5 to 86400. VyOS default: `30`.
- `otp_key` (String, Sensitive) Token Key Secret key for the token algorithm (see RFC 4226).
- `otp_otp_length` (Number) Number of digits in OTP code. Value: 6 to 8. VyOS default: `6`.
- `otp_token_type` (String) Token type. Values: `hotp-time` or `hotp-event`. VyOS default: `hotp-time`.
- `password` (String, Sensitive) Password used for authentication.

<a id="nested--authentication_radius_servers"></a>
### Nested schema for `authentication_radius_servers.<key>`

Optional:

- `disable` (Boolean) Disable instance.
- `key` (String, Sensitive) Shared secret key. Value: a text with a maximum of 128 ASCII characters.
- `port` (Number) Port number used by connection. Value: 1 to 65535. VyOS default: `1812`.

## Import

The ID is always `vpn openconnect`.

```bash
tofu import vyos_openconnect.main 'vpn openconnect'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_openconnect.main
  id = "vpn openconnect"
}
```

## Related documents

- [`vyos_pki_certificate`](vyos_pki_certificate.md)
- [`vyos_sstp`](vyos_sstp.md)
