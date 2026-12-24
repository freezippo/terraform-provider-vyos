# vyos_firewall_port_group

<!-- cmd/gen makes this file. Do not change it. -->

Firewall port-group.

VyOS path: `firewall group port-group {name}`

## Import

```bash
tofu import vyos_firewall_port_group.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Firewall port-group. A change replaces the resource. Rule: Name of firewall group can only contain alphanumeric letters, hyphen, underscores and dot. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `includes` | set of string | Include another port-group. |
| `ports` | set of string | Port-group member. |
