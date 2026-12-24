---
page_title: "vyos_ipsec_ike_group Resource"
subcategory: "VPN"
description: |-
  Configures the encryption of the first phase of IPsec (IKE), which makes the connection between the two sides.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_ipsec_ike_group

Configures the encryption of the first phase of IPsec (IKE), which makes the connection between the two sides.

VyOS path: `vpn ipsec ike-group {name}`

## Example Usage

```hcl
resource "vyos_ipsec_ike_group" "modern" {
  name         = "IKE-MODERN"
  key_exchange = "ikev2"
  lifetime     = 28800

  dead_peer_detection = { action = "restart", interval = 15, timeout = 60 }

  proposal = {
    10 = { encryption = "aes256gcm128", hash = "sha256", dh_group = 19, prf = "prfsha256" }
    20 = { encryption = "aes256", hash = "sha256", dh_group = 14 }
  }
}
```

## Notes

- The two sides must have one proposal in common.
- Use `key_exchange = "ikev2"`, unless the other side knows only IKEv1.
- To change the name while a different resource uses it, set `lifecycle { create_before_destroy = true }`. OpenTofu then makes the new object first. Set it also before you remove the object together with the reference.

## Schema

### Required

- `name` (String) Internet Key Exchange (IKE) group name. A change replaces the resource.

### Optional

- `close_action` (String) Action to take if a child SA is unexpectedly closed. Values: `none`, `trap` or `start`. VyOS default: `none`.
- `dead_peer_detection` (Object) Dead Peer Detection (DPD). See the [nested schema](#nested--dead_peer_detection).
- `disable_mobike` (Boolean) Disable MOBIKE Support (IKEv2 only).
- `ikev2_reauth` (Boolean) Re-authentication of the remote peer during an IKE re-key (IKEv2 only).
- `key_exchange` (String) IKE version. Values: `ikev1` or `ikev2`.
- `lifetime` (Number) IKE lifetime. Value: 0 to 86400. VyOS default: `28800`.
- `mode` (String) IKEv1 phase 1 mode. Values: `main` or `aggressive`. VyOS default: `main`.
- `proposal` (Map of Object) IKE proposal. See the [nested schema](#nested--proposal).

<a id="nested--dead_peer_detection"></a>
### Nested schema for `dead_peer_detection`

Optional:

- `action` (String) Keep-alive failure action. Values: `trap`, `clear` or `restart`. VyOS default: `clear`.
- `interval` (Number) Keep-alive interval. Value: 2 to 86400. VyOS default: `30`.
- `timeout` (Number) Dead Peer Detection keep-alive timeout (IKEv1 only). Value: 2 to 86400. VyOS default: `120`.

<a id="nested--proposal"></a>
### Nested schema for `proposal.<key>`

Optional:

- `dh_group` (String) dh-grouphelp. Values: `1`, `2`, `5`, `14`, `15`, `16`, `17`, `18`, `19`, `20`, `21`, `22`, `23`, `24`, `25`, `26`, `27`, `28`, `29`, `30`, `31` or `32`. VyOS default: `2`.
- `encryption` (String) Encryption algorithm. Values: `null`, `aes128`, `aes192`, `aes256`, `aes128ctr`, `aes192ctr`, `aes256ctr`, `aes128ccm64`, `aes192ccm64`, `aes256ccm64`, `aes128ccm96`, `aes192ccm96`, `aes256ccm96`, `aes128ccm128`, `aes192ccm128`, `aes256ccm128`, `aes128gcm64`, `aes192gcm64`, `aes256gcm64`, `aes128gcm96`, `aes192gcm96`, `aes256gcm96`, `aes128gcm128`, `aes192gcm128`, `aes256gcm128`, `aes128gmac`, `aes192gmac`, `aes256gmac`, `3des`, `blowfish128`, `blowfish192`, `blowfish256`, `camellia128`, `camellia192`, `camellia256`, `camellia128ctr`, `camellia192ctr`, `camellia256ctr`, `camellia128ccm64`, `camellia192ccm64`, `camellia256ccm64`, `camellia128ccm96`, `camellia192ccm96`, `camellia256ccm96`, `camellia128ccm128`, `camellia192ccm128`, `camellia256ccm128`, `serpent128`, `serpent192`, `serpent256`, `twofish128`, `twofish192`, `twofish256`, `cast128` or `chacha20poly1305`. VyOS default: `aes128`.
- `hash` (String) Hash algorithm. Values: `md5`, `md5_128`, `sha1`, `sha1_160`, `sha256`, `sha256_96`, `sha384`, `sha512`, `aesxcbc`, `aescmac`, `aes128gmac`, `aes192gmac` or `aes256gmac`. VyOS default: `sha1`.
- `prf` (String) Pseudo-Random Functions. Values: `prfmd5`, `prfsha1`, `prfaesxcbc`, `prfaescmac`, `prfsha256`, `prfsha384` or `prfsha512`.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_ipsec_ike_group.modern 'IKE-MODERN'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_ipsec_ike_group.modern
  id = "IKE-MODERN"
}
```

## Related documents

- [`vyos_ipsec_esp_group`](vyos_ipsec_esp_group.md)
- [`vyos_ipsec_site_to_site_peer`](vyos_ipsec_site_to_site_peer.md)
- [Guide: Site-to-site VPN](../guides/site-to-site-vpn.md)
