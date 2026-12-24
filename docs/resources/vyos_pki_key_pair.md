---
page_title: "vyos_pki_key_pair Resource"
subcategory: "PKI"
description: |-
  Puts a public key, a private key, or the two on the router.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_pki_key_pair

Puts a public key, a private key, or the two on the router. IPsec with RSA keys uses it.

VyOS path: `pki key-pair {name}`

## Example Usage

```hcl
# The public key of a different site, for IPsec with RSA or ECDSA keys.
resource "vyos_pki_key_pair" "site_b" {
  name       = "site-b"
  public_key = replace(file("site-b.pub.pem"), "/-----[^-]+-----|\\s/", "")
}
```

## Notes

- VyOS wants the text between the `BEGIN` and `END` lines of a PEM file, without line breaks. The `replace` function in the example makes it. The file must contain only one item, and no text outside of these lines.
- A private key must have the PKCS#8 format (`BEGIN PRIVATE KEY`). VyOS rejects `BEGIN RSA PRIVATE KEY`. To change the format, use `openssl pkcs8 -topk8 -nocrypt`. For a key from the `tls` provider, use `private_key_pem_pkcs8`.

## Schema

### Required

- `name` (String) Public and private keys. A change replaces the resource.

### Optional

- `private_key` (String, Sensitive) Private key in PEM format.
- `private_password_protected` (Boolean) Private key portion is password protected.
- `public_key` (String) Public key in PEM format.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_pki_key_pair.site_b 'site-b'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_pki_key_pair.site_b
  id = "site-b"
}
```

## Related documents

- [`vyos_ipsec_site_to_site_peer`](vyos_ipsec_site_to_site_peer.md)
