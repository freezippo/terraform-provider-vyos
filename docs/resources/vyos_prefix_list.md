# vyos_prefix_list

<!-- cmd/gen makes this file. Do not change it. -->

IP prefix-list filter.

VyOS path: `policy prefix-list {name}`

## Import

```bash
tofu import vyos_prefix_list.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | IP prefix-list filter. A change replaces the resource. Rule: Name of prefix-list can only contain alpha-numeric letters, hyphen and underscores. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `rule` | map of objects | Rule for this prefix-list. Key rule: the range 1 to 65535. See the section below. |

### `rule.<key>`

| Attribute | Type | Description |
|---|---|---|
| `action` | string, required | Action to take on entries matching this rule. Rule: the pattern ^(?:(permit\|deny))$. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `ge` | number | Prefix length to match a netmask greater than or equal to it. Rule: the range 0 to 32. |
| `le` | number | Prefix length to match a netmask less than or equal to it. Rule: the range 0 to 32. |
| `prefix` | string, required | Prefix to match. Rule: the VyOS format ipv4-prefix. |
