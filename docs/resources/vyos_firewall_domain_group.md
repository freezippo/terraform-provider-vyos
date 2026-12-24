# vyos_firewall_domain_group

<!-- cmd/gen makes this file. Do not change it. -->

Firewall domain-group.

VyOS path: `firewall group domain-group {name}`

## Import

```bash
tofu import vyos_firewall_domain_group.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Firewall domain-group. A change replaces the resource. Rule: Name of domain-group can only contain alphanumeric letters, hyphen, underscores and not start with numeric. |
| `addresses` | set of string | Domain-group member. Rule: the VyOS format fqdn. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
