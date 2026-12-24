# vyos_ipsec_remote_access

<!-- cmd/gen makes this file. Do not change it. -->

IKEv2 remote access VPN.

VyOS path: `vpn ipsec remote-access`

This resource manages only the attributes below. It ignores all other nodes of the path. The destroy operation removes only these attributes.

## Import

```bash
tofu import vyos_ipsec_remote_access.example 'vpn ipsec remote-access'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `dhcp_interface` | string | Interface to use. |
| `dhcp_server` | string | DHCP server address. Rule: the VyOS format ipv4-address. |
| `radius_nas_identifier` | string | NAS-Identifier attribute sent to RADIUS. |
| `radius_servers` | map of objects | RADIUS server configuration. Key rule: the VyOS format ipv4-address. See the section below. |
| `radius_source_address` | string | IPv4 source address used to initiate connection. Rule: the VyOS format ipv4-address. |
| `radius_timeout` | number | Session timeout. Rule: Timeout must be between 1 and 240 seconds. VyOS default: `2`. |

### `radius_servers.<key>`

| Attribute | Type | Description |
|---|---|---|
| `disable` | bool | Disable instance. |
| `disable_accounting` | bool | Disable accounting. |
| `key` | string, sensitive | Shared secret key. Rule: Password must be less then 128 characters. |
| `port` | number | Port number used by connection. Rule: Port number must be in range 1 to 65535. VyOS default: `1812`. |
