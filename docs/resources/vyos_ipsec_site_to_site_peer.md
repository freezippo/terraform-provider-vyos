# vyos_ipsec_site_to_site_peer

<!-- cmd/gen makes this file. Do not change it. -->

Connection name of the peer.

VyOS path: `vpn ipsec site-to-site peer {name}`

## Import

```bash
tofu import vyos_ipsec_site_to_site_peer.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Connection name of the peer. A change replaces the resource. Rule: Peer connection name must be alphanumeric and can contain hyphen and underscores. |
| `authentication_local_id` | string | Local ID for peer authentication. |
| `authentication_mode` | string, required | Authentication mode. Rule: the pattern ^(?:(pre-shared-secret\|rsa\|x509))$. |
| `authentication_ppk_id` | string |  |
| `authentication_ppk_required` | bool |  |
| `authentication_remote_id` | string | ID for remote authentication. VyOS default: `%any`. |
| `authentication_rsa_local_key` | string | Name of PKI key-pair with local private key. |
| `authentication_rsa_passphrase` | string, sensitive | Local private key passphrase. |
| `authentication_rsa_remote_key` | string | Name of PKI key-pair with remote public key. |
| `authentication_use_x509_id` | bool | Use certificate common name as ID. |
| `authentication_x509_ca_certificates` | set of string | Certificate Authority chain in PKI configuration. |
| `authentication_x509_certificate` | string | Certificate in PKI configuration. |
| `authentication_x509_passphrase` | string, sensitive | Private key passphrase. |
| `childless` | string |  |
| `connection_type` | string | Connection type. Rule: the pattern ^(?:(initiate\|respond\|none))$. |
| `default_esp_group` | string | Defult ESP group name. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `dhcp_interface` | string | DHCP interface supplying next-hop IP address. |
| `disable` | bool | Disable instance. |
| `force_udp_encapsulation` | bool | Force UDP encapsulation. |
| `ike_group` | string, required | Internet Key Exchange (IKE) group name. |
| `ikev2_reauth` | string | Re-authentication of the remote peer during an IKE re-key (IKEv2 only). Rule: the pattern ^(?:(yes\|no\|inherit))$. |
| `local_address` | string | IPv4 or IPv6 address of a local interface to use for VPN. Rule: the pattern ^(?:(any))$ or the VyOS format ip-address. |
| `remote_addresses` | set of string | IPv4 or IPv6 address of the remote peer. Rule: the pattern ^(?:(any))$ or the VyOS format ip-address or the VyOS format fqdn. |
| `replay_window` | number | IPsec replay window to configure for this CHILD_SA. Rule: the range 0 to 2040. VyOS default: `32`. |
| `tunnel` | map of objects | Peer tunnel. See the section below. |
| `virtual_addresses` | set of string | Initiator request virtual-address from peer. |
| `vti_bind` | string | VTI tunnel interface associated with this configuration. |
| `vti_esp_group` | string | Encapsulating Security Payloads (ESP) group name. |
| `vti_local_prefixes` | set of string |  |
| `vti_remote_prefixes` | set of string |  |

### `tunnel.<key>`

| Attribute | Type | Description |
|---|---|---|
| `disable` | bool | Disable instance. |
| `esp_group` | string | Encapsulating Security Payloads (ESP) group name. |
| `local_port` | number | Port number used by connection. Rule: Port number must be in range 1 to 65535. |
| `local_prefixes` | set of string | Local IPv4 or IPv6 prefix. Rule: the VyOS format ipv4-prefix or the VyOS format ipv6-prefix. VyOS default: `dynamic`. |
| `priority` | number | Priority for IPsec policy (lowest value more preferable). Rule: the range 1 to 100. |
| `protocol` | string | Protocol. |
| `remote_port` | number | Port number used by connection. Rule: Port number must be in range 1 to 65535. |
| `remote_prefixes` | set of string | Remote IPv4 or IPv6 prefix. Rule: the VyOS format ipv4-prefix or the VyOS format ipv6-prefix. VyOS default: `dynamic`. |
