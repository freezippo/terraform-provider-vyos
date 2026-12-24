# vyos_qos_traffic_match_group

<!-- cmd/gen makes this file. Do not change it. -->

Filter group for QoS policy.

VyOS path: `qos traffic-match-group {name}`

## Import

```bash
tofu import vyos_qos_traffic_match_group.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Filter group for QoS policy. A change replaces the resource. Rule: Match group name cannot start with hyphen. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `match_groups` | set of string | Filter group for QoS policy. |
| `matches` | map of objects | Class matching rule name. Key rule: Match queue name cannot start with hyphen. See the section below. |

### `matches.<key>`

| Attribute | Type | Description |
|---|---|---|
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `ip_destination_address` | string | IPv4 destination address for this match. Rule: the VyOS format ipv4-address or the VyOS format ipv4-prefix. |
| `ip_destination_port` | number | Port number used by connection. Rule: Port number must be in range 1 to 65535. |
| `ip_dscp` | string | Match on Differentiated Services Codepoint (DSCP). Rule: the pattern ^(?:(default\|reliability\|throughput\|lowdelay\|priority\|immediate\|flash\|flash-override\|critical\|internet\|network\|AF11\|AF12\|AF13\|AF21\|AF22\|AF23\|AF31\|AF32\|AF33\|AF41\|AF42\|AF43\|CS1\|CS2\|CS3\|CS4\|CS5\|CS6\|CS7\|EF))$ or the range 0 to 63. |
| `ip_max_length` | number | Maximum packet length. Rule: Maximum packet length is 65535. |
| `ip_protocol` | string | Protocol. |
| `ip_source_address` | string | IPv4 destination address for this match. Rule: the VyOS format ipv4-address or the VyOS format ipv4-prefix. |
| `ip_source_port` | number | Port number used by connection. Rule: Port number must be in range 1 to 65535. |
| `ip_tcp_ack` | bool | Match TCP ACK. |
| `ip_tcp_syn` | bool | Match TCP SYN. |
| `ipv6_destination_address` | string | IPv6 destination address for this match. |
| `ipv6_destination_port` | number | Port number used by connection. Rule: Port number must be in range 1 to 65535. |
| `ipv6_dscp` | string | Match on Differentiated Services Codepoint (DSCP). Rule: the pattern ^(?:(default\|reliability\|throughput\|lowdelay\|priority\|immediate\|flash\|flash-override\|critical\|internet\|network\|AF11\|AF12\|AF13\|AF21\|AF22\|AF23\|AF31\|AF32\|AF33\|AF41\|AF42\|AF43\|CS1\|CS2\|CS3\|CS4\|CS5\|CS6\|CS7\|EF))$ or the range 0 to 63. |
| `ipv6_max_length` | number | Maximum packet length. Rule: Maximum packet length is 65535. |
| `ipv6_protocol` | string | Protocol. |
| `ipv6_source_address` | string | IPv6 destination address for this match. |
| `ipv6_source_port` | number | Port number used by connection. Rule: Port number must be in range 1 to 65535. |
| `ipv6_tcp_ack` | bool | Match TCP ACK. |
| `ipv6_tcp_syn` | bool | Match TCP SYN. |
| `mark` | number | Match on mark applied by firewall. Rule: the range 0 to 4294967295. |
| `vif` | number | Virtual Local Area Network (VLAN) ID for this match. Rule: VLAN ID must be between 0 and 4095. |
