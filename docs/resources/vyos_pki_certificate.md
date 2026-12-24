---
page_title: "vyos_pki_certificate Resource"
subcategory: "PKI"
description: |-
  Puts a certificate and its private key on the router, or gets them from an ACME server such as Let's Encrypt.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_pki_certificate

Puts a certificate and its private key on the router, or gets them from an ACME server such as Let's Encrypt.

VyOS path: `pki certificate {name}`

## Example Usage

```hcl
# A certificate from a file. The private key must have the PKCS#8 format.
resource "vyos_pki_certificate" "web" {
  name        = "web"
  certificate = replace(file("server.pem"), "/-----[^-]+-----|\\s/", "")
  private_key = var.private_key
}

# A certificate from Let's Encrypt. VyOS gets and renews it.
resource "vyos_pki_certificate" "vpn" {
  name = "vpn"
  acme = {
    domain_names   = ["vpn.example.com"]
    email          = "admin@example.com"
    listen_address = "203.0.113.2"
  }
}
```

Declare `var.private_key` as an input variable with `sensitive = true`. Do not write secrets in the configuration.

## Notes

- VyOS wants the text between the `BEGIN` and `END` lines of a PEM file, without line breaks. The `replace` function in the example makes it. The file must contain only one item, and no text outside of these lines.
- A private key must have the PKCS#8 format (`BEGIN PRIVATE KEY`). VyOS rejects `BEGIN RSA PRIVATE KEY`. To change the format, use `openssl pkcs8 -topk8 -nocrypt`. For a key from the `tls` provider, use `private_key_pem_pkcs8`.
- For ACME, the server must reach TCP port 80 of the router at `listen_address`.
- To change the name while a different resource uses it, set `lifecycle { create_before_destroy = true }`. OpenTofu then makes the new object first. Set it also before you remove the object together with the reference.

## Schema

### Required

- `name` (String) Certificate. A change replaces the resource. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

### Optional

- `acme` (Object) Automatic Certificate Management Environment (ACME) request. See the [nested schema](#nested--acme).
- `certificate` (String) Certificate in PEM format.
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `private_key` (String, Sensitive) Private key in PEM format.
- `private_password_protected` (Boolean) Private key portion is password protected.
- `revoke` (Boolean) Include certificate in parent CRL.

<a id="nested--acme"></a>
### Nested schema for `acme`

Optional:

- `domain_names` (Set of String) Domain Name. Value: a domain name.
- `email` (String) Email address to associate with certificate. Value: a text that matches `[^\s@]+@([^\s@.,]+\.)+[^\s@.,]{2,}`.
- `listen_address` (String) Local IPv4 addresses to listen on. Value: an IPv4 address.
- `rsa_key_size` (String) Size of the RSA key. Values: `2048`, `3072` or `4096`. VyOS default: `2048`.
- `url` (String) Remote URL. VyOS default: `https://acme-v02.api.letsencrypt.org/directory`.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_pki_certificate.web 'web'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_pki_certificate.web
  id = "web"
}
```

## Related documents

- [`vyos_pki_ca`](vyos_pki_ca.md)
- [`vyos_haproxy`](vyos_haproxy.md)
- [`vyos_openconnect`](vyos_openconnect.md)
