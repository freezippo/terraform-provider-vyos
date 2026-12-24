---
page_title: "vyos_qos_policy_round_robin Resource"
subcategory: "QoS"
description: |-
  Gives each class a turn to send (DRR).
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_qos_policy_round_robin

Gives each class a turn to send (DRR). `quantum` is the number of bytes for each turn.

VyOS path: `qos policy round-robin {name}`

## Example Usage

```hcl
resource "vyos_qos_policy_round_robin" "servers" {
  name               = "SERVERS"
  default_queue_type = "fair-queue"

  classes = {
    "10" = { quantum = 3000, matches = { web = { ip_source_address = "10.0.10.80/32" } } }
    "20" = { quantum = 1500, matches = { mail = { ip_source_address = "10.0.10.25/32" } } }
  }
}
```

## Notes

- The policy has no effect until a `vyos_qos_interface` uses it.
- Use a different name for each QoS policy, also if the types are different. VyOS finds a conflict only when `vyos_qos_interface` exists.

## Schema

### Required

- `classes` (Map of Object) Class ID. Map key: 1 to 4095. See the [nested schema](#nested--classes).
- `name` (String) Deficit Round Robin Scheduler. A change replaces the resource. Value: a name with letters, digits, `-` and `_`.

### Optional

- `default_codel_quantum` (Number) Deficit in the fair queuing algorithm. Value: 0 to 1048576. VyOS default: `1514`.
- `default_flows` (Number) Number of flows into which the incoming packets are classified. Value: 1 to 65536. VyOS default: `1024`.
- `default_interval` (Number) Interval used to measure the delay. Value: 0 to 4294967295. VyOS default: `100`.
- `default_queue_limit` (Number) Maximum queue size. Value: 1 to 4294967295.
- `default_queue_type` (String) Queue type for default traffic. Values: `drop-tail`, `fair-queue`, `fq-codel`, `priority` or `random-detect`. VyOS default: `fair-queue`.
- `default_target` (Number) Acceptable minimum standing/persistent queue delay. Value: 0 to 4294967295. VyOS default: `5`.
- `description` (String) Description. Value: a text with a maximum of 255 characters.

<a id="nested--classes"></a>
### Nested schema for `classes.<key>`

Optional:

- `codel_quantum` (Number) Deficit in the fair queuing algorithm. Value: 0 to 1048576. VyOS default: `1514`.
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `flows` (Number) Number of flows into which the incoming packets are classified. Value: 1 to 65536. VyOS default: `1024`.
- `interval` (Number) Interval used to measure the delay. Value: 0 to 4294967295. VyOS default: `100`.
- `match_groups` (Set of String) Filter group for QoS policy.
- `matches` (Map of Object) Class matching rule name. Map key: a text that does not start with `-`. See the [nested schema](#nested--classes--matches).
- `quantum` (Number) Packet scheduling quantum. Value: 1 to 4294967295.
- `queue_limit` (Number) Maximum queue size. Value: 1 to 4294967295.
- `queue_type` (String) Queue type for default traffic. Values: `drop-tail`, `fair-queue`, `fq-codel`, `priority` or `random-detect`. VyOS default: `drop-tail`.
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
tofu import vyos_qos_policy_round_robin.servers 'SERVERS'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_qos_policy_round_robin.servers
  id = "SERVERS"
}
```

## Related documents

- [`vyos_qos_interface`](vyos_qos_interface.md)
