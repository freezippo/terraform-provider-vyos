---
page_title: "vyos_system_login Resource"
subcategory: "System"
description: |-
  Configures RADIUS, TACACS+, the banners and the timeout for the users of the router.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_system_login

Configures RADIUS, TACACS+, the banners and the timeout for the users of the router.

VyOS path: `system login`

## Example Usage

```hcl
resource "vyos_system_login" "main" {
  banner_pre_login = "Authorized access only"
  timeout          = 1800

  radius_server = {
    "10.0.0.60" = { key = var.radius_key, timeout = 2 }
  }
  radius_source_addresses = ["10.0.0.1"]
}
```

Declare `var.radius_key` as an input variable with `sensitive = true`. Do not write secrets in the configuration.

## Notes

- This resource manages only the attributes below. It ignores all other nodes of the path. The destroy operation removes only these attributes.
- A router has only one resource of this type.
- VyOS does not accept a line break in a value. For a banner with two lines, write `\\n` in the text, for example `"line 1\\nline 2"`.

## Schema

### Optional

- `banner_post_login` (String) A system banner after the user logs in.
- `banner_pre_login` (String) A system banner before the user logs in.
- `max_login_session` (Number) Maximum number of all login sessions. Value: 1 to 65536.
- `radius_security_mode` (String) Security mode for RADIUS authentication. Values: `mandatory` or `optional`. VyOS default: `optional`.
- `radius_server` (Map of Object) RADIUS server configuration. Map key: an IP address. See the [nested schema](#nested--radius_server).
- `radius_source_addresses` (Set of String) Source IP address used to initiate connection. Value: an IP address.
- `radius_vrf` (String) VRF instance name. Value: a VRF name.
- `tacacs_security_mode` (String) Security mode for TACACS+ authentication. Values: `mandatory` or `optional`. VyOS default: `optional`.
- `tacacs_server` (Map of Object) TACACS+ server configuration. Map key: an IPv4 address. See the [nested schema](#nested--tacacs_server).
- `tacacs_source_address` (String) IPv4 source address used to initiate connection. Value: an IPv4 address.
- `tacacs_timeout` (Number) Session timeout. Value: 1 to 240. VyOS default: `2`.
- `tacacs_vrf` (String) VRF instance name. Value: a VRF name.
- `timeout` (Number) Session timeout. Value: 5 to 604800.

<a id="nested--radius_server"></a>
### Nested schema for `radius_server.<key>`

Required:

- `key` (String, Sensitive) Shared secret key. Value: a text with a maximum of 128 ASCII characters.

Optional:

- `disable` (Boolean) Disable instance.
- `port` (Number) Port number used by connection. Value: 1 to 65535. VyOS default: `1812`.
- `priority` (Number) Server priority. Value: 1 to 255. VyOS default: `255`.
- `timeout` (Number) Session timeout. Value: 1 to 240. VyOS default: `2`.

<a id="nested--tacacs_server"></a>
### Nested schema for `tacacs_server.<key>`

Required:

- `key` (String, Sensitive) Shared secret key. Value: a text with a maximum of 128 ASCII characters.

Optional:

- `disable` (Boolean) Disable instance.
- `port` (Number) Port number used by connection. Value: 1 to 65535. VyOS default: `49`.

## Import

The ID is always `system login`.

```bash
tofu import vyos_system_login.main 'system login'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_system_login.main
  id = "system login"
}
```

## Related documents

- [`vyos_system_login_user`](vyos_system_login_user.md)
