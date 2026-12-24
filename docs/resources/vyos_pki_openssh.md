---
page_title: "vyos_pki_openssh Resource"
subcategory: "PKI"
description: |-
  Puts an OpenSSH key on the router.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_pki_openssh

Puts an OpenSSH key on the router. RPKI with SSH uses it.

VyOS path: `pki openssh {name}`

## Example Usage

```hcl
resource "vyos_pki_openssh" "rpki" {
  name        = "rpki"
  public_type = "ssh-rsa"
  public_key  = split(" ", file("id_rsa.pub"))[1]
}
```

## Notes

- `public_key` is the middle part of the line in the `.pub` file. `private_key` is the text between the `BEGIN` and `END` lines, without line breaks.

## Schema

### Required

- `name` (String) OpenSSH public and private keys. A change replaces the resource.

### Optional

- `private_key` (String, Sensitive) Private key in PEM format.
- `private_password_protected` (Boolean) Private key portion is password protected.
- `public_key` (String) Public key in PEM format.
- `public_type` (String) SSH public key type. Value: `ssh-rsa`.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_pki_openssh.rpki 'rpki'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_pki_openssh.rpki
  id = "rpki"
}
```

## Related documents

- [`vyos_rpki`](vyos_rpki.md)
