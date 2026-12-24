# vyos_qos_policy_rate_control

<!-- cmd/gen makes this file. Do not change it. -->

Rate limiting policy (Token Bucket Filter).

VyOS path: `qos policy rate-control {name}`

## Import

```bash
tofu import vyos_qos_policy_rate_control.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Rate limiting policy (Token Bucket Filter). A change replaces the resource. Rule: Only alpha-numeric policy name allowed. |
| `bandwidth` | string | Available bandwidth for this policy. |
| `burst` | string | Burst size for this class. VyOS default: `15k`. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `latency` | number | Maximum latency. Rule: Threshold must be between 0 and 4096. VyOS default: `50`. |
