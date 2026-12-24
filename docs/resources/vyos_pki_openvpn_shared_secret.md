---
page_title: "vyos_pki_openvpn_shared_secret Resource"
subcategory: "PKI"
description: |-
  Puts an OpenVPN shared secret on the router.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_pki_openvpn_shared_secret

Puts an OpenVPN shared secret on the router. OpenVPN uses it for `tls-auth`, `tls-crypt` and tunnels with a static key.

VyOS path: `pki openvpn shared-secret {name}`

## Example Usage

```hcl
# generate pki openvpn shared-secret
resource "vyos_pki_openvpn_shared_secret" "tls_crypt" {
  name    = "tls-crypt"
  key     = var.openvpn_key
  version = "1"
}
```

Declare `var.openvpn_key` as an input variable with `sensitive = true`. Do not write secrets in the configuration.

## Notes

- The value is the 512 hexadecimal digits of the key file, without line breaks and without the `BEGIN` and `END` lines.

## Schema

### Required

- `key` (String, Sensitive) OpenVPN shared secret key data.
- `name` (String) OpenVPN shared secret key. A change replaces the resource.

### Optional

- `version` (String) OpenVPN shared secret key version.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_pki_openvpn_shared_secret.tls_crypt 'tls-crypt'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_pki_openvpn_shared_secret.tls_crypt
  id = "tls-crypt"
}
```

## Related documents

- [`vyos_interface_openvpn`](vyos_interface_openvpn.md)
