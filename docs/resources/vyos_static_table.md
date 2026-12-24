# vyos_static_table

<!-- cmd/gen makes this file. Do not change it. -->

Policy route table number.

VyOS path: `protocols static table {table}`

The destroy operation also removes `protocols static`, if it has no other content.

## Import

```bash
tofu import vyos_static_table.example '<table>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `table` | string, required | Policy route table number. A change replaces the resource. Rule: the range 1 to 200. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `routes` | map of objects | Static IPv4 route. Key rule: the VyOS format ipv4-prefix. See the section below. |
| `routes6` | map of objects | Static IPv6 route. Key rule: the VyOS format ipv6-prefix. See the section below. |

### `routes.<key>`

| Attribute | Type | Description |
|---|---|---|
| `blackhole` | object | Silently discard pkts when matched. See the section below. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `dhcp_interfaces` | set of string | DHCP interface supplying next-hop IP address. |
| `interface` | map of objects | Next-hop IPv4 router interface. See the section below. |
| `next_hop` | map of objects | Next-hop IPv4 router address. Key rule: the VyOS format ipv4-address. See the section below. |
| `reject` | object | Emit an ICMP unreachable when matched. See the section below. |

### `routes.<key>.blackhole`

| Attribute | Type | Description |
|---|---|---|
| `distance` | number | Distance for this route. Rule: the range 1 to 255. |
| `tag` | number | Tag value for this route. Rule: the range 1 to 4294967295. |

### `routes.<key>.interface.<key>`

| Attribute | Type | Description |
|---|---|---|
| `disable` | bool | Disable instance. |
| `distance` | number | Distance for this route. Rule: the range 1 to 255. |
| `segments` | string |  |
| `vrf` | string | VRF to leak route. Rule: the pattern ^(?:(default))$ or the VyOS format vrf-name. |

### `routes.<key>.next_hop.<key>`

| Attribute | Type | Description |
|---|---|---|
| `bfd` | object | BFD monitoring. See the section below. |
| `disable` | bool | Disable instance. |
| `distance` | number | Distance for this route. Rule: the range 1 to 255. |
| `interface` | string | Gateway interface name. |
| `segments` | string |  |
| `vrf` | string | VRF to leak route. Rule: the pattern ^(?:(default))$ or the VyOS format vrf-name. |

### `routes.<key>.next_hop.<key>.bfd`

| Attribute | Type | Description |
|---|---|---|
| `multi_hop_source_address` | string |  |
| `profile` | string | Use settings from BFD profile. |

### `routes.<key>.reject`

| Attribute | Type | Description |
|---|---|---|
| `distance` | number | Distance for this route. Rule: the range 1 to 255. |
| `tag` | number | Tag value for this route. Rule: the range 1 to 4294967295. |

### `routes6.<key>`

| Attribute | Type | Description |
|---|---|---|
| `blackhole` | object | Silently discard pkts when matched. See the section below. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `interface` | map of objects | IPv6 gateway interface name. See the section below. |
| `next_hop` | map of objects | IPv6 gateway address. Key rule: the VyOS format ipv6-address. See the section below. |
| `reject` | object | Emit an ICMP unreachable when matched. See the section below. |

### `routes6.<key>.blackhole`

| Attribute | Type | Description |
|---|---|---|
| `distance` | number | Distance for this route. Rule: the range 1 to 255. |
| `tag` | number | Tag value for this route. Rule: the range 1 to 4294967295. |

### `routes6.<key>.interface.<key>`

| Attribute | Type | Description |
|---|---|---|
| `disable` | bool | Disable instance. |
| `distance` | number | Distance for this route. Rule: the range 1 to 255. |
| `segments` | string | SRv6 segments. |
| `vrf` | string | VRF to leak route. Rule: the pattern ^(?:(default))$ or the VyOS format vrf-name. |

### `routes6.<key>.next_hop.<key>`

| Attribute | Type | Description |
|---|---|---|
| `bfd` | object | BFD monitoring. See the section below. |
| `disable` | bool | Disable instance. |
| `distance` | number | Distance for this route. Rule: the range 1 to 255. |
| `interface` | string | Gateway interface name. |
| `segments` | string | SRv6 segments. |
| `vrf` | string | VRF to leak route. Rule: the pattern ^(?:(default))$ or the VyOS format vrf-name. |

### `routes6.<key>.next_hop.<key>.bfd`

| Attribute | Type | Description |
|---|---|---|
| `multi_hop_source_address` | string |  |
| `profile` | string | Use settings from BFD profile. |

### `routes6.<key>.reject`

| Attribute | Type | Description |
|---|---|---|
| `distance` | number | Distance for this route. Rule: the range 1 to 255. |
| `tag` | number | Tag value for this route. Rule: the range 1 to 4294967295. |
