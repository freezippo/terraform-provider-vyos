---
page_title: "vyos_ipsec_remote_access Resource"
subcategory: "VPN"
description: |-
  Configures the RADIUS servers and the DHCP options for all IPsec connections of remote users.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_ipsec_remote_access

Configures the RADIUS servers and the DHCP options for all IPsec connections of remote users.

VyOS path: `vpn ipsec remote-access`

## Example Usage

```hcl
# RADIUS servers for the remote access connections with the client mode "eap-radius".
resource "vyos_ipsec_remote_access" "main" {
  radius_nas_identifier = "router1"
  radius_servers = {
    "10.0.0.60" = { key = var.radius_key }
    "10.0.0.61" = { key = var.radius_key }
  }
}
```

Declare `var.radius_key` as an input variable with `sensitive = true`. Do not write secrets in the configuration.

## Notes

- This resource manages only the attributes below. It ignores all other nodes of the path. The destroy operation removes only these attributes.
- A router has only one resource of this type.

## Schema

### Optional

- `dhcp_interface` (String) Interface to use.
- `dhcp_server` (String) DHCP server address. Value: an IPv4 address.
- `radius_nas_identifier` (String) NAS-Identifier attribute sent to RADIUS.
- `radius_servers` (Map of Object) RADIUS server configuration. Map key: an IPv4 address. See the [nested schema](#nested--radius_servers).
- `radius_timeout` (Number) Session timeout. Value: 1 to 240. VyOS default: `2`.

<a id="nested--radius_servers"></a>
### Nested schema for `radius_servers.<key>`

Optional:

- `disable` (Boolean) Disable instance.
- `disable_accounting` (Boolean) Disable accounting.
- `key` (String, Sensitive) Shared secret key. Value: a text with a maximum of 128 ASCII characters.
- `port` (Number) Port number used by connection. Value: 1 to 65535. VyOS default: `1812`.

## Import

The ID is always `vpn ipsec remote-access`.

```bash
tofu import vyos_ipsec_remote_access.main 'vpn ipsec remote-access'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_ipsec_remote_access.main
  id = "vpn ipsec remote-access"
}
```

## Related documents

- [`vyos_ipsec_remote_access_connection`](vyos_ipsec_remote_access_connection.md)
