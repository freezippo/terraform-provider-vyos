# vyos_qos_policy_drop_tail

<!-- cmd/gen makes this file. Do not change it. -->

Packet limited First In, First Out queue.

VyOS path: `qos policy drop-tail {name}`

## Import

```bash
tofu import vyos_qos_policy_drop_tail.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Packet limited First In, First Out queue. A change replaces the resource. Rule: Only alpha-numeric policy name allowed. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `queue_limit` | number | Maximum queue size. Rule: Queue limit must be greater than zero. |
