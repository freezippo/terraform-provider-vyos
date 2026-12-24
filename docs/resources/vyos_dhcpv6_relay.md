# vyos_dhcpv6_relay

<!-- cmd/gen makes this file. Do not change it. -->

DHCPv6 Relay Agent parameters.

VyOS path: `service dhcpv6-relay`

## Import

```bash
tofu import vyos_dhcpv6_relay.example 'service dhcpv6-relay'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `disable` | bool | Disable instance. |
| `listen_interfaces` | map of objects, required | Interface for DHCPv6 Relay Agent to listen for requests. See the section below. |
| `max_hop_count` | number | Maximum hop count for which requests will be processed. Rule: max-hop-count must be a value between 1 and 255. VyOS default: `10`. |
| `upstream_interfaces` | map of objects, required | Interface for DHCPv6 Relay Agent forward requests out. See the section below. |
| `use_interface_id_option` | bool | Option to set DHCPv6 interface-ID option. |

### `listen_interfaces.<key>`

| Attribute | Type | Description |
|---|---|---|
| `address` | string | IPv6 address on listen-interface listen for requests on. Rule: the VyOS format ipv6-address. |

### `upstream_interfaces.<key>`

| Attribute | Type | Description |
|---|---|---|
| `addresses` | set of string, required | IPv6 address to forward requests to. Rule: the VyOS format ipv6-address. |
