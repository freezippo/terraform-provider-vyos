---
page_title: "vyos_pki_ca Resource"
subcategory: "PKI"
description: |-
  Puts the certificate of a certificate authority (CA) on the router.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_pki_ca

Puts the certificate of a certificate authority (CA) on the router. The private key is necessary only if the router makes certificates.

VyOS path: `pki ca {name}`

## Example Usage

```hcl
resource "vyos_pki_ca" "internal" {
  name        = "internal"
  description = "Internal CA"
  # VyOS wants the text between the BEGIN and END lines, without line breaks.
  certificate = replace(file("ca.pem"), "/-----[^-]+-----|\\s/", "")
}
```

## Notes

- VyOS wants the text between the `BEGIN` and `END` lines of a PEM file, without line breaks. The `replace` function in the example makes it. The file must contain only one item, and no text outside of these lines.
- A private key must have the PKCS#8 format (`BEGIN PRIVATE KEY`). VyOS rejects `BEGIN RSA PRIVATE KEY`. To change the format, use `openssl pkcs8 -topk8 -nocrypt`. For a key from the `tls` provider, use `private_key_pem_pkcs8`.
- To change the name while a different resource uses it, set `lifecycle { create_before_destroy = true }`. OpenTofu then makes the new object first. Set it also before you remove the object together with the reference.

## Schema

### Required

- `name` (String) Certificate Authority. A change replaces the resource. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

### Optional

- `certificate` (String) Certificate in PEM format.
- `crls` (Set of String) Certificate revocation list in PEM format.
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `private_key` (String, Sensitive) Private key in PEM format.
- `private_password_protected` (Boolean) Private key portion is password protected.
- `revoke` (Boolean) Include certificate in parent CRL.
- `system_install` (Boolean) Add this certificate authority to the trusted certificates of the operating system.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_pki_ca.internal 'internal'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_pki_ca.internal
  id = "internal"
}
```

## Related documents

- [`vyos_pki_certificate`](vyos_pki_certificate.md)
