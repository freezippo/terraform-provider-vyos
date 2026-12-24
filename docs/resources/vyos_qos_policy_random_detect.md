# vyos_qos_policy_random_detect

<!-- cmd/gen makes this file. Do not change it. -->

Weighted Random Early Detect policy.

VyOS path: `qos policy random-detect {name}`

## Import

```bash
tofu import vyos_qos_policy_random_detect.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Weighted Random Early Detect policy. A change replaces the resource. Rule: Only alpha-numeric policy name allowed. |
| `bandwidth` | string | Available bandwidth for this policy. VyOS default: `auto`. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `precedences` | map of objects | IP precedence. Key rule: IP precedence value must be between 0 and 7. See the section below. |

### `precedences.<key>`

| Attribute | Type | Description |
|---|---|---|
| `average_packet` | number | Average packet size (bytes). Rule: Average packet size must be between 16 and 10240. VyOS default: `1024`. |
| `mark_probability` | string | Mark probability for random detection. VyOS default: `10`. |
| `maximum_threshold` | number | Maximum threshold for random detection. Rule: Threshold must be between 0 and 4096. VyOS default: `18`. |
| `minimum_threshold` | number | Minimum threshold for random detection. Rule: Threshold must be between 0 and 4096. |
| `queue_limit` | number | Maximum queue size. Rule: Queue limit must be greater than zero. |
