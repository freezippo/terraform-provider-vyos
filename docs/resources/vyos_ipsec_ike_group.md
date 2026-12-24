# vyos_ipsec_ike_group

<!-- cmd/gen makes this file. Do not change it. -->

Internet Key Exchange (IKE) group name.

VyOS path: `vpn ipsec ike-group {name}`

## Import

```bash
tofu import vyos_ipsec_ike_group.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Internet Key Exchange (IKE) group name. A change replaces the resource. |
| `close_action` | string | Action to take if a child SA is unexpectedly closed. Rule: the pattern ^(?:(none\|trap\|start))$. VyOS default: `none`. |
| `dead_peer_detection` | object | Dead Peer Detection (DPD). See the section below. |
| `disable_mobike` | bool | Disable MOBIKE Support (IKEv2 only). |
| `ikev2_reauth` | bool | Re-authentication of the remote peer during an IKE re-key (IKEv2 only). |
| `key_exchange` | string | IKE version. Rule: the pattern ^(?:(ikev1\|ikev2))$. |
| `lifetime` | number | IKE lifetime. Rule: the range 0 to 86400. VyOS default: `28800`. |
| `mode` | string | IKEv1 phase 1 mode. Rule: the pattern ^(?:(main\|aggressive))$. VyOS default: `main`. |
| `proposal` | map of objects | IKE proposal. See the section below. |

### `dead_peer_detection`

| Attribute | Type | Description |
|---|---|---|
| `action` | string | Keep-alive failure action. Rule: the pattern ^(?:(trap\|clear\|restart))$. VyOS default: `clear`. |
| `interval` | number | Keep-alive interval. Rule: the range 2 to 86400. VyOS default: `30`. |
| `timeout` | number | Dead Peer Detection keep-alive timeout (IKEv1 only). Rule: the range 2 to 86400. VyOS default: `120`. |

### `proposal.<key>`

| Attribute | Type | Description |
|---|---|---|
| `dh_group` | string | dh-grouphelp. Rule: the pattern ^(?:(1\|2\|5\|14\|15\|16\|17\|18\|19\|20\|21\|22\|23\|24\|25\|26\|27\|28\|29\|30\|31\|32))$. VyOS default: `2`. |
| `encryption` | string | Encryption algorithm. Rule: the pattern ^(?:(null\|aes128\|aes192\|aes256\|aes128ctr\|aes192ctr\|aes256ctr\|aes128ccm64\|aes192ccm64\|aes256ccm64\|aes128ccm96\|aes192ccm96\|aes256ccm96\|aes128ccm128\|aes192ccm128\|aes256ccm128\|aes128gcm64\|aes192gcm64\|aes256gcm64\|aes128gcm96\|aes192gcm96\|aes256gcm96\|aes128gcm128\|aes192gcm128\|aes256gcm128\|aes128gmac\|aes192gmac\|aes256gmac\|3des\|blowfish128\|blowfish192\|blowfish256\|camellia128\|camellia192\|camellia256\|camellia128ctr\|camellia192ctr\|camellia256ctr\|camellia128ccm64\|camellia192ccm64\|camellia256ccm64\|camellia128ccm96\|camellia192ccm96\|camellia256ccm96\|camellia128ccm128\|camellia192ccm128\|camellia256ccm128\|serpent128\|serpent192\|serpent256\|twofish128\|twofish192\|twofish256\|cast128\|chacha20poly1305))$. VyOS default: `aes128`. |
| `hash` | string | Hash algorithm. Rule: the pattern ^(?:(md5\|md5_128\|sha1\|sha1_160\|sha256\|sha256_96\|sha384\|sha512\|aesxcbc\|aescmac\|aes128gmac\|aes192gmac\|aes256gmac))$. VyOS default: `sha1`. |
| `prf` | string | Pseudo-Random Functions. Rule: the pattern ^(?:(prfmd5\|prfsha1\|prfaesxcbc\|prfaescmac\|prfsha256\|prfsha384\|prfsha512))$. |
