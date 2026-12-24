# vyos_qos_policy_network_emulator

<!-- cmd/gen makes this file. Do not change it. -->

Network emulator policy.

VyOS path: `qos policy network-emulator {name}`

## Import

```bash
tofu import vyos_qos_policy_network_emulator.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Network emulator policy. A change replaces the resource. Rule: Only alpha-numeric policy name allowed. |
| `bandwidth` | string | Available bandwidth for this policy. |
| `corruption` | number | Introducing error in a random position for chosen percent of packets. Rule: Priority must be between 0 and 100. |
| `delay` | number | Adds delay to packets outgoing to chosen network interface. Rule: Priority must be between 0 and 65535. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `duplicate` | number | Cosen percent of packets is duplicated before queuing them. Rule: Priority must be between 0 and 100. |
| `loss` | number | Add independent loss probability to the packets outgoing to chosen network interface. Rule: Must be between 0 and 100. |
| `queue_limit` | number | Maximum queue size. Rule: Queue limit must be greater than zero. |
| `reordering` | number | Emulated packet reordering percentage. Rule: Must be between 0 and 100. |
