# vyos_ipsec_esp_group

<!-- cmd/gen makes this file. Do not change it. -->

Encapsulating Security Payload (ESP) group name.

VyOS path: `vpn ipsec esp-group {name}`

## Import

```bash
tofu import vyos_ipsec_esp_group.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Encapsulating Security Payload (ESP) group name. A change replaces the resource. |
| `compression` | bool | Enable ESP compression. |
| `disable_rekey` | bool | Do not locally initiate a re-key of the SA, remote peer must re-key before expiration. |
| `life_bytes` | number | Security Association byte count to expire. Rule: the range 1024 to 26843545600000. |
| `life_packets` | number | Security Association packet count to expire. Rule: the range 1000 to 26843545600000. |
| `lifetime` | number | Security Association time to expire. Rule: the range 30 to 86400. VyOS default: `3600`. |
| `mode` | string | ESP mode. Rule: the pattern ^(?:(tunnel\|transport))$. VyOS default: `tunnel`. |
| `pfs` | string | ESP Perfect Forward Secrecy. Rule: the pattern ^(?:(enable\|dh-group1\|dh-group2\|dh-group5\|dh-group14\|dh-group15\|dh-group16\|dh-group17\|dh-group18\|dh-group19\|dh-group20\|dh-group21\|dh-group22\|dh-group23\|dh-group24\|dh-group25\|dh-group26\|dh-group27\|dh-group28\|dh-group29\|dh-group30\|dh-group31\|dh-group32\|disable))$. VyOS default: `enable`. |
| `proposal` | map of objects | ESP group proposal. See the section below. |

### `proposal.<key>`

| Attribute | Type | Description |
|---|---|---|
| `encryption` | string | Encryption algorithm. Rule: the pattern ^(?:(null\|aes128\|aes192\|aes256\|aes128ctr\|aes192ctr\|aes256ctr\|aes128ccm64\|aes192ccm64\|aes256ccm64\|aes128ccm96\|aes192ccm96\|aes256ccm96\|aes128ccm128\|aes192ccm128\|aes256ccm128\|aes128gcm64\|aes192gcm64\|aes256gcm64\|aes128gcm96\|aes192gcm96\|aes256gcm96\|aes128gcm128\|aes192gcm128\|aes256gcm128\|aes128gmac\|aes192gmac\|aes256gmac\|3des\|blowfish128\|blowfish192\|blowfish256\|camellia128\|camellia192\|camellia256\|camellia128ctr\|camellia192ctr\|camellia256ctr\|camellia128ccm64\|camellia192ccm64\|camellia256ccm64\|camellia128ccm96\|camellia192ccm96\|camellia256ccm96\|camellia128ccm128\|camellia192ccm128\|camellia256ccm128\|serpent128\|serpent192\|serpent256\|twofish128\|twofish192\|twofish256\|cast128\|chacha20poly1305))$. VyOS default: `aes128`. |
| `hash` | string | Hash algorithm. Rule: the pattern ^(?:(md5\|md5_128\|sha1\|sha1_160\|sha256\|sha256_96\|sha384\|sha512\|aesxcbc\|aescmac\|aes128gmac\|aes192gmac\|aes256gmac))$. VyOS default: `sha1`. |
