---
page_title: "vyos_qos_policy_shaper Resource"
subcategory: "QoS"
description: |-
  Divides the bandwidth between classes of traffic (HTB).
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_qos_policy_shaper

Divides the bandwidth between classes of traffic (HTB). Each class has a guaranteed bandwidth and a maximum.

VyOS path: `qos policy shaper {name}`

## Example Usage

```hcl
resource "vyos_qos_policy_shaper" "wan" {
  name               = "WAN-OUT"
  bandwidth          = "100mbit"
  default_bandwidth  = "20%"
  default_ceiling    = "100%"
  default_queue_type = "fq-codel"

  classes = {
    "10" = {
      description = "Voice"
      bandwidth   = "10%"
      ceiling     = "30%"
      priority    = 1
      matches     = { voice = { ip_dscp = "EF" } }
    }
    "20" = {
      description = "Web"
      bandwidth   = "50%"
      ceiling     = "100%"
      matches     = { https = { ip_protocol = "tcp", ip_destination_port = 443 } }
    }
  }
}
```

## Notes

- Set `bandwidth` a little lower than the speed of the line. The queue is then on the router and not at the provider.
- A smaller number in `priority` goes first.
- The policy has no effect until a `vyos_qos_interface` uses it.
- Use a different name for each QoS policy, also if the types are different. VyOS finds a conflict only when `vyos_qos_interface` exists.

## Schema

### Required

- `name` (String) Traffic shaping based policy (Hierarchy Token Bucket). A change replaces the resource. Value: a name with letters, digits, `-` and `_`.

### Optional

- `bandwidth` (String) Available bandwidth for this policy. VyOS default: `auto`.
- `classes` (Map of Object) Class ID. Map key: 2 to 4095. See the [nested schema](#nested--classes).
- `default_average_packet` (Number) Average packet size (bytes). Value: 16 to 10240. VyOS default: `1024`.
- `default_bandwidth` (String) Available bandwidth for this policy.
- `default_burst` (String) Burst size for this class. VyOS default: `15k`.
- `default_ceiling` (String) Bandwidth limit for this class.
- `default_codel_quantum` (Number) Deficit in the fair queuing algorithm. Value: 0 to 1048576. VyOS default: `1514`.
- `default_flows` (Number) Number of flows into which the incoming packets are classified. Value: 1 to 65536. VyOS default: `1024`.
- `default_interval` (Number) Interval used to measure the delay. Value: 0 to 4294967295. VyOS default: `100`.
- `default_mark_probability` (String) Mark probability for random detection. VyOS default: `10`.
- `default_maximum_threshold` (Number) Maximum threshold for random detection. Value: 0 to 4096. VyOS default: `18`.
- `default_minimum_threshold` (Number) Minimum threshold for random detection. Value: 0 to 4096.
- `default_priority` (Number) Priority for usage of excess bandwidth. Value: 0 to 7. VyOS default: `20`.
- `default_queue_limit` (Number) Maximum queue size. Value: 1 to 4294967295.
- `default_queue_type` (String) Queue type for default traffic. Values: `drop-tail`, `fair-queue`, `fq-codel`, `priority` or `random-detect`. VyOS default: `fq-codel`.
- `default_set_dscp` (String) Change the Differentiated Services (DiffServ) field in the IP header. Values: `default`, `reliability`, `throughput`, `lowdelay`, `priority`, `immediate`, `flash`, `flash-override`, `critical`, `internet`, `network`, `AF11`, `AF12`, `AF13`, `AF21`, `AF22`, `AF23`, `AF31`, `AF32`, `AF33`, `AF41`, `AF42`, `AF43`, `CS1`, `CS2`, `CS3`, `CS4`, `CS5`, `CS6`, `CS7`, `EF` or 0 to 63.
- `default_target` (Number) Acceptable minimum standing/persistent queue delay. Value: 0 to 4294967295. VyOS default: `5`.
- `description` (String) Description. Value: a text with a maximum of 255 characters.

<a id="nested--classes"></a>
### Nested schema for `classes.<key>`

Optional:

- `average_packet` (Number) Average packet size (bytes). Value: 16 to 10240. VyOS default: `1024`.
- `bandwidth` (String) Available bandwidth for this policy. VyOS default: `auto`.
- `burst` (String) Burst size for this class. VyOS default: `15k`.
- `ceiling` (String) Bandwidth limit for this class.
- `codel_quantum` (Number) Deficit in the fair queuing algorithm. Value: 0 to 1048576. VyOS default: `1514`.
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `flows` (Number) Number of flows into which the incoming packets are classified. Value: 1 to 65536. VyOS default: `1024`.
- `interval` (Number) Interval used to measure the delay. Value: 0 to 4294967295. VyOS default: `100`.
- `mark_probability` (String) Mark probability for random detection. VyOS default: `10`.
- `match_groups` (Set of String) Filter group for QoS policy.
- `matches` (Map of Object) Class matching rule name. Map key: a text that does not start with `-`. See the [nested schema](#nested--classes--matches).
- `maximum_threshold` (Number) Maximum threshold for random detection. Value: 0 to 4096. VyOS default: `18`.
- `minimum_threshold` (Number) Minimum threshold for random detection. Value: 0 to 4096.
- `priority` (Number) Priority for rule evaluation. Value: 0 to 20.
- `queue_limit` (Number) Maximum queue size. Value: 1 to 4294967295.
- `queue_type` (String) Queue type for default traffic. Values: `drop-tail`, `fair-queue`, `fq-codel`, `priority` or `random-detect`. VyOS default: `fq-codel`.
- `set_dscp` (String) Change the Differentiated Services (DiffServ) field in the IP header. Values: `default`, `reliability`, `throughput`, `lowdelay`, `priority`, `immediate`, `flash`, `flash-override`, `critical`, `internet`, `network`, `AF11`, `AF12`, `AF13`, `AF21`, `AF22`, `AF23`, `AF31`, `AF32`, `AF33`, `AF41`, `AF42`, `AF43`, `CS1`, `CS2`, `CS3`, `CS4`, `CS5`, `CS6`, `CS7`, `EF` or 0 to 63.
- `target` (Number) Acceptable minimum standing/persistent queue delay. Value: 0 to 4294967295. VyOS default: `5`.

<a id="nested--classes--matches"></a>
### Nested schema for `classes.<key>.matches.<key>`

Optional:

- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `ether_destination` (String) Ethernet destination address for this match. Value: a MAC address.
- `ether_protocol` (String) Ethernet protocol for this match.
- `ether_source` (String) Ethernet source address for this match. Value: a MAC address.
- `interface` (String) Interface to use.
- `ip_destination_address` (String) IPv4 destination address for this match. Values: an IPv4 address or an IPv4 network, for example `192.0.2.0/24`.
- `ip_destination_port` (Number) Port number used by connection. Value: 1 to 65535.
- `ip_dscp` (String) Match on Differentiated Services Codepoint (DSCP). Values: `default`, `reliability`, `throughput`, `lowdelay`, `priority`, `immediate`, `flash`, `flash-override`, `critical`, `internet`, `network`, `AF11`, `AF12`, `AF13`, `AF21`, `AF22`, `AF23`, `AF31`, `AF32`, `AF33`, `AF41`, `AF42`, `AF43`, `CS1`, `CS2`, `CS3`, `CS4`, `CS5`, `CS6`, `CS7`, `EF` or 0 to 63.
- `ip_max_length` (Number) Maximum packet length. Value: 1 to 65535.
- `ip_protocol` (String) Protocol.
- `ip_source_address` (String) IPv4 destination address for this match. Values: an IPv4 address or an IPv4 network, for example `192.0.2.0/24`.
- `ip_source_port` (Number) Port number used by connection. Value: 1 to 65535.
- `ip_tcp_ack` (Boolean) Match TCP ACK.
- `ip_tcp_syn` (Boolean) Match TCP SYN.
- `ipv6_destination_address` (String) IPv6 destination address for this match.
- `ipv6_destination_port` (Number) Port number used by connection. Value: 1 to 65535.
- `ipv6_dscp` (String) Match on Differentiated Services Codepoint (DSCP). Values: `default`, `reliability`, `throughput`, `lowdelay`, `priority`, `immediate`, `flash`, `flash-override`, `critical`, `internet`, `network`, `AF11`, `AF12`, `AF13`, `AF21`, `AF22`, `AF23`, `AF31`, `AF32`, `AF33`, `AF41`, `AF42`, `AF43`, `CS1`, `CS2`, `CS3`, `CS4`, `CS5`, `CS6`, `CS7`, `EF` or 0 to 63.
- `ipv6_max_length` (Number) Maximum packet length. Value: 1 to 65535.
- `ipv6_protocol` (String) Protocol.
- `ipv6_source_address` (String) IPv6 destination address for this match.
- `ipv6_source_port` (Number) Port number used by connection. Value: 1 to 65535.
- `ipv6_tcp_ack` (Boolean) Match TCP ACK.
- `ipv6_tcp_syn` (Boolean) Match TCP SYN.
- `mark` (Number) Match on mark applied by firewall. Value: 0 to 4294967295.
- `vif` (Number) Virtual Local Area Network (VLAN) ID for this match. Value: 0 to 4095.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_qos_policy_shaper.wan 'WAN-OUT'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_qos_policy_shaper.wan
  id = "WAN-OUT"
}
```

## Related documents

- [`vyos_qos_interface`](vyos_qos_interface.md)
- [`vyos_qos_traffic_match_group`](vyos_qos_traffic_match_group.md)
- [`vyos_qos_policy_shaper_hfsc`](vyos_qos_policy_shaper_hfsc.md)
