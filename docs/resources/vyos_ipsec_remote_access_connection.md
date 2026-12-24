# vyos_ipsec_remote_access_connection

<!-- cmd/gen makes this file. Do not change it. -->

IKEv2 VPN connection name.

VyOS path: `vpn ipsec remote-access connection {name}`

## Import

```bash
tofu import vyos_ipsec_remote_access_connection.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | IKEv2 VPN connection name. A change replaces the resource. Rule: Profile name must be alphanumeric and can contain hyphen(s) and underscore(s). |
| `authentication_always_send_cert` | bool | Always send local certificate for this connection. |
| `authentication_client_mode` | string | Client authentication mode. Rule: the pattern ^(?:(x509\|eap-tls\|eap-mschapv2\|eap-radius))$. VyOS default: `eap-mschapv2`. |
| `authentication_eap_id` | string | Remote EAP ID for client authentication. Rule: the pattern ^(?:[[:ascii:]]{1,64})$. VyOS default: `any`. |
| `authentication_local_id` | string | Local ID for peer authentication. |
| `authentication_local_users` | map of objects | Username used for authentication. See the section below. |
| `authentication_ppk_id` | string | Post-quantum preshared key for this connection. |
| `authentication_ppk_required` | bool | Require a valid PPK for connection to establish. |
| `authentication_pre_shared_secret` | string, sensitive | Pre-shared secret key. |
| `authentication_server_mode` | string | Server authentication mode. Rule: the pattern ^(?:(pre-shared-secret\|x509))$. VyOS default: `x509`. |
| `authentication_x509_ca_certificates` | set of string | Certificate Authority chain in PKI configuration. |
| `authentication_x509_certificate` | string | Certificate in PKI configuration. |
| `authentication_x509_passphrase` | string, sensitive | Private key passphrase. |
| `bind` | string | VTI tunnel interface associated with this configuration. |
| `childless` | string | Enable support for childless IKE SA initiation. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `dhcp_interface` | string | DHCP interface supplying next-hop IP address. |
| `disable` | bool | Disable instance. |
| `esp_group` | string, required | Encapsulating Security Payloads (ESP) group name. |
| `ike_group` | string, required | Internet Key Exchange (IKE) group name. |
| `local_address` | string | IPv4 or IPv6 address of a local interface to use for VPN. Rule: the pattern ^(?:(any))$ or the VyOS format ip-address. |
| `local_port` | number | Port number used by connection. Rule: Port number must be in range 1 to 65535. |
| `local_prefixes` | set of string | Local IPv4 or IPv6 prefix. Rule: the VyOS format ipv4-prefix or the VyOS format ipv6-prefix. |
| `pools` | list of string | IP address pool. |
| `replay_window` | number | IPsec replay window to configure for this CHILD_SA. Rule: the range 0 to 2040. VyOS default: `32`. |
| `timeout` | number | Timeout to close connection if no data is transmitted. Rule: the range 0 to 86400. VyOS default: `28800`. |
| `unique` | string | Connection uniqueness enforcement policy. Rule: the pattern ^(?:(never\|keep\|replace))$. |

### `authentication_local_users.<key>`

| Attribute | Type | Description |
|---|---|---|
| `disable` | bool | Disable instance. |
| `password` | string, sensitive | Password used for authentication. |
