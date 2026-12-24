# vyos_as_path_list

<!-- cmd/gen makes this file. Do not change it. -->

Add a BGP autonomous system path filter.

VyOS path: `policy as-path-list {name}`

## Import

```bash
tofu import vyos_as_path_list.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Add a BGP autonomous system path filter. A change replaces the resource. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `rule` | map of objects | Rule for this as-path-list. Key rule: the range 1 to 65535. See the section below. |

### `rule.<key>`

| Attribute | Type | Description |
|---|---|---|
| `action` | string, required | Action to take on entries matching this rule. Rule: the pattern ^(?:(permit\|deny))$. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `regex` | string, required | Regular expression to match against an AS path. |
