# vyos_qos_policy_fq_codel

<!-- cmd/gen makes this file. Do not change it. -->

Fair Queuing (FQ) with Controlled Delay (CoDel).

VyOS path: `qos policy fq-codel {name}`

## Import

```bash
tofu import vyos_qos_policy_fq_codel.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Fair Queuing (FQ) with Controlled Delay (CoDel). A change replaces the resource. Rule: Only alpha-numeric policy name allowed. |
| `codel_quantum` | number | Deficit in the fair queuing algorithm. Rule: Interval must be in range 0 to 1048576. VyOS default: `1514`. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `flows` | number | Number of flows into which the incoming packets are classified. Rule: Interval must be in range 1 to 65536. VyOS default: `1024`. |
| `interval` | number | Interval used to measure the delay. Rule: Interval must be in range 0 to 4294967295. VyOS default: `100`. |
| `queue_limit` | number | Upper limit of the queue. Rule: Queue limit must greater than 1 and less than 11000. VyOS default: `10240`. |
| `target` | number | Acceptable minimum standing/persistent queue delay. Rule: Delay must be in range 0 to 4294967295. VyOS default: `5`. |
