# vyos_extcommunity_list

<!-- cmd/gen makes this file. Do not change it. -->

Add a BGP extended community list entry.

VyOS path: `policy extcommunity-list {name}`

## Import

```bash
tofu import vyos_extcommunity_list.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Add a BGP extended community list entry. A change replaces the resource. Rule: Should be an alphanumeric name. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `rule` | map of objects | Rule for this BGP extended community list. Key rule: the range 1 to 65535. See the section below. |

### `rule.<key>`

| Attribute | Type | Description |
|---|---|---|
| `action` | string, required | Action to take on entries matching this rule. Rule: the pattern ^(?:(permit\|deny))$. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `regex` | string, required | Regular expression to match against an extended community list. |
