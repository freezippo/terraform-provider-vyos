---
page_title: "vyos_ipsec_remote_access_connection Resource"
subcategory: "VPN"
description: |-
  Configures an IKEv2 VPN for remote users.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_ipsec_remote_access_connection

Configures an IKEv2 VPN for remote users. The clients of Windows, macOS, iOS and Android can use it without additional software.

VyOS path: `vpn ipsec remote-access connection {name}`

## Example Usage

```hcl
# IKEv2 for the built-in VPN clients of Windows, macOS, iOS and Android.
resource "vyos_pki_ca" "vpn" {
  name        = "vpn"
  certificate = replace(file("ca.pem"), "/-----[^-]+-----|\\s/", "")
}

resource "vyos_pki_certificate" "vpn" {
  name        = "vpn-server"
  certificate = replace(file("server.pem"), "/-----[^-]+-----|\\s/", "")
  private_key = var.private_key
}

resource "vyos_ipsec_ike_group" "users" {
  name         = "IKE-USERS"
  key_exchange = "ikev2"
  proposal     = { 10 = { encryption = "aes256", hash = "sha256", dh_group = 14 } }
}

resource "vyos_ipsec_esp_group" "users" {
  name     = "ESP-USERS"
  pfs      = "disable"
  proposal = { 10 = { encryption = "aes256", hash = "sha256" } }
}

resource "vyos_ipsec_remote_access_pool" "users" {
  name         = "USERS"
  prefix       = "10.0.220.0/24"
  name_servers = ["10.0.0.1"]
}

resource "vyos_ipsec_remote_access_connection" "users" {
  name          = "USERS"
  description   = "Remote users"
  local_address = "203.0.113.2"
  ike_group     = vyos_ipsec_ike_group.users.name
  esp_group     = vyos_ipsec_esp_group.users.name
  pools         = [vyos_ipsec_remote_access_pool.users.name]

  authentication_local_id             = "vpn.example.com" # the name in the certificate
  authentication_server_mode          = "x509"
  authentication_x509_ca_certificates = [vyos_pki_ca.vpn.name]
  authentication_x509_certificate     = vyos_pki_certificate.vpn.name
  authentication_client_mode          = "eap-mschapv2"
  authentication_local_users = {
    alice = { password = var.alice_password }
  }
}
```

Declare `var.alice_password` and `var.private_key` as an input variable with `sensitive = true`. Do not write secrets in the configuration.

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- The IKE group, the ESP group, the pool and the PKI resources
- `vyos_ipsec_remote_access`, if you use RADIUS or DHCP

## Notes

- The passwords of the local users are sensitive in the plan, but the state contains them. Use state encryption.
- The clients compare `authentication_local_id` with the names in the certificate of the server.

## Schema

### Required

- `esp_group` (String) Encapsulating Security Payloads (ESP) group name.
- `ike_group` (String) Internet Key Exchange (IKE) group name.
- `name` (String) IKEv2 VPN connection name. A change replaces the resource. Rule: Profile name must be alphanumeric and can contain hyphen(s) and underscore(s).

### Optional

- `authentication_always_send_cert` (Boolean) Always send local certificate for this connection.
- `authentication_client_mode` (String) Client authentication mode. Values: `x509`, `eap-tls`, `eap-mschapv2` or `eap-radius`. VyOS default: `eap-mschapv2`.
- `authentication_eap_id` (String) Remote EAP ID for client authentication. Value: a text with a maximum of 64 ASCII characters. VyOS default: `any`.
- `authentication_local_id` (String) Local ID for peer authentication.
- `authentication_local_users` (Map of Object) Username used for authentication. See the [nested schema](#nested--authentication_local_users).
- `authentication_ppk_id` (String) Post-quantum preshared key for this connection.
- `authentication_ppk_required` (Boolean) Require a valid PPK for connection to establish.
- `authentication_pre_shared_secret` (String, Sensitive) Pre-shared secret key.
- `authentication_server_mode` (String) Server authentication mode. Values: `pre-shared-secret` or `x509`. VyOS default: `x509`.
- `authentication_x509_ca_certificates` (Set of String) Certificate Authority chain in PKI configuration.
- `authentication_x509_certificate` (String) Certificate in PKI configuration.
- `authentication_x509_passphrase` (String, Sensitive) Private key passphrase.
- `bind` (String) VTI tunnel interface associated with this configuration.
- `childless` (String) Enable support for childless IKE SA initiation.
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `dhcp_interface` (String) DHCP interface supplying next-hop IP address.
- `disable` (Boolean) Disable instance.
- `local_address` (String) IPv4 or IPv6 address of a local interface to use for VPN. Values: `any` or an IP address.
- `local_port` (Number) Port number used by connection. Value: 1 to 65535.
- `local_prefixes` (Set of String) Local IPv4 or IPv6 prefix. Values: an IPv4 network, for example `192.0.2.0/24` or an IPv6 network, for example `2001:db8::/32`.
- `pools` (List of String) IP address pool.
- `replay_window` (Number) IPsec replay window to configure for this CHILD\_SA. Value: 0 to 2040. VyOS default: `32`.
- `timeout` (Number) Timeout to close connection if no data is transmitted. Value: 0 to 86400. VyOS default: `28800`.
- `unique` (String) Connection uniqueness enforcement policy. Values: `never`, `keep` or `replace`.

<a id="nested--authentication_local_users"></a>
### Nested schema for `authentication_local_users.<key>`

Optional:

- `disable` (Boolean) Disable instance.
- `password` (String, Sensitive) Password used for authentication.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_ipsec_remote_access_connection.users 'USERS'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_ipsec_remote_access_connection.users
  id = "USERS"
}
```

## Related documents

- [`vyos_ipsec_remote_access_pool`](vyos_ipsec_remote_access_pool.md)
- [`vyos_ipsec_remote_access`](vyos_ipsec_remote_access.md)
- [`vyos_pki_certificate`](vyos_pki_certificate.md)
- [Guide: Remote access VPN](../guides/remote-access-vpn.md)
