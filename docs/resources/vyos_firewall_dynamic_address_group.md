# vyos_firewall_dynamic_address_group

<!-- cmd/gen makes this file. Do not change it. -->

Firewall dynamic address group.

VyOS path: `firewall group dynamic-group address-group {name}`

## Import

```bash
tofu import vyos_firewall_dynamic_address_group.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Firewall dynamic address group. A change replaces the resource. Rule: Name of firewall group can only contain alphanumeric letters, hyphen, underscores and dot. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
