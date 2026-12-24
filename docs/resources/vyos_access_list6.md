# vyos_access_list6

<!-- cmd/gen makes this file. Do not change it. -->

IPv6 access-list filter.

VyOS path: `policy access-list6 {name}`

## Import

```bash
tofu import vyos_access_list6.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | IPv6 access-list filter. A change replaces the resource. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `rule` | map of objects | Rule for this access-list6. Key rule: the range 1 to 65535. See the section below. |

### `rule.<key>`

| Attribute | Type | Description |
|---|---|---|
| `action` | string, required | Action to take on entries matching this rule. Rule: the pattern ^(?:(permit\|deny))$. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `source_any` | bool | Any IP address to match. |
| `source_exact_match` | bool | Exact match of the network prefixes. |
| `source_network` | string | Network/netmask to match. Rule: the VyOS format ipv6-prefix. |
