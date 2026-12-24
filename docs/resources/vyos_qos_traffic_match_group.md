---
page_title: "vyos_qos_traffic_match_group Resource"
subcategory: "QoS"
description: |-
  Configures a list of conditions that many QoS policies can use.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_qos_traffic_match_group

Configures a list of conditions that many QoS policies can use.

VyOS path: `qos traffic-match-group {name}`

## Example Usage

```hcl
# The same conditions for many policies.
resource "vyos_qos_traffic_match_group" "voice" {
  name = "VOICE"
  matches = {
    rtp = { ip_dscp = "EF" }
    sip = { ip_protocol = "udp", ip_destination_port = 5060 }
  }
}

resource "vyos_qos_policy_shaper" "wan" {
  name              = "WAN-OUT"
  bandwidth         = "100mbit"
  default_bandwidth = "80%"
  classes = {
    "10" = { bandwidth = "20%", match_groups = [vyos_qos_traffic_match_group.voice.name] }
  }
}
```

## Notes

- To change the name while a different resource uses it, set `lifecycle { create_before_destroy = true }`. OpenTofu then makes the new object first. Set it also before you remove the object together with the reference.

## Schema

### Required

- `name` (String) Filter group for QoS policy. A change replaces the resource. Value: a text that does not start with `-`.

### Optional

- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `match_groups` (Set of String) Filter group for QoS policy.
- `matches` (Map of Object) Class matching rule name. Map key: a text that does not start with `-`. See the [nested schema](#nested--matches).

<a id="nested--matches"></a>
### Nested schema for `matches.<key>`

Optional:

- `description` (String) Description. Value: a text with a maximum of 255 characters.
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
tofu import vyos_qos_traffic_match_group.voice 'VOICE'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_qos_traffic_match_group.voice
  id = "VOICE"
}
```

## Related documents

- [`vyos_qos_policy_shaper`](vyos_qos_policy_shaper.md)
