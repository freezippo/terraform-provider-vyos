# vyos_qos_policy_limiter

<!-- cmd/gen makes this file. Do not change it. -->

Traffic input limiting policy.

VyOS path: `qos policy limiter {name}`

## Import

```bash
tofu import vyos_qos_policy_limiter.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Traffic input limiting policy. A change replaces the resource. Rule: Only alpha-numeric policy name allowed. |
| `classes` | map of objects | Class ID. Key rule: Class identifier must be between 1 and 4090. See the section below. |
| `default_bandwidth` | string | Available bandwidth for this policy. |
| `default_burst` | string | Burst size for this class. VyOS default: `15k`. |
| `default_exceed` | string | Default action for packets exceeding the limiter. Rule: the pattern ^(?:(continue\|drop\|ok\|reclassify\|pipe))$. VyOS default: `drop`. |
| `default_mtu` | number | MTU size for this class. Rule: the range 256 to 65535. |
| `default_not_exceed` | string | Default action for packets not exceeding the limiter. Rule: the pattern ^(?:(continue\|drop\|ok\|reclassify\|pipe))$. VyOS default: `ok`. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |

### `classes.<key>`

| Attribute | Type | Description |
|---|---|---|
| `bandwidth` | string | Available bandwidth for this policy. |
| `burst` | string | Burst size for this class. VyOS default: `15k`. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `exceed` | string | Default action for packets exceeding the limiter. Rule: the pattern ^(?:(continue\|drop\|ok\|reclassify\|pipe))$. VyOS default: `drop`. |
| `match_groups` | set of string | Filter group for QoS policy. |
| `matches` | map of objects | Class matching rule name. Key rule: Match queue name cannot start with hyphen. See the section below. |
| `mtu` | number | MTU size for this class. Rule: the range 256 to 65535. |
| `not_exceed` | string | Default action for packets not exceeding the limiter. Rule: the pattern ^(?:(continue\|drop\|ok\|reclassify\|pipe))$. VyOS default: `ok`. |
| `priority` | number | Priority for rule evaluation. Rule: Priority must be between 0 and 20. VyOS default: `20`. |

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
