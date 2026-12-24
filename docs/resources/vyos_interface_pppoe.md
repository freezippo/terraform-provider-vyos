---
page_title: "vyos_interface_pppoe Resource"
subcategory: "Interfaces"
description: |-
  Connects to an internet provider with PPPoE, for example on a DSL or fiber line.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_interface_pppoe

Connects to an internet provider with PPPoE, for example on a DSL or fiber line.

VyOS path: `interfaces pppoe {name}`

## Example Usage

```hcl
# A DSL or fiber line with PPPoE. The provider also delegates an IPv6 prefix.
resource "vyos_interface_pppoe" "wan" {
  name                    = "pppoe0"
  description             = "Internet"
  source_interface        = "eth0"
  authentication_username = "customer@example.net"
  authentication_password = var.pppoe_password
  mtu                     = 1492
  ip_adjust_mss           = "clamp-mss-to-pmtu"
  ipv6_address_autoconf   = true

  dhcpv6_options_pd = {
    "0" = {
      length     = 56
      interfaces = { eth1 = { sla_id = 1, address = "1" } }
    }
  }
}
```

Declare `var.pppoe_password` as an input variable with `sensitive = true`. Do not write secrets in the configuration.

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- The interface in `source_interface`. It does not need an address.

## Notes

- VyOS adds a default route through this interface. To prevent it, set `no_default_route = true`.
- PPPoE uses 8 bytes of each packet. Set `mtu = 1492` and `ip_adjust_mss = "clamp-mss-to-pmtu"`.

## Schema

### Required

- `name` (String) Point-to-Point Protocol over Ethernet (PPPoE) Interface. A change replaces the resource. Value: `pppoe` and a number, for example `pppoe0`.
- `source_interface` (String) Interface used to establish connection.

### Optional

- `access_concentrator` (String) Access concentrator name. Value: a name with letters, digits, `-` and `_`.
- `addresses` (Set of String) IP address.
- `authentication_password` (String, Sensitive) Password used for authentication.
- `authentication_username` (String) Username used for authentication. Value: a text with a maximum of 128 ASCII characters.
- `connect_on_demand` (Boolean) Establishment connection automatically when traffic is sent.
- `default_route_distance` (Number) Distance for installed default route. Value: 1 to 255. VyOS default: `1`.
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `dhcpv6_options_duid` (String) DHCP unique identifier (DUID) to be sent by client. Value: a DUID in hexadecimal bytes, for example `00:01:00:01:12:34:56:78`.
- `dhcpv6_options_no_release` (Boolean) Do not send a release message on client exit.
- `dhcpv6_options_no_request_dns` (Boolean) Do not request DNS servers.
- `dhcpv6_options_no_request_domain_name` (Boolean) Do not request domain name.
- `dhcpv6_options_parameters_only` (Boolean) Acquire only config parameters, no address.
- `dhcpv6_options_pd` (Map of Object) DHCPv6 prefix delegation interface statement. Map key: 0 to 9223372036854775807. See the [nested schema](#nested--dhcpv6_options_pd).
- `dhcpv6_options_rapid_commit` (Boolean) Wait for immediate reply instead of advertisements.
- `dhcpv6_options_temporary` (Boolean) IPv6 temporary address.
- `disable` (Boolean) Administratively disable interface.
- `holdoff` (Number) Delay before re-dial to the access concentrator when PPP session terminated by peer (in seconds). Value: 0 to 86400. VyOS default: `30`.
- `host_uniq` (String) PPPoE RFC2516 host-uniq tag. Rule: Host-uniq must be specified as hex-adecimal byte-string (even number of HEX characters).
- `idle_timeout` (Number) Delay before disconnecting idle session (in seconds). Value: 0 to 86400.
- `ip_adjust_mss` (String) Adjust TCP MSS value. Values: `clamp-mss-to-pmtu` or 536 to 65535.
- `ip_disable_forwarding` (Boolean) Disable IP forwarding on this interface.
- `ip_source_validation` (String) Source validation by reversed path (RFC3704). Values: `strict`, `loose` or `disable`.
- `ipv6_address_autoconf` (Boolean) Enable acquisition of IPv6 address using stateless autoconfig (SLAAC).
- `ipv6_address_interface_identifier` (String) SLAAC interface identifier.
- `ipv6_adjust_mss` (String) Adjust TCP MSS value. Values: `clamp-mss-to-pmtu` or 536 to 65535.
- `ipv6_disable_forwarding` (Boolean) Disable IP forwarding on this interface.
- `local_address` (String) IPv4 address of local end of the PPPoE link. Value: an IPv4 address.
- `mru` (Number) Maximum Receive Unit (MRU) (default: MTU value). Value: 128 to 16384.
- `mtu` (Number) Maximum Transmission Unit (MTU). Value: 68 to 1500. VyOS default: `1492`.
- `no_default_route` (Boolean) Do not install default route to system.
- `no_peer_dns` (Boolean) Do not use DNS servers provided by the peer.
- `remote_address` (String) IPv4 address of remote end of the PPPoE link. Value: an IPv4 address.
- `service_name` (String) Service name, only connect to access concentrators advertising this. Rule: Service name must be alphanumeric only.
- `vrf` (String) VRF instance name. Value: a VRF name.

<a id="nested--dhcpv6_options_pd"></a>
### Nested schema for `dhcpv6_options_pd.<key>`

Optional:

- `interfaces` (Map of Object) Delegate IPv6 prefix from provider to this interface. See the [nested schema](#nested--dhcpv6_options_pd--interfaces).
- `length` (Number) Request IPv6 prefix length from peer. Value: 32 to 64. VyOS default: `64`.

<a id="nested--dhcpv6_options_pd--interfaces"></a>
### Nested schema for `dhcpv6_options_pd.<key>.interfaces.<key>`

Optional:

- `address` (Number) Local interface address assigned to interface (default: EUI-64). Value: 0 to 9223372036854775807.
- `sla_id` (Number) Interface site-Level aggregator (SLA). Value: 0 to 65535.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_interface_pppoe.wan 'pppoe0'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_interface_pppoe.wan
  id = "pppoe0"
}
```

## Related documents

- [`vyos_nat_source_rule`](vyos_nat_source_rule.md)
- [`vyos_interface_ethernet`](vyos_interface_ethernet.md)
