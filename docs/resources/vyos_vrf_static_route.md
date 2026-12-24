# vyos_vrf_static_route

<!-- cmd/gen makes this file. Do not change it. -->

Static IPv4 route.

VyOS path: `vrf name {vrf} protocols static route {prefix}`

The destroy operation also removes `vrf name {vrf} protocols`, if it has no other content.

## Import

```bash
tofu import vyos_vrf_static_route.example '<vrf> <prefix>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `vrf` | string, required | Virtual Routing and Forwarding instance. A change replaces the resource. Rule: VRF instance name must be 15 characters or less and can not be named as regular network interfaces. A name must starts from a letter. |
| `prefix` | string, required | Static IPv4 route. A change replaces the resource. Rule: the VyOS format ipv4-prefix. |
| `blackhole` | object | Silently discard pkts when matched. See the section below. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `dhcp_interfaces` | set of string | DHCP interface supplying next-hop IP address. |
| `interface` | map of objects | Next-hop IPv4 router interface. See the section below. |
| `next_hop` | map of objects | Next-hop IPv4 router address. Key rule: the VyOS format ipv4-address. See the section below. |
| `reject` | object | Emit an ICMP unreachable when matched. See the section below. |

### `blackhole`

| Attribute | Type | Description |
|---|---|---|
| `distance` | number | Distance for this route. Rule: the range 1 to 255. |
| `tag` | number | Tag value for this route. Rule: the range 1 to 4294967295. |

### `interface.<key>`

| Attribute | Type | Description |
|---|---|---|
| `disable` | bool | Disable instance. |
| `distance` | number | Distance for this route. Rule: the range 1 to 255. |
| `segments` | string |  |
| `vrf` | string | VRF to leak route. Rule: the pattern ^(?:(default))$ or the VyOS format vrf-name. |

### `next_hop.<key>`

| Attribute | Type | Description |
|---|---|---|
| `bfd` | object | BFD monitoring. See the section below. |
| `disable` | bool | Disable instance. |
| `distance` | number | Distance for this route. Rule: the range 1 to 255. |
| `interface` | string | Gateway interface name. |
| `segments` | string |  |
| `vrf` | string | VRF to leak route. Rule: the pattern ^(?:(default))$ or the VyOS format vrf-name. |

### `next_hop.<key>.bfd`

| Attribute | Type | Description |
|---|---|---|
| `multi_hop_source_address` | string |  |
| `profile` | string | Use settings from BFD profile. |

### `reject`

| Attribute | Type | Description |
|---|---|---|
| `distance` | number | Distance for this route. Rule: the range 1 to 255. |
| `tag` | number | Tag value for this route. Rule: the range 1 to 4294967295. |
