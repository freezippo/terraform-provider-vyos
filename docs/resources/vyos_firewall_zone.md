# vyos_firewall_zone

<!-- cmd/gen makes this file. Do not change it. -->

Zone-policy.

VyOS path: `firewall zone {name}`

## Import

```bash
tofu import vyos_firewall_zone.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Zone-policy. A change replaces the resource. Rule: the pattern ^(?:[a-zA-Z0-9][\w\-\.]\*)$. |
| `default_action` | string | Default-action for traffic coming into this zone. Rule: the pattern ^(?:(drop\|reject))$. VyOS default: `drop`. |
| `default_log` | bool | Log packets hitting default-action. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `from` | map of objects | Zone from which to filter traffic. See the section below. |
| `interfaces` | set of string | Interfaces in this zone. |
| `intra_zone_action` | string | Action for intra-zone traffic. Rule: the pattern ^(?:(accept\|drop))$. |
| `intra_zone_ipv4_ruleset` | string | IPv4 firewall ruleset. |
| `intra_zone_ipv6_ruleset` | string | IPv6 firewall ruleset. |
| `local_zone` | bool | Zone to be local-zone. |
| `vrfs` | set of string | VRFs in this zone. |

### `from.<key>`

| Attribute | Type | Description |
|---|---|---|
| `ipv4_ruleset` | string | IPv4 firewall ruleset. |
| `ipv6_ruleset` | string | IPv6 firewall ruleset. |
