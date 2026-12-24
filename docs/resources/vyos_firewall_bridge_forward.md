# vyos_firewall_bridge_forward

<!-- cmd/gen makes this file. Do not change it. -->

Bridge firewall forward filter.

VyOS path: `firewall bridge forward filter`

## Import

```bash
tofu import vyos_firewall_bridge_forward.example 'firewall bridge forward filter'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `default_action` | string | Default-action for rule-set. Rule: the pattern ^(?:(drop\|accept))$. VyOS default: `accept`. |
| `default_log` | bool | Log packets hitting default-action. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `rules` | map of objects | Bridge Firewall forward filter rule number. Key rule: Firewall rule number must be between 1 and 999999. See the section below. |

### `rules.<key>`

| Attribute | Type | Description |
|---|---|---|
| `action` | string, required | Rule action. Rule: the pattern ^(?:(accept\|continue\|jump\|return\|drop\|queue))$. |
| `connection_mark` | set of string | Connection mark. |
| `connection_status_nat` | string | NAT connection status. |
| `description` | string | Description. |
| `destination_address` | string | IP address, subnet, or range. |
| `destination_address_mask` | string | IP mask. |
| `destination_group_ipv4_address_group` | string | Group of IPv4 addresses. |
| `destination_group_ipv4_network_group` | string | Group of IPv4 networks. |
| `destination_group_ipv6_address_group` | string | Group of IPv6 addresses. |
| `destination_group_ipv6_network_group` | string | Group of IPv6 networks. |
| `destination_group_mac_group` | string | Group of MAC addresses. |
| `destination_group_port_group` | string | Group of ports. |
| `destination_mac_address` | string | MAC address. |
| `destination_port` | string | Port. |
| `disable` | bool | Disable instance. |
| `dscp` | set of string | DSCP value. |
| `dscp_exclude` | set of string | DSCP value not to match. |
| `ethernet_type` | string | Ethernet type. |
| `fragment_match_frag` | bool | Second and further fragments of fragmented packets. |
| `fragment_match_non_frag` | bool | Head fragments or unfragmented packets. |
| `hop_limit_eq` | number | Match on equal value. |
| `hop_limit_gt` | number | Match on greater then value. |
| `hop_limit_lt` | number | Match on less then value. |
| `icmp_code` | number | ICMP code. |
| `icmp_type` | number | ICMP type. |
| `icmp_type_name` | string | ICMP type-name. |
| `icmpv6_code` | number | ICMPv6 code field - depends on the message type. |
| `icmpv6_type` | number | ICMPv6 message type. |
| `icmpv6_type_name` | string | ICMPv6 type-name. |
| `inbound_interface_group` | string | Match interface-group. |
| `inbound_interface_name` | string | Match interface. Rule: the pattern ^(?:(\!?)(bond\|br\|dum\|en\|ersp\|eth\|gnv\|ifb\|ipoe\|lan\|l2tp\|l2tpeth\|macsec\|peth\|ppp\|pppoe\|pptp\|sstp\|tun\|veth\|vti\|vtun\|vxlan\|wg\|wlan\|wwan)([0-9]?)(\\*?)(.+)?\|(\!?)lo)$ or the VyOS format vrf-name. |
| `ipsec_match_ipsec_in` | bool | Inbound traffic that was IPsec encapsulated. |
| `ipsec_match_ipsec_out` | bool | Outbound traffic to be IPsec encapsulated. |
| `ipsec_match_none_in` | bool | Inbound traffic that was not IPsec encapsulated. |
| `ipsec_match_none_out` | bool | Outbound traffic that will not be IPsec encapsulated. |
| `jump_target` | string | Set jump target. Action jump must be defined to use this setting. |
| `limit_burst` | number | Maximum number of packets to allow in excess of rate. |
| `limit_rate` | string | Maximum average matching rate. |
| `log` | bool | Log packets hitting this rule. |
| `log_options_group` | number | Set log group. Rule: the range 0 to 65535. |
| `log_options_level` | string | Set log-level. Rule: level must be alert, crit, debug, emerg, err, info, notice or warn. |
| `log_options_queue_threshold` | number | Number of packets to queue inside the kernel before sending them to userspace. Rule: the range 0 to 65535. |
| `log_options_snapshot_length` | number | Length of packet payload to include in netlink message. Rule: the range 0 to 9000. |
| `mark` | string | Firewall mark. |
| `outbound_interface_group` | string | Match interface-group. |
| `outbound_interface_name` | string | Match interface. Rule: the pattern ^(?:(\!?)(bond\|br\|dum\|en\|ersp\|eth\|gnv\|ifb\|ipoe\|lan\|l2tp\|l2tpeth\|macsec\|peth\|ppp\|pppoe\|pptp\|sstp\|tun\|veth\|vti\|vtun\|vxlan\|wg\|wlan\|wwan)([0-9]?)(\\*?)(.+)?\|(\!?)lo)$ or the VyOS format vrf-name. |
| `packet_length` | set of string | Payload size in bytes, including header and data to match. |
| `packet_length_exclude` | set of string | Payload size in bytes, including header and data not to match. |
| `packet_type` | string | Packet type. |
| `protocol` | string | Protocol to match (protocol name, number, or "all"). |
| `queue` | string | Queue target to use. Action queue must be defined to use this setting. |
| `queue_options` | set of string | Options used for queue target. Action queue must be defined to use this setting. Rule: the pattern ^(?:(bypass\|fanout))$. |
| `set_connection_mark` | number | Set connection mark. |
| `set_dscp` | number | Set DSCP (Packet Differentiated Services Codepoint) bits. |
| `set_hop_limit` | number | Set hop limit. |
| `set_mark` | number | Set packet mark. |
| `set_tcp_mss` | number | Set TCP Maximum Segment Size. |
| `set_ttl` | number | Set TTL (time to live). |
| `source_address` | string | IP address, subnet, or range. |
| `source_address_mask` | string | IP mask. |
| `source_group_ipv4_address_group` | string | Group of IPv4 addresses. |
| `source_group_ipv4_network_group` | string | Group of IPv4 networks. |
| `source_group_ipv6_address_group` | string | Group of IPv6 addresses. |
| `source_group_ipv6_network_group` | string | Group of IPv6 networks. |
| `source_group_mac_group` | string | Group of MAC addresses. |
| `source_group_port_group` | string | Group of ports. |
| `source_mac_address` | string | MAC address. |
| `source_port` | string | Port. |
| `states` | set of string | Session state. |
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
| `tcp_mss` | number | Maximum segment size (MSS). |
| `time_startdate` | string | Date to start matching rule. |
| `time_starttime` | string | Time of day to start matching rule. |
| `time_stopdate` | string | Date to stop matching rule. |
| `time_stoptime` | string | Time of day to stop matching rule. |
| `time_weekdays` | string | Comma separated weekdays to match rule on. |
| `ttl_eq` | number | Match on equal value. |
| `ttl_gt` | number | Match on greater then value. |
| `ttl_lt` | number | Match on less then value. |
| `vlan_ethernet_type` | string | Ethernet type. |
| `vlan_id` | string | Vlan id. |
| `vlan_priority` | string | Vlan priority(pcp). |
