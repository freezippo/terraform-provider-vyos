# vyos_system_sysctl

<!-- cmd/gen makes this file. Do not change it. -->

Configure kernel parameters at runtime.

VyOS path: `system sysctl`

## Import

```bash
tofu import vyos_system_sysctl.example 'system sysctl'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `parameters` | map of objects, required | Sysctl key name. See the section below. |

### `parameters.<key>`

| Attribute | Type | Description |
|---|---|---|
| `value` | string, required | Sysctl configuration value. |
