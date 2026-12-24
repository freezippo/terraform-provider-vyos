---
page_title: "vyos_ipsec_psk Resource"
subcategory: "VPN"
description: |-
  Configures a pre-shared key for IPsec.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_ipsec_psk

Configures a pre-shared key for IPsec. The key applies to the connection between the IDs in `ids`.

VyOS path: `vpn ipsec authentication psk {name}`

## Example Usage

```hcl
resource "vyos_ipsec_psk" "site_b" {
  name   = "site-b"
  ids    = ["203.0.113.2", "198.51.100.2"] # the local ID and the remote ID
  secret = var.site_b_psk
}
```

Declare `var.site_b_psk` as an input variable with `sensitive = true`. Do not write secrets in the configuration.

## Notes

- Write the local ID and the remote ID of the peer in `ids`. If they do not agree, the authentication fails.
- To make a good key, use `openssl rand -base64 32`.

## Schema

### Required

- `ids` (Set of String) ID for authentication.
- `name` (String) Pre-shared key name. A change replaces the resource.
- `secret` (String, Sensitive) IKE pre-shared secret key.

### Optional

- `dhcp_interfaces` (Set of String) DHCP interface supplying next-hop IP address.
- `secret_type` (String) Format of the secret. VyOS default: `plaintext`.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_ipsec_psk.site_b 'site-b'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_ipsec_psk.site_b
  id = "site-b"
}
```

## Related documents

- [`vyos_ipsec_site_to_site_peer`](vyos_ipsec_site_to_site_peer.md)
- [Guide: Site-to-site VPN](../guides/site-to-site-vpn.md)
