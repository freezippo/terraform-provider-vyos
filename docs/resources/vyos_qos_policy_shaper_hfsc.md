---
page_title: "vyos_qos_policy_shaper_hfsc Resource"
subcategory: "QoS"
description: |-
  Divides the bandwidth between classes of traffic with service curves (HFSC).
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_qos_policy_shaper_hfsc

Divides the bandwidth between classes of traffic with service curves (HFSC). It can control the bandwidth and the delay independently.

VyOS path: `qos policy shaper-hfsc {name}`

## Example Usage

```hcl
resource "vyos_qos_policy_shaper_hfsc" "wan" {
  name                 = "HFSC-OUT"
  bandwidth            = "100mbit"
  default_linkshare_m2 = "20mbit"

  classes = {
    "10" = {
      linkshare_m2 = "50mbit"
      matches      = { servers = { ip_source_address = "10.0.10.0/24" } }
    }
  }
}
```

## Notes

- The policy has no effect until a `vyos_qos_interface` uses it.
- Use a different name for each QoS policy, also if the types are different. VyOS finds a conflict only when `vyos_qos_interface` exists.

## Schema

### Required

- `classes` (Map of Object) Class ID. Map key: 1 to 4095. See the [nested schema](#nested--classes).
- `name` (String) Hierarchical Fair Service Curve's policy. A change replaces the resource. Value: a name with letters, digits, `-` and `_`.

### Optional

- `bandwidth` (String) Available bandwidth for this policy. VyOS default: `auto`.
- `default_linkshare_d` (Number) Service curve delay. Value: 0 to 65535.
- `default_linkshare_m1` (String) Linkshare m1 parameter for class traffic. VyOS default: `0bit`.
- `default_linkshare_m2` (String) Linkshare m2 parameter for class traffic. VyOS default: `100%`.
- `default_realtime_d` (Number) Service curve delay. Value: 0 to 65535.
- `default_realtime_m1` (String) Linkshare m1 parameter for class traffic. VyOS default: `0bit`.
- `default_realtime_m2` (String) Linkshare m2 parameter for class traffic. VyOS default: `100%`.
- `default_upperlimit_d` (Number) Service curve delay. Value: 0 to 65535.
- `default_upperlimit_m1` (String) Linkshare m1 parameter for class traffic. VyOS default: `0bit`.
- `default_upperlimit_m2` (String) Linkshare m2 parameter for class traffic. VyOS default: `100%`.
- `description` (String) Description. Value: a text with a maximum of 255 characters.

<a id="nested--classes"></a>
### Nested schema for `classes.<key>`

Optional:

- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `linkshare_d` (Number) Service curve delay. Value: 0 to 65535.
- `linkshare_m1` (String) Linkshare m1 parameter for class traffic. VyOS default: `0bit`.
- `linkshare_m2` (String) Linkshare m2 parameter for class traffic. VyOS default: `100%`.
- `match_groups` (Set of String) Filter group for QoS policy.
- `matches` (Map of Object) Class matching rule name. Map key: a text that does not start with `-`. See the [nested schema](#nested--classes--matches).
- `realtime_d` (Number) Service curve delay. Value: 0 to 65535.
- `realtime_m1` (String) Linkshare m1 parameter for class traffic. VyOS default: `0bit`.
- `realtime_m2` (String) Linkshare m2 parameter for class traffic. VyOS default: `100%`.
- `upperlimit_d` (Number) Service curve delay. Value: 0 to 65535.
- `upperlimit_m1` (String) Linkshare m1 parameter for class traffic. VyOS default: `0bit`.
- `upperlimit_m2` (String) Linkshare m2 parameter for class traffic. VyOS default: `100%`.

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
tofu import vyos_qos_policy_shaper_hfsc.wan 'HFSC-OUT'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_qos_policy_shaper_hfsc.wan
  id = "HFSC-OUT"
}
```

## Related documents

- [`vyos_qos_interface`](vyos_qos_interface.md)
- [`vyos_qos_policy_shaper`](vyos_qos_policy_shaper.md)
