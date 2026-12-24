---
page_title: "vyos_firewall_ipv4_prerouting_raw Resource"
subcategory: "Firewall"
description: |-
  Filters all IPv4 traffic that arrives, before connection tracking.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_firewall_ipv4_prerouting_raw

Filters all IPv4 traffic that arrives, before connection tracking. Use it to drop attacks early, or to exclude traffic from connection tracking.

VyOS path: `firewall ipv4 prerouting raw`

> **Warning:** This chain operates before connection tracking and before the chains `input`, `forward` and `output`. An accept rule in those chains does not help if this chain drops the traffic. With `default_action = "drop"`, you can lose the access to the router.

> **Warning:** OpenTofu ignores an unknown attribute name in a rule. A condition with an incorrect name has no effect, and the rule can then match too much traffic. Examine the plan.

## Example Usage

```hcl
# Do not track the DNS traffic of a busy resolver. This keeps the connection table small.
resource "vyos_firewall_ipv4_prerouting_raw" "main" {
  default_action = "accept"
  rules = {
    10 = { action = "notrack", protocol = "udp", destination_address = "10.0.0.53", destination_port = "53" }
    20 = { action = "drop", source_address = "192.0.2.0/24", description = "Drop early, without connection tracking" }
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
- The replies of a connection with the action `notrack` do not match rules for the state `established`. Accept them with a different rule.

## Schema

### Optional

- `default_action` (String) Default-action for rule-set. Values: `drop` or `accept`. VyOS default: `accept`.
- `default_jump_target` (String) Set jump target. Action jump must be defined in default-action to use this setting.
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `rules` (Map of Object) IPv4 Firewall prerouting raw rule number. Map key: 1 to 999999. See the [nested schema](#nested--rules).

<a id="nested--rules"></a>
### Nested schema for `rules.<key>`

Required:

- `action` (String) Rule action. Values: `accept`, `continue`, `jump`, `notrack`, `reject`, `return`, `drop` or `queue`.

Optional:

- `add_address_to_group_destination_address_address_group` (String) Dynamic address-group.
- `add_address_to_group_destination_address_timeout` (String) Set timeout. Value: a time, for example `30s`, `5m`, `2h` or `1d`.
- `add_address_to_group_source_address_address_group` (String) Dynamic address-group.
- `add_address_to_group_source_address_timeout` (String) Set timeout. Value: a time, for example `30s`, `5m`, `2h` or `1d`.
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `destination_address` (String) IP address, subnet, or range.
- `destination_address_mask` (String) IP mask. Value: an IPv4 address.
- `destination_fqdn` (String) Fully qualified domain name. Value: a domain name.
- `destination_geoip_country_codes` (Set of String) GeoIP country code. Values: `ad`, `ae`, `af`, `ag`, `ai`, `al`, `am`, `ao`, `aq`, `ar`, `as`, `at`, `au`, `aw`, `ax`, `az`, `ba`, `bb`, `bd`, `be`, `bf`, `bg`, `bh`, `bi`, `bj`, `bl`, `bm`, `bn`, `bo`, `bq`, `br`, `bs`, `bt`, `bv`, `bw`, `by`, `bz`, `ca`, `cc`, `cd`, `cf`, `cg`, `ch`, `ci`, `ck`, `cl`, `cm`, `cn`, `co`, `cr`, `cu`, `cv`, `cw`, `cx`, `cy`, `cz`, `de`, `dj`, `dk`, `dm`, `do`, `dz`, `ec`, `ee`, `eg`, `eh`, `er`, `es`, `et`, `fi`, `fj`, `fk`, `fm`, `fo`, `fr`, `ga`, `gb`, `gd`, `ge`, `gf`, `gg`, `gh`, `gi`, `gl`, `gm`, `gn`, `gp`, `gq`, `gr`, `gs`, `gt`, `gu`, `gw`, `gy`, `hk`, `hm`, `hn`, `hr`, `ht`, `hu`, `id`, `ie`, `il`, `im`, `in`, `io`, `iq`, `ir`, `is`, `it`, `je`, `jm`, `jo`, `jp`, `ke`, `kg`, `kh`, `ki`, `km`, `kn`, `kp`, `kr`, `kw`, `ky`, `kz`, `la`, `lb`, `lc`, `li`, `lk`, `lr`, `ls`, `lt`, `lu`, `lv`, `ly`, `ma`, `mc`, `md`, `me`, `mf`, `mg`, `mh`, `mk`, `ml`, `mm`, `mn`, `mo`, `mp`, `mq`, `mr`, `ms`, `mt`, `mu`, `mv`, `mw`, `mx`, `my`, `mz`, `na`, `nc`, `ne`, `nf`, `ng`, `ni`, `nl`, `no`, `np`, `nr`, `nu`, `nz`, `om`, `pa`, `pe`, `pf`, `pg`, `ph`, `pk`, `pl`, `pm`, `pn`, `pr`, `ps`, `pt`, `pw`, `py`, `qa`, `re`, `ro`, `rs`, `ru`, `rw`, `sa`, `sb`, `sc`, `sd`, `se`, `sg`, `sh`, `si`, `sj`, `sk`, `sl`, `sm`, `sn`, `so`, `sr`, `ss`, `st`, `sv`, `sx`, `sy`, `sz`, `tc`, `td`, `tf`, `tg`, `th`, `tj`, `tk`, `tl`, `tm`, `tn`, `to`, `tr`, `tt`, `tv`, `tw`, `tz`, `ua`, `ug`, `um`, `us`, `uy`, `uz`, `va`, `vc`, `ve`, `vg`, `vi`, `vn`, `vu`, `wf`, `ws`, `ye`, `yt`, `za`, `zm` or `zw`.
- `destination_geoip_inverse_match` (Boolean) Inverse match of country-codes.
- `destination_group_address_group` (String) Group of addresses.
- `destination_group_domain_group` (String) Group of domains.
- `destination_group_mac_group` (String) Group of MAC addresses.
- `destination_group_network_group` (String) Group of networks.
- `destination_group_port_group` (String) Group of ports.
- `destination_mac_address` (String) MAC address.
- `destination_port` (String) Port.
- `disable` (Boolean) Disable instance.
- `dscp` (Set of String) DSCP value.
- `dscp_exclude` (Set of String) DSCP value not to match.
- `fragment_match_frag` (Boolean) Second and further fragments of fragmented packets.
- `fragment_match_non_frag` (Boolean) Head fragments or unfragmented packets.
- `icmp_code` (Number) ICMP code. Value: 0 to 255.
- `icmp_type` (Number) ICMP type. Value: 0 to 255.
- `icmp_type_name` (String) ICMP type-name. Values: `echo-reply`, `destination-unreachable`, `source-quench`, `redirect`, `echo-request`, `router-advertisement`, `router-solicitation`, `time-exceeded`, `parameter-problem`, `timestamp-request`, `timestamp-reply`, `info-request`, `info-reply`, `address-mask-request` or `address-mask-reply`.
- `inbound_interface_group` (String) Match interface-group.
- `inbound_interface_name` (String) Match interface. Values: an interface name, where `*` at the end matches many interfaces and `!` at the start excludes the interface or a VRF name.
- `ipsec_match_ipsec_in` (Boolean) Inbound traffic that was IPsec encapsulated.
- `ipsec_match_none_in` (Boolean) Inbound traffic that was not IPsec encapsulated.
- `jump_target` (String) Set jump target. Action jump must be defined to use this setting.
- `limit_burst` (Number) Maximum number of packets to allow in excess of rate. Value: 0 to 4294967295.
- `limit_rate` (String) Maximum average matching rate. Value: a rate, for example `10/minute`. The units are `second`, `minute`, `hour` and `day`.
- `log` (Boolean) Log packets hitting this rule.
- `log_options_group` (Number) Set log group. Value: 0 to 65535.
- `log_options_level` (String) Set log-level. Values: `emerg`, `alert`, `crit`, `err`, `warn`, `notice`, `info` or `debug`.
- `log_options_queue_threshold` (Number) Number of packets to queue inside the kernel before sending them to userspace. Value: 0 to 65535.
- `log_options_snapshot_length` (Number) Length of packet payload to include in netlink message. Value: 0 to 9000.
- `protocol` (String) Protocol to match (protocol name, number, or "all").
- `queue` (String) Queue target to use. Action queue must be defined to use this setting.
- `queue_options` (Set of String) Options used for queue target. Action queue must be defined to use this setting. Values: `bypass` or `fanout`.
- `recent_count` (Number) Source addresses seen more than N times. Value: 1 to 255.
- `recent_time` (String) Source addresses seen in the last second/minute/hour. Values: `second`, `minute` or `hour`.
- `set_dscp` (Number) Set DSCP (Packet Differentiated Services Codepoint) bits.
- `set_mark` (Number) Set packet mark.
- `set_tcp_mss` (Number) Set TCP Maximum Segment Size.
- `set_ttl` (Number) Set TTL (time to live).
- `source_address` (String) IP address, subnet, or range.
- `source_address_mask` (String) IP mask. Value: an IPv4 address.
- `source_fqdn` (String) Fully qualified domain name. Value: a domain name.
- `source_geoip_country_codes` (Set of String) GeoIP country code. Values: `ad`, `ae`, `af`, `ag`, `ai`, `al`, `am`, `ao`, `aq`, `ar`, `as`, `at`, `au`, `aw`, `ax`, `az`, `ba`, `bb`, `bd`, `be`, `bf`, `bg`, `bh`, `bi`, `bj`, `bl`, `bm`, `bn`, `bo`, `bq`, `br`, `bs`, `bt`, `bv`, `bw`, `by`, `bz`, `ca`, `cc`, `cd`, `cf`, `cg`, `ch`, `ci`, `ck`, `cl`, `cm`, `cn`, `co`, `cr`, `cu`, `cv`, `cw`, `cx`, `cy`, `cz`, `de`, `dj`, `dk`, `dm`, `do`, `dz`, `ec`, `ee`, `eg`, `eh`, `er`, `es`, `et`, `fi`, `fj`, `fk`, `fm`, `fo`, `fr`, `ga`, `gb`, `gd`, `ge`, `gf`, `gg`, `gh`, `gi`, `gl`, `gm`, `gn`, `gp`, `gq`, `gr`, `gs`, `gt`, `gu`, `gw`, `gy`, `hk`, `hm`, `hn`, `hr`, `ht`, `hu`, `id`, `ie`, `il`, `im`, `in`, `io`, `iq`, `ir`, `is`, `it`, `je`, `jm`, `jo`, `jp`, `ke`, `kg`, `kh`, `ki`, `km`, `kn`, `kp`, `kr`, `kw`, `ky`, `kz`, `la`, `lb`, `lc`, `li`, `lk`, `lr`, `ls`, `lt`, `lu`, `lv`, `ly`, `ma`, `mc`, `md`, `me`, `mf`, `mg`, `mh`, `mk`, `ml`, `mm`, `mn`, `mo`, `mp`, `mq`, `mr`, `ms`, `mt`, `mu`, `mv`, `mw`, `mx`, `my`, `mz`, `na`, `nc`, `ne`, `nf`, `ng`, `ni`, `nl`, `no`, `np`, `nr`, `nu`, `nz`, `om`, `pa`, `pe`, `pf`, `pg`, `ph`, `pk`, `pl`, `pm`, `pn`, `pr`, `ps`, `pt`, `pw`, `py`, `qa`, `re`, `ro`, `rs`, `ru`, `rw`, `sa`, `sb`, `sc`, `sd`, `se`, `sg`, `sh`, `si`, `sj`, `sk`, `sl`, `sm`, `sn`, `so`, `sr`, `ss`, `st`, `sv`, `sx`, `sy`, `sz`, `tc`, `td`, `tf`, `tg`, `th`, `tj`, `tk`, `tl`, `tm`, `tn`, `to`, `tr`, `tt`, `tv`, `tw`, `tz`, `ua`, `ug`, `um`, `us`, `uy`, `uz`, `va`, `vc`, `ve`, `vg`, `vi`, `vn`, `vu`, `wf`, `ws`, `ye`, `yt`, `za`, `zm` or `zw`.
- `source_geoip_inverse_match` (Boolean) Inverse match of country-codes.
- `source_group_address_group` (String) Group of addresses.
- `source_group_domain_group` (String) Group of domains.
- `source_group_mac_group` (String) Group of MAC addresses.
- `source_group_network_group` (String) Group of networks.
- `source_group_port_group` (String) Group of ports.
- `source_mac_address` (String) MAC address.
- `source_port` (String) Port.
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
- `time_startdate` (String) Date to start matching rule. Value: a date, for example `2026-12-31`.
- `time_starttime` (String) Time of day to start matching rule. Value: a time of day, for example `08:30` or `08:30:00`.
- `time_stopdate` (String) Date to stop matching rule. Value: a date, for example `2026-12-31`.
- `time_stoptime` (String) Time of day to stop matching rule. Value: a time of day, for example `08:30` or `08:30:00`.
- `time_weekdays` (String) Comma separated weekdays to match rule on.
- `ttl_eq` (Number) Match on equal value. Value: 0 to 255.
- `ttl_gt` (Number) Match on greater then value. Value: 0 to 255.
- `ttl_lt` (Number) Match on less then value. Value: 0 to 255.

## Import

The ID is always `firewall ipv4 prerouting raw`.

```bash
tofu import vyos_firewall_ipv4_prerouting_raw.main 'firewall ipv4 prerouting raw'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_firewall_ipv4_prerouting_raw.main
  id = "firewall ipv4 prerouting raw"
}
```

## Related documents

- [`vyos_firewall_ipv4_output_raw`](vyos_firewall_ipv4_output_raw.md)
- [`vyos_system_conntrack`](vyos_system_conntrack.md)
