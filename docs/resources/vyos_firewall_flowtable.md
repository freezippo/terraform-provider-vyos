# vyos_firewall_flowtable

<!-- cmd/gen makes this file. Do not change it. -->

Flowtable.

VyOS path: `firewall flowtable {name}`

## Import

```bash
tofu import vyos_firewall_flowtable.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Flowtable. A change replaces the resource. Rule: the pattern ^(?:[a-zA-Z0-9][\w\-\.]\*)$. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `interfaces` | set of string, required | Interfaces to use this flowtable. |
| `offload` | string | Offloading method. Rule: the pattern ^(?:(hardware\|software))$. VyOS default: `software`. |
