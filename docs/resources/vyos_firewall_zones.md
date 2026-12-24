# vyos_firewall_zones

<!-- cmd/gen makes this file. Do not change it. -->

Firewall.

VyOS path: `firewall`

This resource manages only the attributes below. It ignores all other nodes of the path. The destroy operation removes only these attributes.

## Import

```bash
tofu import vyos_firewall_zones.example 'firewall'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `zones` | map of objects, required | Zone-policy. Key rule: the pattern ^(?:[a-zA-Z0-9][\w\-\.]\*)$. See the section below. |

### `zones.<key>`

| Attribute | Type | Description |
|---|---|---|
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

### `zones.<key>.from.<key>`

| Attribute | Type | Description |
|---|---|---|
| `ipv4_ruleset` | string | IPv4 firewall ruleset. |
| `ipv6_ruleset` | string | IPv6 firewall ruleset. |
