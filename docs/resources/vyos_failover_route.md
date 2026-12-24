# vyos_failover_route

<!-- cmd/gen makes this file. Do not change it. -->

Failover IPv4 route.

VyOS path: `protocols failover route {prefix}`

The destroy operation also removes `protocols failover`, if it has no other content.

## Import

```bash
tofu import vyos_failover_route.example '<prefix>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `prefix` | string, required | Failover IPv4 route. A change replaces the resource. Rule: the VyOS format ipv4-prefix. |
| `dhcp_interfaces` | map of objects | See the section below. |
| `next_hops` | map of objects | Next-hop IPv4 router address. Key rule: the VyOS format ipv4-address. See the section below. |

### `dhcp_interfaces.<key>`

| Attribute | Type | Description |
|---|---|---|
| `check_policy` | string | Policy for check targets. VyOS default: `any-available`. |
| `check_port` | number | Port number used by connection. |
| `check_targets` | map of objects, required | See the section below. |
| `check_timeout` | number | Timeout between checks. VyOS default: `10`. |
| `check_type` | string | Check type. VyOS default: `icmp`. |
| `interface` | string | Interface. |
| `metric` | number | Route metric for this gateway. VyOS default: `1`. |
| `onlink` | bool | The next hop is directly connected to the interface, even if it does not match interface prefix. |

### `dhcp_interfaces.<key>.check_targets.<key>`

| Attribute | Type | Description |
|---|---|---|
| `interface` | string | Interface. |
| `vrf` | string | VRF instance name. |

### `next_hops.<key>`

| Attribute | Type | Description |
|---|---|---|
| `check_policy` | string | Policy for check targets. Rule: the pattern ^(?:(all-available\|any-available))$. VyOS default: `any-available`. |
| `check_port` | number | Port number used by connection. Rule: Port number must be in range 1 to 65535. |
| `check_targets` | map of objects, required | Check target address. Key rule: the VyOS format ipv4-address. See the section below. |
| `check_timeout` | number | Timeout between checks. Rule: the range 1 to 255. VyOS default: `10`. |
| `check_type` | string | Check type. Rule: the pattern ^(?:(arp\|icmp\|tcp))$. VyOS default: `icmp`. |
| `interface` | string, required | Gateway interface name. |
| `metric` | number | Route metric for this gateway. Rule: the range 1 to 255. VyOS default: `1`. |
| `onlink` | bool | The next hop is directly connected to the interface, even if it does not match interface prefix. |

### `next_hops.<key>.check_targets.<key>`

| Attribute | Type | Description |
|---|---|---|
| `interface` | string | Interface. |
| `vrf` | string | VRF instance name. |
