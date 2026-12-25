---
page_title: "vyos_ipsec_site_to_site_peer Resource"
subcategory: "VPN"
description: |-
  Configures an IPsec VPN to a different site.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_ipsec_site_to_site_peer

Configures an IPsec VPN to a different site. It is route-based with a VTI (`vti_bind`), or policy-based with a list of networks (`tunnel`).

VyOS path: `vpn ipsec site-to-site peer {name}`

## Example Usage

```hcl
# A route-based VPN: the routing table selects the traffic, and VyOS sends it through vti1.
resource "vyos_ipsec" "main" {
  options_disable_route_autoinstall = true
}

resource "vyos_ipsec_ike_group" "main" {
  name                = "IKE"
  key_exchange        = "ikev2"
  dead_peer_detection = { action = "restart" }
  proposal            = { 10 = { encryption = "aes256gcm128", hash = "sha256", dh_group = 19 } }
}

resource "vyos_ipsec_esp_group" "main" {
  name     = "ESP"
  proposal = { 10 = { encryption = "aes256gcm128", hash = "sha256" } }
}

resource "vyos_ipsec_psk" "site_b" {
  name   = "site-b"
  ids    = ["203.0.113.2", "198.51.100.2"]
  secret = var.site_b_psk
}

resource "vyos_interface_vti" "site_b" {
  name      = "vti1"
  addresses = ["10.0.255.5/30"]
}

resource "vyos_ipsec_site_to_site_peer" "site_b" {
  name                     = "site-b"
  authentication_mode      = "pre-shared-secret"
  authentication_local_id  = "203.0.113.2"
  authentication_remote_id = "198.51.100.2"
  connection_type          = "initiate"
  ike_group                = vyos_ipsec_ike_group.main.name
  local_address            = "203.0.113.2"
  remote_addresses         = ["198.51.100.2"]
  vti_bind                 = vyos_interface_vti.site_b.name
  vti_esp_group            = vyos_ipsec_esp_group.main.name

  depends_on = [vyos_ipsec_psk.site_b, vyos_ipsec.main]
}

resource "vyos_static_route" "site_b" {
  prefix    = "10.1.0.0/16"
  interface = { (vyos_interface_vti.site_b.name) = {} }
}
```

Declare `var.site_b_psk` as an input variable with `sensitive = true`. Do not write secrets in the configuration.

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- `vyos_ipsec_psk`, the IKE group and the ESP group
- `vyos_interface_vti` and `vyos_ipsec`, if you use `vti_bind`

## Notes

- The PSK is not an attribute of the peer. Write `depends_on` for the `vyos_ipsec_psk` resource.
- On one side, set `connection_type = "initiate"`. On the other side, use `"none"`, and apply that side first.
- If the side with `"initiate"` gets `NO_PROPOSAL_CHOSEN` because the other side is not ready, it does not try again. Run `reset vpn ipsec site-to-site peer <name>` on the router, or set `"initiate"` on both sides.
- Accept UDP ports 500 and 4500 and the protocol `esp` in `vyos_firewall_ipv4_input`.
- For a policy-based VPN, exclude the traffic from the source NAT. See `vyos_nat_source_rule`.

## Schema

### Required

- `authentication_mode` (String) Authentication mode. Values: `pre-shared-secret`, `rsa` or `x509`.
- `ike_group` (String) Internet Key Exchange (IKE) group name.
- `name` (String) Connection name of the peer. A change replaces the resource. Rule: Peer connection name must be alphanumeric and can contain hyphen and underscores.

### Optional

- `authentication_local_id` (String) Local ID for peer authentication.
- `authentication_ppk_id` (String) Post-quantum pre-shared key for this connection.
- `authentication_ppk_required` (Boolean) Require a valid PPK for the connection.
- `authentication_remote_id` (String) ID for remote authentication. VyOS default: `%any`.
- `authentication_rsa_local_key` (String) Name of PKI key-pair with local private key.
- `authentication_rsa_passphrase` (String, Sensitive) Local private key passphrase.
- `authentication_rsa_remote_key` (String) Name of PKI key-pair with remote public key.
- `authentication_use_x509_id` (Boolean) Use certificate common name as ID.
- `authentication_x509_ca_certificates` (Set of String) Certificate Authority chain in PKI configuration.
- `authentication_x509_certificate` (String) Certificate in PKI configuration.
- `authentication_x509_passphrase` (String, Sensitive) Private key passphrase.
- `childless` (String) Support for an IKE SA without a child SA (RFC 6023).
- `connection_type` (String) Connection type.
- `default_esp_group` (String) Defult ESP group name.
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `dhcp_interface` (String) DHCP interface supplying next-hop IP address.
- `disable` (Boolean) Disable instance.
- `force_udp_encapsulation` (Boolean) Force UDP encapsulation.
- `ikev2_reauth` (String) Re-authentication of the remote peer during an IKE re-key (IKEv2 only). Values: `yes`, `no` or `inherit`.
- `local_address` (String) IPv4 or IPv6 address of a local interface to use for VPN. Values: `any` or an IP address.
- `remote_addresses` (Set of String) IPv4 or IPv6 address of the remote peer. Values: `any`, an IP address or a domain name.
- `replay_window` (Number) IPsec replay window to configure for this CHILD\_SA. Value: 0 to 2040. VyOS default: `32`.
- `tunnel` (Map of Object) Peer tunnel. See the [nested schema](#nested--tunnel).
- `virtual_addresses` (Set of String) Initiator request virtual-address from peer.
- `vti_bind` (String) VTI tunnel interface associated with this configuration.
- `vti_esp_group` (String) Encapsulating Security Payloads (ESP) group name.
- `vti_local_prefixes` (Set of String) Local networks for the VPN.
- `vti_remote_prefixes` (Set of String) Remote networks for the VPN.

<a id="nested--tunnel"></a>
### Nested schema for `tunnel.<key>`

Optional:

- `disable` (Boolean) Disable instance.
- `esp_group` (String) Encapsulating Security Payloads (ESP) group name.
- `local_port` (Number) Port number used by connection. Value: 1 to 65535.
- `local_prefixes` (Set of String) Local IPv4 or IPv6 prefix. Values: an IPv4 network, for example `192.0.2.0/24` or an IPv6 network, for example `2001:db8::/32`. VyOS default: `dynamic`.
- `priority` (Number) Priority for IPsec policy (lowest value more preferable). Value: 1 to 100.
- `protocol` (String) Protocol.
- `remote_port` (Number) Port number used by connection. Value: 1 to 65535.
- `remote_prefixes` (Set of String) Remote IPv4 or IPv6 prefix. Values: an IPv4 network, for example `192.0.2.0/24` or an IPv6 network, for example `2001:db8::/32`. VyOS default: `dynamic`.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_ipsec_site_to_site_peer.site_b 'site-b'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_ipsec_site_to_site_peer.site_b
  id = "site-b"
}
```

## Related documents

- [`vyos_ipsec_psk`](ipsec_psk.md)
- [`vyos_ipsec_ike_group`](ipsec_ike_group.md)
- [`vyos_ipsec_esp_group`](ipsec_esp_group.md)
- [`vyos_interface_vti`](interface_vti.md)
- Data source [`vyos_ipsec_status`](../data-sources/ipsec_status.md)
- [Guide: Site-to-site VPN](../guides/site-to-site-vpn.md)
- [Guide: VPN and BGP with checks](../guides/vpn-with-checks.md)
