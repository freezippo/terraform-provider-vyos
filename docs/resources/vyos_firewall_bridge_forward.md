---
page_title: "vyos_firewall_bridge_forward Resource"
subcategory: "Firewall"
description: |-
  Filters the Ethernet traffic between the ports of a bridge.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_firewall_bridge_forward

Filters the Ethernet traffic between the ports of a bridge.

VyOS path: `firewall bridge forward filter`

> **Warning:** If the management traffic uses a bridge, `default_action = "drop"` can stop the access to the router. It also drops ARP.

> **Warning:** OpenTofu ignores an unknown attribute name in a rule. A condition with an incorrect name has no effect, and the rule can then match too much traffic. Examine the plan.

## Example Usage

```hcl
# Traffic between the ports of a bridge.
resource "vyos_firewall_bridge_forward" "main" {
  default_action = "accept"
  rules = {
    10 = { action = "drop", vlan_id = "20", destination_mac_address = "02:00:00:00:00:10" }
    20 = { action = "drop", ethernet_type = "ipv6", inbound_interface_name = "eth3" }
  }
}
```

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- The firewall groups, the interfaces and the ruleset in `jump_target` that a rule uses

## Notes

- A router has only one resource of this type.
- This resource contains all rules of the chain. VyOS gets the rules and `default_action` in one commit. If a person adds a rule on the router, the next plan removes it.
- VyOS examines the rules from the smallest to the largest number and stops at the first match. Leave space between the numbers, for example 10, 20, 30.

## Schema

### Optional

- `default_action` (String) Default-action for rule-set. Values: `drop` or `accept`. VyOS default: `accept`.
- `default_log` (Boolean) Log packets hitting default-action.
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `rules` (Map of Object) Bridge Firewall forward filter rule number. Map key: 1 to 999999. See the [nested schema](#nested--rules).

<a id="nested--rules"></a>
### Nested schema for `rules.<key>`

Required:

- `action` (String) Rule action. Values: `accept`, `continue`, `jump`, `return`, `drop` or `queue`.

Optional:

- `connection_mark` (Set of String) Connection mark.
- `connection_status_nat` (String) NAT connection status.
- `description` (String) Description.
- `destination_address` (String) IP address, subnet, or range.
- `destination_address_mask` (String) IP mask.
- `destination_group_ipv4_address_group` (String) Group of IPv4 addresses.
- `destination_group_ipv4_network_group` (String) Group of IPv4 networks.
- `destination_group_ipv6_address_group` (String) Group of IPv6 addresses.
- `destination_group_ipv6_network_group` (String) Group of IPv6 networks.
- `destination_group_mac_group` (String) Group of MAC addresses.
- `destination_group_port_group` (String) Group of ports.
- `destination_mac_address` (String) MAC address.
- `destination_port` (String) Port.
- `disable` (Boolean) Disable instance.
- `dscp` (Set of String) DSCP value.
- `dscp_exclude` (Set of String) DSCP value not to match.
- `ethernet_type` (String) Ethernet type.
- `fragment_match_frag` (Boolean) Second and further fragments of fragmented packets.
- `fragment_match_non_frag` (Boolean) Head fragments or unfragmented packets.
- `hop_limit_eq` (Number) Match on equal value.
- `hop_limit_gt` (Number) Match on greater then value.
- `hop_limit_lt` (Number) Match on less then value.
- `icmp_code` (Number) ICMP code.
- `icmp_type` (Number) ICMP type.
- `icmp_type_name` (String) ICMP type-name.
- `icmpv6_code` (Number) ICMPv6 code field - depends on the message type.
- `icmpv6_type` (Number) ICMPv6 message type.
- `icmpv6_type_name` (String) ICMPv6 type-name.
- `inbound_interface_group` (String) Match interface-group.
- `inbound_interface_name` (String) Match interface. Values: an interface name, where `*` at the end matches many interfaces and `!` at the start excludes the interface or a VRF name.
- `ipsec_match_ipsec_in` (Boolean) Inbound traffic that was IPsec encapsulated.
- `ipsec_match_ipsec_out` (Boolean) Outbound traffic to be IPsec encapsulated.
- `ipsec_match_none_in` (Boolean) Inbound traffic that was not IPsec encapsulated.
- `ipsec_match_none_out` (Boolean) Outbound traffic that will not be IPsec encapsulated.
- `jump_target` (String) Set jump target. Action jump must be defined to use this setting.
- `limit_burst` (Number) Maximum number of packets to allow in excess of rate.
- `limit_rate` (String) Maximum average matching rate.
- `log` (Boolean) Log packets hitting this rule.
- `log_options_group` (Number) Set log group. Value: 0 to 65535.
- `log_options_level` (String) Set log-level. Values: `emerg`, `alert`, `crit`, `err`, `warn`, `notice`, `info` or `debug`.
- `log_options_queue_threshold` (Number) Number of packets to queue inside the kernel before sending them to userspace. Value: 0 to 65535.
- `log_options_snapshot_length` (Number) Length of packet payload to include in netlink message. Value: 0 to 9000.
- `mark` (String) Firewall mark.
- `outbound_interface_group` (String) Match interface-group.
- `outbound_interface_name` (String) Match interface. Values: an interface name, where `*` at the end matches many interfaces and `!` at the start excludes the interface or a VRF name.
- `packet_length` (Set of String) Payload size in bytes, including header and data to match.
- `packet_length_exclude` (Set of String) Payload size in bytes, including header and data not to match.
- `packet_type` (String) Packet type.
- `protocol` (String) Protocol to match (protocol name, number, or "all").
- `queue` (String) Queue target to use. Action queue must be defined to use this setting.
- `queue_options` (Set of String) Options used for queue target. Action queue must be defined to use this setting. Values: `bypass` or `fanout`.
- `set_connection_mark` (Number) Set connection mark.
- `set_dscp` (Number) Set DSCP (Packet Differentiated Services Codepoint) bits.
- `set_hop_limit` (Number) Set hop limit.
- `set_mark` (Number) Set packet mark.
- `set_tcp_mss` (Number) Set TCP Maximum Segment Size.
- `set_ttl` (Number) Set TTL (time to live).
- `source_address` (String) IP address, subnet, or range.
- `source_address_mask` (String) IP mask.
- `source_group_ipv4_address_group` (String) Group of IPv4 addresses.
- `source_group_ipv4_network_group` (String) Group of IPv4 networks.
- `source_group_ipv6_address_group` (String) Group of IPv6 addresses.
- `source_group_ipv6_network_group` (String) Group of IPv6 networks.
- `source_group_mac_group` (String) Group of MAC addresses.
- `source_group_port_group` (String) Group of ports.
- `source_mac_address` (String) MAC address.
- `source_port` (String) Port.
- `states` (Set of String) Session state.
- `tcp_flags_ack` (Boolean) Acknowledge flag.
- `tcp_flags_cwr` (Boolean) Congestion Window Reduced flag.
- `tcp_flags_ecn` (Boolean) Explicit Congestion Notification flag.
- `tcp_flags_fin` (Boolean) Finish flag.
- `tcp_flags_not_ack` (Boolean) Acknowledge flag.
- `tcp_flags_not_cwr` (Boolean) Congestion Window Reduced flag.
- `tcp_flags_not_ecn` (Boolean) Explicit Congestion Notification flag.
- `tcp_flags_not_fin` (Boolean) Finish flag.
- `tcp_flags_not_psh` (Boolean) Push flag.
- `tcp_flags_not_rst` (Boolean) Reset flag.
- `tcp_flags_not_syn` (Boolean) Synchronise flag.
- `tcp_flags_not_urg` (Boolean) Urgent flag.
- `tcp_flags_psh` (Boolean) Push flag.
- `tcp_flags_rst` (Boolean) Reset flag.
- `tcp_flags_syn` (Boolean) Synchronise flag.
- `tcp_flags_urg` (Boolean) Urgent flag.
- `tcp_mss` (Number) Maximum segment size (MSS).
- `time_startdate` (String) Date to start matching rule.
- `time_starttime` (String) Time of day to start matching rule.
- `time_stopdate` (String) Date to stop matching rule.
- `time_stoptime` (String) Time of day to stop matching rule.
- `time_weekdays` (String) Comma separated weekdays to match rule on.
- `ttl_eq` (Number) Match on equal value.
- `ttl_gt` (Number) Match on greater then value.
- `ttl_lt` (Number) Match on less then value.
- `vlan_ethernet_type` (String) Ethernet type.
- `vlan_id` (String) Vlan id.
- `vlan_priority` (String) Vlan priority(pcp).

## Import

The ID is always `firewall bridge forward filter`.

```bash
tofu import vyos_firewall_bridge_forward.main 'firewall bridge forward filter'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_firewall_bridge_forward.main
  id = "firewall bridge forward filter"
}
```

## Related documents

- [`vyos_interface_bridge`](vyos_interface_bridge.md)
- [`vyos_firewall_bridge_ruleset`](vyos_firewall_bridge_ruleset.md)
