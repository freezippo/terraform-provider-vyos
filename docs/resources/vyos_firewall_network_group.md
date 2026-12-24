# vyos_firewall_network_group

<!-- cmd/gen makes this file. Do not change it. -->

Firewall network-group.

VyOS path: `firewall group network-group {name}`

## Import

```bash
tofu import vyos_firewall_network_group.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Firewall network-group. A change replaces the resource. Rule: Name of firewall group can only contain alphanumeric letters, hyphen, underscores and dot. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `includes` | set of string | Include another network-group. |
| `networks` | set of string | Network-group member. Rule: the VyOS format ipv4-prefix. |
