# vyos_firewall_interface_group

<!-- cmd/gen makes this file. Do not change it. -->

Firewall interface-group.

VyOS path: `firewall group interface-group {name}`

## Import

```bash
tofu import vyos_firewall_interface_group.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Firewall interface-group. A change replaces the resource. Rule: Name of firewall group can only contain alphanumeric letters, hyphen, underscores and dot. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `includes` | set of string | Include another interface-group. |
| `interfaces` | set of string | Interface-group member. |
