---
page_title: "vyos_pki_dh Resource"
subcategory: "PKI"
description: |-
  Puts Diffie-Hellman parameters on the router.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_pki_dh

Puts Diffie-Hellman parameters on the router. OpenVPN uses them.

VyOS path: `pki dh {name}`

## Example Usage

```hcl
# openssl dhparam -out dh.pem 2048
resource "vyos_pki_dh" "vpn" {
  name       = "vpn"
  parameters = replace(file("dh.pem"), "/-----[^-]+-----|\\s/", "")
}
```

## Notes

- VyOS wants the text between the `BEGIN` and `END` lines of a PEM file, without line breaks. The `replace` function in the example makes it. The file must contain only one item, and no text outside of these lines.

## Schema

### Required

- `name` (String) Diffie-Hellman parameters. A change replaces the resource. Value: a name with letters, digits, `-`, `_`, `.` and `+`.
- `parameters` (String) DH parameters in PEM format.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_pki_dh.vpn 'vpn'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_pki_dh.vpn
  id = "vpn"
}
```

## Related documents

- [`vyos_interface_openvpn`](vyos_interface_openvpn.md)
