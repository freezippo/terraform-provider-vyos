# vyos_firewall_ipv6_dynamic_address_group

<!-- cmd/gen makes this file. Do not change it. -->

Firewall dynamic IPv6 address group.

VyOS path: `firewall group dynamic-group ipv6-address-group {name}`

## Import

```bash
tofu import vyos_firewall_ipv6_dynamic_address_group.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Firewall dynamic IPv6 address group. A change replaces the resource. Rule: the pattern ^(?:[a-zA-Z0-9][\w\-\.]\*)$. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
