# vyos_firewall_remote_group

<!-- cmd/gen makes this file. Do not change it. -->

VyOS path: `firewall group remote-group {name}`

## Import

```bash
tofu import vyos_firewall_remote_group.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | A change replaces the resource. |
| `description` | string | Description. |
| `url` | string, required | Remote URL. |
