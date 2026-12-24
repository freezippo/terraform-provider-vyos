# vyos_system_login

<!-- cmd/gen makes this file. Do not change it. -->

System User Login Configuration.

VyOS path: `system login`

This resource manages only the attributes below. It ignores all other nodes of the path. The destroy operation removes only these attributes.

## Import

```bash
tofu import vyos_system_login.example 'system login'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `banner_post_login` | string | A system banner after the user logs in. |
| `banner_pre_login` | string | A system banner before the user logs in. |
| `max_login_session` | number | Maximum number of all login sessions. Rule: Maximum logins must be between 1 and 65536. |
| `radius_security_mode` | string | Security mode for RADIUS authentication. Rule: the pattern ^(?:(mandatory\|optional))$. VyOS default: `optional`. |
| `radius_server` | map of objects | RADIUS server configuration. Key rule: the VyOS format ip-address. See the section below. |
| `radius_source_addresses` | set of string | Source IP address used to initiate connection. Rule: the VyOS format ip-address. |
| `radius_vrf` | string | VRF instance name. Rule: VRF instance name must be 15 characters or less and can not be named as regular network interfaces. A name must starts from a letter. |
| `tacacs_security_mode` | string | Security mode for TACACS+ authentication. Rule: the pattern ^(?:(mandatory\|optional))$. VyOS default: `optional`. |
| `tacacs_server` | map of objects | TACACS+ server configuration. Key rule: the VyOS format ipv4-address. See the section below. |
| `tacacs_source_address` | string | IPv4 source address used to initiate connection. Rule: the VyOS format ipv4-address. |
| `tacacs_timeout` | number | Session timeout. Rule: Timeout must be between 1 and 240 seconds. VyOS default: `2`. |
| `tacacs_vrf` | string | VRF instance name. Rule: VRF instance name must be 15 characters or less and can not be named as regular network interfaces. A name must starts from a letter. |
| `timeout` | number | Session timeout. Rule: Timeout must be between 5 and 604800 seconds. |

### `radius_server.<key>`

| Attribute | Type | Description |
|---|---|---|
| `disable` | bool | Disable instance. |
| `key` | string, required, sensitive | Shared secret key. Rule: Password must be less then 128 characters. |
| `port` | number | Port number used by connection. Rule: Port number must be in range 1 to 65535. VyOS default: `1812`. |
| `priority` | number | Server priority. Rule: the range 1 to 255. VyOS default: `255`. |
| `timeout` | number | Session timeout. Rule: Timeout must be between 1 and 240 seconds. VyOS default: `2`. |

### `tacacs_server.<key>`

| Attribute | Type | Description |
|---|---|---|
| `disable` | bool | Disable instance. |
| `key` | string, required, sensitive | Shared secret key. Rule: Password must be less then 128 characters. |
| `port` | number | Port number used by connection. Rule: Port number must be in range 1 to 65535. VyOS default: `49`. |
