---
page_title: "vyos_qos_policy_limiter Resource"
subcategory: "QoS"
description: |-
  Limits the traffic that comes in.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_qos_policy_limiter

Limits the traffic that comes in. It drops the packets that are more than the limit.

VyOS path: `qos policy limiter {name}`

## Example Usage

```hcl
resource "vyos_qos_policy_limiter" "guests" {
  name              = "GUESTS-IN"
  default_bandwidth = "20mbit"
  default_burst     = "50k"

  classes = {
    "10" = {
      bandwidth = "1mbit"
      matches   = { dns = { ip_protocol = "udp", ip_destination_port = 53 } }
    }
  }
}
```

## Notes

- The policy has no effect until a `vyos_qos_interface` uses it.
- Use a different name for each QoS policy, also if the types are different. VyOS finds a conflict only when `vyos_qos_interface` exists.

## Schema

### Required

- `name` (String) Traffic input limiting policy. A change replaces the resource. Value: a name with letters, digits, `-` and `_`.

### Optional

- `classes` (Map of Object) Class ID. Map key: 1 to 4090. See the [nested schema](#nested--classes).
- `default_bandwidth` (String) Available bandwidth for this policy.
- `default_burst` (String) Burst size for this class. VyOS default: `15k`.
- `default_exceed` (String) Default action for packets exceeding the limiter. Values: `continue`, `drop`, `ok`, `reclassify` or `pipe`. VyOS default: `drop`.
- `default_mtu` (Number) MTU size for this class. Value: 256 to 65535.
- `default_not_exceed` (String) Default action for packets not exceeding the limiter. Values: `continue`, `drop`, `ok`, `reclassify` or `pipe`. VyOS default: `ok`.
- `description` (String) Description. Value: a text with a maximum of 255 characters.

<a id="nested--classes"></a>
### Nested schema for `classes.<key>`

Optional:

- `bandwidth` (String) Available bandwidth for this policy.
- `burst` (String) Burst size for this class. VyOS default: `15k`.
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `exceed` (String) Default action for packets exceeding the limiter. Values: `continue`, `drop`, `ok`, `reclassify` or `pipe`. VyOS default: `drop`.
- `match_groups` (Set of String) Filter group for QoS policy.
- `matches` (Map of Object) Class matching rule name. Map key: a text that does not start with `-`. See the [nested schema](#nested--classes--matches).
- `mtu` (Number) MTU size for this class. Value: 256 to 65535.
- `not_exceed` (String) Default action for packets not exceeding the limiter. Values: `continue`, `drop`, `ok`, `reclassify` or `pipe`. VyOS default: `ok`.
- `priority` (Number) Priority for rule evaluation. Value: 0 to 20. VyOS default: `20`.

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
tofu import vyos_qos_policy_limiter.guests 'GUESTS-IN'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_qos_policy_limiter.guests
  id = "GUESTS-IN"
}
```

## Related documents

- [`vyos_qos_interface`](vyos_qos_interface.md)
