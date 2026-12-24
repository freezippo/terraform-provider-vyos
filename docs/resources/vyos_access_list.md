# vyos_access_list

<!-- cmd/gen makes this file. Do not change it. -->

IP access-list filter.

VyOS path: `policy access-list {number}`

## Import

```bash
tofu import vyos_access_list.example '<number>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `number` | string, required | IP access-list filter. A change replaces the resource. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `rule` | map of objects | Rule for this access-list. Key rule: the range 1 to 65535. See the section below. |

### `rule.<key>`

| Attribute | Type | Description |
|---|---|---|
| `action` | string, required | Action to take on entries matching this rule. Rule: the pattern ^(?:(permit\|deny))$. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `destination_any` | bool | Any IP address to match. |
| `destination_host` | string | Single host IP address to match. Rule: the VyOS format ipv4-address. |
| `destination_inverse_mask` | string | Network/netmask to match (requires network be defined). Rule: the VyOS format ipv4-address. |
| `destination_network` | string | Network/netmask to match (requires inverse-mask be defined). Rule: the VyOS format ipv4-address. |
| `source_any` | bool | Any IP address to match. |
| `source_host` | string | Single host IP address to match. Rule: the VyOS format ipv4-address. |
| `source_inverse_mask` | string | Network/netmask to match (requires network be defined). Rule: the VyOS format ipv4-address. |
| `source_network` | string | Network/netmask to match (requires inverse-mask be defined). Rule: the VyOS format ipv4-address. |
