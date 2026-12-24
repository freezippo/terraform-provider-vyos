# vyos_dhcp_relay

<!-- cmd/gen makes this file. Do not change it. -->

Host Configuration Protocol (DHCP) relay agent.

VyOS path: `service dhcp-relay`

## Import

```bash
tofu import vyos_dhcp_relay.example 'service dhcp-relay'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `disable` | bool | Disable instance. |
| `interfaces` | set of string | Interface to use. |
| `listen_interfaces` | set of string | Interface for DHCP Relay Agent to listen for requests. |
| `relay_options_hop_count` | number | Policy to discard packets that have reached specified hop-count. Rule: hop-count must be a value between 1 and 255. VyOS default: `10`. |
| `relay_options_max_size` | number | Maximum packet size to send to a DHCPv4/BOOTP server. Rule: max-size must be a value between 64 and 1400. VyOS default: `576`. |
| `relay_options_relay_agents_packets` | string | Policy to handle incoming DHCPv4 packets which already contain relay agent options. Rule: the pattern ^(?:(append\|replace\|forward\|discard))$. VyOS default: `forward`. |
| `servers` | set of string, required | DHCP server address. Rule: the VyOS format ipv4-address. |
| `upstream_interfaces` | set of string | Interface for DHCP Relay Agent forward requests out. |
