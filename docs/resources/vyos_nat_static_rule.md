# vyos_nat_static_rule

<!-- cmd/gen makes this file. Do not change it. -->

Rule number for NAT.

VyOS path: `nat static rule {rule}`

## Import

```bash
tofu import vyos_nat_static_rule.example '<rule>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `rule` | string, required | Rule number for NAT. A change replaces the resource. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `destination_address` | string, required | IP address, prefix. Rule: the VyOS format ipv4-address or the VyOS format ipv4-prefix. |
| `inbound_interface` | string, required | Inbound interface of NAT traffic. |
| `log` | bool | Log packets hitting this rule. |
| `translation_address` | string, required | IP address, prefix. Rule: the VyOS format ipv4-address or the VyOS format ipv4-prefix. |
