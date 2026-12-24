# vyos_firewall_ipv6_address_group

<!-- cmd/gen makes this file. Do not change it. -->

Firewall ipv6-address-group.

VyOS path: `firewall group ipv6-address-group {name}`

## Import

```bash
tofu import vyos_firewall_ipv6_address_group.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Firewall ipv6-address-group. A change replaces the resource. Rule: Name of firewall group can only contain alphanumeric letters, hyphen, underscores and dot. |
| `addresses` | set of string | Address-group member. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `includes` | set of string | Include another ipv6-address-group. |
