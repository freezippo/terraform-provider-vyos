# vyos_prefix_list6

<!-- cmd/gen makes this file. Do not change it. -->

IPv6 prefix-list filter.

VyOS path: `policy prefix-list6 {name}`

## Import

```bash
tofu import vyos_prefix_list6.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | IPv6 prefix-list filter. A change replaces the resource. Rule: Name of prefix-list6 can only contain alpha-numeric letters, hyphen and underscores. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `rule` | map of objects | Rule for this prefix-list6. Key rule: the range 1 to 65535. See the section below. |

### `rule.<key>`

| Attribute | Type | Description |
|---|---|---|
| `action` | string, required | Action to take on entries matching this rule. Rule: the pattern ^(?:(permit\|deny))$. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `ge` | number | Prefix length to match a netmask greater than or equal to it. Rule: the range 0 to 128. |
| `le` | number | Prefix length to match a netmask less than or equal to it. Rule: the range 0 to 128. |
| `prefix` | string, required | Prefix to match. Rule: the VyOS format ipv6-prefix. |
