# vyos_qos_interface

<!-- cmd/gen makes this file. Do not change it. -->

Interface to apply QoS policy.

VyOS path: `qos interface {name}`

## Import

```bash
tofu import vyos_qos_interface.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Interface to apply QoS policy. A change replaces the resource. |
| `egress` | string | Interface egress traffic policy. Rule: Only alpha-numeric policy name allowed. |
| `ingress` | string | Interface ingress traffic policy. Rule: Only alpha-numeric policy name allowed. |
