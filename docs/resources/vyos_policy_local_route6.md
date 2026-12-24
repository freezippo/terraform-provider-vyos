# vyos_policy_local_route6

<!-- cmd/gen makes this file. Do not change it. -->

IPv6 policy route of local traffic.

VyOS path: `policy local-route6`

## Import

```bash
tofu import vyos_policy_local_route6.example 'policy local-route6'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `rules` | map of objects, required | IPv6 policy local-route rule set number. Key rule: the range 1 to 32765. See the section below. |

### `rules.<key>`

| Attribute | Type | Description |
|---|---|---|
| `destination_addresses` | set of string | IPv6 address or prefix. Rule: the VyOS format ipv6-address or the VyOS format ipv6-prefix. |
| `destination_port` | number | Port number used by connection. Rule: Port number must be in range 1 to 65535. |
| `fwmark` | number | Match fwmark value. Rule: the range 1 to 2147483647. |
| `inbound_interface` | string | Inbound Interface. |
| `protocol` | string | Protocol to match (protocol name or number). |
| `set_table` | string | Routing table to forward packet with. |
| `set_vrf` | string | VRF to forward packet with. |
| `source_addresses` | set of string | IPv6 address or prefix. Rule: the VyOS format ipv6-address or the VyOS format ipv6-prefix. |
| `source_port` | number | Port number used by connection. Rule: Port number must be in range 1 to 65535. |
