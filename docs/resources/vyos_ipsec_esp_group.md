---
page_title: "vyos_ipsec_esp_group Resource"
subcategory: "VPN"
description: |-
  Configures the encryption of the second phase of IPsec (ESP), which protects the data.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_ipsec_esp_group

Configures the encryption of the second phase of IPsec (ESP), which protects the data.

VyOS path: `vpn ipsec esp-group {name}`

## Example Usage

```hcl
resource "vyos_ipsec_esp_group" "modern" {
  name     = "ESP-MODERN"
  lifetime = 3600
  pfs      = "dh-group19"

  proposal = {
    10 = { encryption = "aes256gcm128", hash = "sha256" }
    20 = { encryption = "aes256", hash = "sha256" }
  }
}
```

## Notes

- The two sides must have one proposal in common, and the same `pfs`.
- To change the name while a different resource uses it, set `lifecycle { create_before_destroy = true }`. OpenTofu then makes the new object first. Set it also before you remove the object together with the reference.

## Schema

### Required

- `name` (String) Encapsulating Security Payload (ESP) group name. A change replaces the resource.

### Optional

- `compression` (Boolean) Enable ESP compression.
- `disable_rekey` (Boolean) Do not locally initiate a re-key of the SA, remote peer must re-key before expiration.
- `life_bytes` (Number) Security Association byte count to expire. Value: 1024 to 26843545600000.
- `life_packets` (Number) Security Association packet count to expire. Value: 1000 to 26843545600000.
- `lifetime` (Number) Security Association time to expire. Value: 30 to 86400. VyOS default: `3600`.
- `mode` (String) ESP mode. Values: `tunnel` or `transport`. VyOS default: `tunnel`.
- `pfs` (String) ESP Perfect Forward Secrecy. Values: `enable`, `dh-group1`, `dh-group2`, `dh-group5`, `dh-group14`, `dh-group15`, `dh-group16`, `dh-group17`, `dh-group18`, `dh-group19`, `dh-group20`, `dh-group21`, `dh-group22`, `dh-group23`, `dh-group24`, `dh-group25`, `dh-group26`, `dh-group27`, `dh-group28`, `dh-group29`, `dh-group30`, `dh-group31`, `dh-group32` or `disable`. VyOS default: `enable`.
- `proposal` (Map of Object) ESP group proposal. See the [nested schema](#nested--proposal).

<a id="nested--proposal"></a>
### Nested schema for `proposal.<key>`

Optional:

- `encryption` (String) Encryption algorithm. Values: `null`, `aes128`, `aes192`, `aes256`, `aes128ctr`, `aes192ctr`, `aes256ctr`, `aes128ccm64`, `aes192ccm64`, `aes256ccm64`, `aes128ccm96`, `aes192ccm96`, `aes256ccm96`, `aes128ccm128`, `aes192ccm128`, `aes256ccm128`, `aes128gcm64`, `aes192gcm64`, `aes256gcm64`, `aes128gcm96`, `aes192gcm96`, `aes256gcm96`, `aes128gcm128`, `aes192gcm128`, `aes256gcm128`, `aes128gmac`, `aes192gmac`, `aes256gmac`, `3des`, `blowfish128`, `blowfish192`, `blowfish256`, `camellia128`, `camellia192`, `camellia256`, `camellia128ctr`, `camellia192ctr`, `camellia256ctr`, `camellia128ccm64`, `camellia192ccm64`, `camellia256ccm64`, `camellia128ccm96`, `camellia192ccm96`, `camellia256ccm96`, `camellia128ccm128`, `camellia192ccm128`, `camellia256ccm128`, `serpent128`, `serpent192`, `serpent256`, `twofish128`, `twofish192`, `twofish256`, `cast128` or `chacha20poly1305`. VyOS default: `aes128`.
- `hash` (String) Hash algorithm. Values: `md5`, `md5_128`, `sha1`, `sha1_160`, `sha256`, `sha256_96`, `sha384`, `sha512`, `aesxcbc`, `aescmac`, `aes128gmac`, `aes192gmac` or `aes256gmac`. VyOS default: `sha1`.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_ipsec_esp_group.modern 'ESP-MODERN'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_ipsec_esp_group.modern
  id = "ESP-MODERN"
}
```

## Related documents

- [`vyos_ipsec_ike_group`](vyos_ipsec_ike_group.md)
- [`vyos_ipsec_site_to_site_peer`](vyos_ipsec_site_to_site_peer.md)
- [Guide: Site-to-site VPN](../guides/site-to-site-vpn.md)
