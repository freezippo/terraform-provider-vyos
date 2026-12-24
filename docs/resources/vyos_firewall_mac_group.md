# vyos_firewall_mac_group

<!-- cmd/gen makes this file. Do not change it. -->

Firewall mac-group.

VyOS path: `firewall group mac-group {name}`

## Import

```bash
tofu import vyos_firewall_mac_group.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Firewall mac-group. A change replaces the resource. Rule: Name of firewall group can only contain alphanumeric letters, hyphen, underscores and dot. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `includes` | set of string | Include another mac-group. |
| `mac_addresses` | set of string | Mac-group member. Rule: the VyOS format mac-address. |
