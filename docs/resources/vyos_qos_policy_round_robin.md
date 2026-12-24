# vyos_qos_policy_round_robin

<!-- cmd/gen makes this file. Do not change it. -->

Deficit Round Robin Scheduler.

VyOS path: `qos policy round-robin {name}`

## Import

```bash
tofu import vyos_qos_policy_round_robin.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Deficit Round Robin Scheduler. A change replaces the resource. Rule: Only alpha-numeric policy name allowed. |
| `classes` | map of objects, required | Class ID. Key rule: Class identifier must be between 1 and 4095. See the section below. |
| `default_codel_quantum` | number | Deficit in the fair queuing algorithm. Rule: Interval must be in range 0 to 1048576. VyOS default: `1514`. |
| `default_flows` | number | Number of flows into which the incoming packets are classified. Rule: Interval must be in range 1 to 65536. VyOS default: `1024`. |
| `default_interval` | number | Interval used to measure the delay. Rule: Interval must be in range 0 to 4294967295. VyOS default: `100`. |
| `default_queue_limit` | number | Maximum queue size. Rule: Queue limit must be greater than zero. |
| `default_queue_type` | string | Queue type for default traffic. Rule: the pattern ^(?:(drop-tail\|fair-queue\|fq-codel\|priority\|random-detect))$. VyOS default: `fair-queue`. |
| `default_target` | number | Acceptable minimum standing/persistent queue delay. Rule: Delay must be in range 0 to 4294967295. VyOS default: `5`. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |

### `classes.<key>`

| Attribute | Type | Description |
|---|---|---|
| `codel_quantum` | number | Deficit in the fair queuing algorithm. Rule: Interval must be in range 0 to 1048576. VyOS default: `1514`. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `flows` | number | Number of flows into which the incoming packets are classified. Rule: Interval must be in range 1 to 65536. VyOS default: `1024`. |
| `interval` | number | Interval used to measure the delay. Rule: Interval must be in range 0 to 4294967295. VyOS default: `100`. |
| `match_groups` | set of string | Filter group for QoS policy. |
| `matches` | map of objects | Class matching rule name. Key rule: Match queue name cannot start with hyphen. See the section below. |
| `quantum` | number | Packet scheduling quantum. Rule: Quantum must be in range 1 to 4294967295. |
| `queue_limit` | number | Maximum queue size. Rule: Queue limit must be greater than zero. |
| `queue_type` | string | Queue type for default traffic. Rule: the pattern ^(?:(drop-tail\|fair-queue\|fq-codel\|priority\|random-detect))$. VyOS default: `drop-tail`. |
| `target` | number | Acceptable minimum standing/persistent queue delay. Rule: Delay must be in range 0 to 4294967295. VyOS default: `5`. |

### `classes.<key>.matches.<key>`

| Attribute | Type | Description |
|---|---|---|
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `ether_destination` | string | Ethernet destination address for this match. Rule: the VyOS format mac-address. |
| `ether_protocol` | string | Ethernet protocol for this match. |
| `ether_source` | string | Ethernet source address for this match. Rule: the VyOS format mac-address. |
| `interface` | string | Interface to use. |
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
