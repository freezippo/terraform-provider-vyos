# vyos_policy_route6

<!-- cmd/gen makes this file. Do not change it. -->

Policy route rule set name for IPv6.

VyOS path: `policy route6 {name}`

## Import

```bash
tofu import vyos_policy_route6.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Policy route rule set name for IPv6. A change replaces the resource. Rule: the pattern ^(?:[a-zA-Z0-9][\w\-\.]\*)$. |
| `default_log` | bool | Log packets hitting default-action. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `interfaces` | set of string | Interface to use. |
| `rules` | map of objects | Policy rule number. Key rule: Policy rule number must be between 1 and 999999. See the section below. |

### `rules.<key>`

| Attribute | Type | Description |
|---|---|---|
| `action` | string | Rule action. Rule: the pattern ^(?:(accept\|reject\|return\|drop))$. |
| `connection_mark` | set of string | Connection mark. Rule: the range 0 to 2147483647. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `destination_address` | string | IP address, subnet, or range. |
| `destination_geoip_country_codes` | set of string | GeoIP country code. |
| `destination_geoip_inverse_match` | bool | Inverse match of country-codes. |
| `destination_group_address_group` | string | Group of addresses. |
| `destination_group_domain_group` | string | Group of domains. |
| `destination_group_mac_group` | string | Group of MAC addresses. |
| `destination_group_network_group` | string | Group of networks. |
| `destination_group_port_group` | string | Group of ports. |
| `destination_port` | string | Port. |
| `disable` | bool | Disable instance. |
| `dscp` | set of string | DSCP value. |
| `dscp_exclude` | set of string | DSCP value not to match. |
| `fragment_match_frag` | bool | Second and further fragments of fragmented packets. |
| `fragment_match_non_frag` | bool | Head fragments or unfragmented packets. |
| `hop_limit_eq` | number | Match on equal value. Rule: the range 0 to 255. |
| `hop_limit_gt` | number | Match on greater then value. Rule: the range 0 to 255. |
| `hop_limit_lt` | number | Match on less then value. Rule: the range 0 to 255. |
| `icmpv6_type` | string | ICMP type-name. Rule: the pattern ^(?:(any\|echo-reply\|pong\|destination-unreachable\|network-unreachable\|host-unreachable\|protocol-unreachable\|port-unreachable\|fragmentation-needed\|source-route-failed\|network-unknown\|host-unknown\|network-prohibited\|host-prohibited\|TOS-network-unreachable\|TOS-host-unreachable\|communication-prohibited\|host-precedence-violation\|precedence-cutoff\|source-quench\|redirect\|network-redirect\|host-redirect\|TOS-network-redirect\|TOS host-redirect\|echo-request\|ping\|router-advertisement\|router-solicitation\|time-exceeded\|ttl-exceeded\|ttl-zero-during-transit\|ttl-zero-during-reassembly\|parameter-problem\|ip-header-bad\|required-option-missing\|timestamp-request\|timestamp-reply\|address-mask-request\|address-mask-reply\|packet-too-big))$ or the range 0 to 255. |
| `ipsec_match_ipsec_in` | bool | Inbound traffic that was IPsec encapsulated. |
| `ipsec_match_ipsec_out` | bool | Outbound traffic to be IPsec encapsulated. |
| `ipsec_match_none_in` | bool | Inbound traffic that was not IPsec encapsulated. |
| `ipsec_match_none_out` | bool | Outbound traffic that will not be IPsec encapsulated. |
| `limit_burst` | number | Maximum number of packets to allow in excess of rate. Rule: the range 0 to 4294967295. |
| `limit_rate` | string | Maximum average matching rate. Rule: the pattern ^(?:\d+/(second\|minute\|hour\|day))$. |
| `log` | bool | Log packets hitting this rule. |
| `mark` | string | Firewall mark. |
| `packet_length` | set of string | Payload size in bytes, including header and data to match. |
| `packet_length_exclude` | set of string | Payload size in bytes, including header and data not to match. |
| `packet_type` | string | Packet type. Rule: the pattern ^(?:(broadcast\|host\|multicast\|other))$. |
| `protocol` | string | Protocol to match (protocol name, number, or "all"). VyOS default: `all`. |
| `recent_count` | number | Source addresses seen more than N times. Rule: the range 1 to 255. |
| `recent_time` | number | Source addresses seen in the last N seconds. Rule: the range 0 to 4294967295. |
| `set_connection_mark` | number | Connection marking. Rule: the range 0 to 2147483647. |
| `set_dscp` | number | Packet Differentiated Services Codepoint (DSCP). Rule: the range 0 to 63. |
| `set_mark` | number | Packet marking. Rule: the range 1 to 2147483647. |
| `set_table` | string | Routing table to forward packet with. Rule: the pattern ^(?:(main))$ or the range 1 to 200. |
| `set_tcp_mss` | number | TCP Maximum Segment Size. Rule: the range 500 to 1460. |
| `set_vrf` | string | VRF to forward packet with. |
| `source_address` | string | IP address, subnet, or range. |
| `source_geoip_country_codes` | set of string | GeoIP country code. |
| `source_geoip_inverse_match` | bool | Inverse match of country-codes. |
| `source_group_address_group` | string | Group of addresses. |
| `source_group_domain_group` | string | Group of domains. |
| `source_group_mac_group` | string | Group of MAC addresses. |
| `source_group_network_group` | string | Group of networks. |
| `source_group_port_group` | string | Group of ports. |
| `source_mac_address` | string | MAC address. |
| `source_port` | string | Port. |
| `states` | set of string | Session state. Rule: the pattern ^(?:(established\|invalid\|new\|related))$. |
| `tcp_flags_ack` | bool | Acknowledge flag. |
| `tcp_flags_cwr` | bool | Congestion Window Reduced flag. |
| `tcp_flags_ecn` | bool | Explicit Congestion Notification flag. |
| `tcp_flags_fin` | bool | Finish flag. |
| `tcp_flags_not_ack` | bool | Acknowledge flag. |
| `tcp_flags_not_cwr` | bool | Congestion Window Reduced flag. |
| `tcp_flags_not_ecn` | bool | Explicit Congestion Notification flag. |
| `tcp_flags_not_fin` | bool | Finish flag. |
| `tcp_flags_not_psh` | bool | Push flag. |
| `tcp_flags_not_rst` | bool | Reset flag. |
| `tcp_flags_not_syn` | bool | Synchronise flag. |
| `tcp_flags_not_urg` | bool | Urgent flag. |
| `tcp_flags_psh` | bool | Push flag. |
| `tcp_flags_rst` | bool | Reset flag. |
| `tcp_flags_syn` | bool | Synchronise flag. |
| `tcp_flags_urg` | bool | Urgent flag. |
| `tcp_mss` | string | Maximum segment size (MSS). |
| `time_monthdays` | string | Monthdays to match rule on. |
| `time_startdate` | string | Date to start matching rule. |
| `time_starttime` | string | Time of day to start matching rule. |
| `time_stopdate` | string | Date to stop matching rule. |
| `time_stoptime` | string | Time of day to stop matching rule. |
| `time_utc` | bool | Interpret times for startdate, stopdate, starttime and stoptime to be UTC. |
| `time_weekdays` | string | Weekdays to match rule on. |
