# vyos_qos_policy_fair_queue

<!-- cmd/gen makes this file. Do not change it. -->

Stochastic Fairness Queueing.

VyOS path: `qos policy fair-queue {name}`

## Import

```bash
tofu import vyos_qos_policy_fair_queue.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Stochastic Fairness Queueing. A change replaces the resource. Rule: Only alpha-numeric policy name allowed. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `hash_interval` | number | Interval in seconds for queue algorithm perturbation. VyOS default: `0`. |
| `queue_limit` | number | Upper limit of the SFQ. Rule: Queue limit must be in range 1 to 127. VyOS default: `127`. |
