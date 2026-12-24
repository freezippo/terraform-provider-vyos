---
page_title: "vyos_policy_route6 Resource"
subcategory: "Routing policy"
description: |-
  Configures policy-based routing for IPv6 traffic through the router.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_policy_route6

Configures policy-based routing for IPv6 traffic through the router. A rule selects a routing table by the source, the protocol, the port or a mark.

VyOS path: `policy route6 {name}`

> **Warning:** A policy on the management interface can stop the access to the router, if a rule drops the traffic or uses a different table.

> **Warning:** OpenTofu ignores an unknown attribute name in a rule. A condition with an incorrect name has no effect, and the rule can then match too much traffic. Examine the plan.

## Example Usage

```hcl
resource "vyos_static_table" "isp2" {
  table   = 100
  routes6 = { "::/0" = { next_hop = { "2001:db8:2::1" = {} } } }
}

resource "vyos_policy_route6" "lan" {
  name       = "LAN6"
  interfaces = ["eth1"]
  rules = {
    10 = { source_address = "2001:db8:2:1::/64", set_table = vyos_static_table.isp2.table }
  }
}
```

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- The interfaces, the firewall groups, the VRF in `set_vrf`, and `vyos_static_table`

## Notes

- VyOS examines the rules from the smallest to the largest number and stops at the first match. Leave space between the numbers, for example 10, 20, 30.

## Schema

### Required

- `name` (String) Policy route rule set name for IPv6. A change replaces the resource. Value: a name with letters, digits, `-`, `_` and `.`.

### Optional

- `default_log` (Boolean) Log packets hitting default-action.
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `interfaces` (Set of String) Interface to use.
- `rules` (Map of Object) Policy rule number. Map key: 1 to 999999. See the [nested schema](#nested--rules).

<a id="nested--rules"></a>
### Nested schema for `rules.<key>`

Optional:

- `action` (String) Rule action. Values: `accept`, `reject`, `return` or `drop`.
- `connection_mark` (Set of String) Connection mark. Value: 0 to 2147483647.
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `destination_address` (String) IP address, subnet, or range.
- `destination_geoip_country_codes` (Set of String) GeoIP country code.
- `destination_geoip_inverse_match` (Boolean) Inverse match of country-codes.
- `destination_group_address_group` (String) Group of addresses.
- `destination_group_domain_group` (String) Group of domains.
- `destination_group_mac_group` (String) Group of MAC addresses.
- `destination_group_network_group` (String) Group of networks.
- `destination_group_port_group` (String) Group of ports.
- `destination_port` (String) Port.
- `disable` (Boolean) Disable instance.
- `dscp` (Set of String) DSCP value.
- `dscp_exclude` (Set of String) DSCP value not to match.
- `fragment_match_frag` (Boolean) Second and further fragments of fragmented packets.
- `fragment_match_non_frag` (Boolean) Head fragments or unfragmented packets.
- `hop_limit_eq` (Number) Match on equal value. Value: 0 to 255.
- `hop_limit_gt` (Number) Match on greater then value. Value: 0 to 255.
- `hop_limit_lt` (Number) Match on less then value. Value: 0 to 255.
- `icmpv6_type` (String) ICMP type-name. Values: `any`, `echo-reply`, `pong`, `destination-unreachable`, `network-unreachable`, `host-unreachable`, `protocol-unreachable`, `port-unreachable`, `fragmentation-needed`, `source-route-failed`, `network-unknown`, `host-unknown`, `network-prohibited`, `host-prohibited`, `TOS-network-unreachable`, `TOS-host-unreachable`, `communication-prohibited`, `host-precedence-violation`, `precedence-cutoff`, `source-quench`, `redirect`, `network-redirect`, `host-redirect`, `TOS-network-redirect`, `TOS host-redirect`, `echo-request`, `ping`, `router-advertisement`, `router-solicitation`, `time-exceeded`, `ttl-exceeded`, `ttl-zero-during-transit`, `ttl-zero-during-reassembly`, `parameter-problem`, `ip-header-bad`, `required-option-missing`, `timestamp-request`, `timestamp-reply`, `address-mask-request`, `address-mask-reply`, `packet-too-big` or 0 to 255.
- `ipsec_match_ipsec_in` (Boolean) Inbound traffic that was IPsec encapsulated.
- `ipsec_match_ipsec_out` (Boolean) Outbound traffic to be IPsec encapsulated.
- `ipsec_match_none_in` (Boolean) Inbound traffic that was not IPsec encapsulated.
- `ipsec_match_none_out` (Boolean) Outbound traffic that will not be IPsec encapsulated.
- `limit_burst` (Number) Maximum number of packets to allow in excess of rate. Value: 0 to 4294967295.
- `limit_rate` (String) Maximum average matching rate. Value: a rate, for example `10/minute`. The units are `second`, `minute`, `hour` and `day`.
- `log` (Boolean) Log packets hitting this rule.
- `mark` (String) Firewall mark.
- `packet_length` (Set of String) Payload size in bytes, including header and data to match.
- `packet_length_exclude` (Set of String) Payload size in bytes, including header and data not to match.
- `packet_type` (String) Packet type. Values: `broadcast`, `host`, `multicast` or `other`.
- `protocol` (String) Protocol to match (protocol name, number, or "all"). VyOS default: `all`.
- `recent_count` (Number) Source addresses seen more than N times. Value: 1 to 255.
- `recent_time` (Number) Source addresses seen in the last N seconds. Value: 0 to 4294967295.
- `set_connection_mark` (Number) Connection marking. Value: 0 to 2147483647.
- `set_dscp` (Number) Packet Differentiated Services Codepoint (DSCP). Value: 0 to 63.
- `set_mark` (Number) Packet marking. Value: 1 to 2147483647.
- `set_table` (String) Routing table to forward packet with. Values: `main` or 1 to 200.
- `set_tcp_mss` (Number) TCP Maximum Segment Size. Value: 500 to 1460.
- `set_vrf` (String) VRF to forward packet with.
- `source_address` (String) IP address, subnet, or range.
- `source_geoip_country_codes` (Set of String) GeoIP country code.
- `source_geoip_inverse_match` (Boolean) Inverse match of country-codes.
- `source_group_address_group` (String) Group of addresses.
- `source_group_domain_group` (String) Group of domains.
- `source_group_mac_group` (String) Group of MAC addresses.
- `source_group_network_group` (String) Group of networks.
- `source_group_port_group` (String) Group of ports.
- `source_mac_address` (String) MAC address.
- `source_port` (String) Port.
- `states` (Set of String) Session state. Values: `established`, `invalid`, `new` or `related`.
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
- `tcp_mss` (String) Maximum segment size (MSS).
- `time_monthdays` (String) Monthdays to match rule on.
- `time_startdate` (String) Date to start matching rule.
- `time_starttime` (String) Time of day to start matching rule.
- `time_stopdate` (String) Date to stop matching rule.
- `time_stoptime` (String) Time of day to stop matching rule.
- `time_utc` (Boolean) Interpret times for startdate, stopdate, starttime and stoptime to be UTC.
- `time_weekdays` (String) Weekdays to match rule on.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_policy_route6.lan 'LAN6'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_policy_route6.lan
  id = "LAN6"
}
```

## Related documents

- [`vyos_static_table`](vyos_static_table.md)
- [`vyos_policy_route`](vyos_policy_route.md)
