# vyos_qos_policy_shaper

<!-- cmd/gen makes this file. Do not change it. -->

Traffic shaping based policy (Hierarchy Token Bucket).

VyOS path: `qos policy shaper {name}`

## Import

```bash
tofu import vyos_qos_policy_shaper.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Traffic shaping based policy (Hierarchy Token Bucket). A change replaces the resource. Rule: Only alpha-numeric policy name allowed. |
| `bandwidth` | string | Available bandwidth for this policy. VyOS default: `auto`. |
| `classes` | map of objects | Class ID. Key rule: Class identifier must be between 2 and 4095. See the section below. |
| `default_average_packet` | number | Average packet size (bytes). Rule: Average packet size must be between 16 and 10240. VyOS default: `1024`. |
| `default_bandwidth` | string | Available bandwidth for this policy. |
| `default_burst` | string | Burst size for this class. VyOS default: `15k`. |
| `default_ceiling` | string | Bandwidth limit for this class. |
| `default_codel_quantum` | number | Deficit in the fair queuing algorithm. Rule: Interval must be in range 0 to 1048576. VyOS default: `1514`. |
| `default_flows` | number | Number of flows into which the incoming packets are classified. Rule: Interval must be in range 1 to 65536. VyOS default: `1024`. |
| `default_interval` | number | Interval used to measure the delay. Rule: Interval must be in range 0 to 4294967295. VyOS default: `100`. |
| `default_mark_probability` | string | Mark probability for random detection. VyOS default: `10`. |
| `default_maximum_threshold` | number | Maximum threshold for random detection. Rule: Threshold must be between 0 and 4096. VyOS default: `18`. |
| `default_minimum_threshold` | number | Minimum threshold for random detection. Rule: Threshold must be between 0 and 4096. |
| `default_priority` | number | Priority for usage of excess bandwidth. Rule: Priority must be between 0 and 7. VyOS default: `20`. |
| `default_queue_limit` | number | Maximum queue size. Rule: Queue limit must be greater than zero. |
| `default_queue_type` | string | Queue type for default traffic. Rule: the pattern ^(?:(drop-tail\|fair-queue\|fq-codel\|priority\|random-detect))$. VyOS default: `fq-codel`. |
| `default_set_dscp` | string | Change the Differentiated Services (DiffServ) field in the IP header. Rule: Priority must be between 0 and 63. |
| `default_target` | number | Acceptable minimum standing/persistent queue delay. Rule: Delay must be in range 0 to 4294967295. VyOS default: `5`. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |

### `classes.<key>`

| Attribute | Type | Description |
|---|---|---|
| `average_packet` | number | Average packet size (bytes). Rule: Average packet size must be between 16 and 10240. VyOS default: `1024`. |
| `bandwidth` | string | Available bandwidth for this policy. VyOS default: `auto`. |
| `burst` | string | Burst size for this class. VyOS default: `15k`. |
| `ceiling` | string | Bandwidth limit for this class. |
| `codel_quantum` | number | Deficit in the fair queuing algorithm. Rule: Interval must be in range 0 to 1048576. VyOS default: `1514`. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `flows` | number | Number of flows into which the incoming packets are classified. Rule: Interval must be in range 1 to 65536. VyOS default: `1024`. |
| `interval` | number | Interval used to measure the delay. Rule: Interval must be in range 0 to 4294967295. VyOS default: `100`. |
| `mark_probability` | string | Mark probability for random detection. VyOS default: `10`. |
| `match_groups` | set of string | Filter group for QoS policy. |
| `matches` | map of objects | Class matching rule name. Key rule: Match queue name cannot start with hyphen. See the section below. |
| `maximum_threshold` | number | Maximum threshold for random detection. Rule: Threshold must be between 0 and 4096. VyOS default: `18`. |
| `minimum_threshold` | number | Minimum threshold for random detection. Rule: Threshold must be between 0 and 4096. |
| `priority` | number | Priority for rule evaluation. Rule: Priority must be between 0 and 20. |
| `queue_limit` | number | Maximum queue size. Rule: Queue limit must be greater than zero. |
| `queue_type` | string | Queue type for default traffic. Rule: the pattern ^(?:(drop-tail\|fair-queue\|fq-codel\|priority\|random-detect))$. VyOS default: `fq-codel`. |
| `set_dscp` | string | Change the Differentiated Services (DiffServ) field in the IP header. Rule: Priority must be between 0 and 63. |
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
