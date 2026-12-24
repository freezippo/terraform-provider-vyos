---
page_title: "vyos_nat_destination_rule Resource"
subcategory: "NAT"
description: |-
  Changes the destination address of the traffic.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_nat_destination_rule

Changes the destination address of the traffic. Use it for port forwarding and to distribute connections.

VyOS path: `nat destination rule {rule}`

> **Warning:** A rule for TCP port 443 without `destination_address` or `inbound_interface_name` also takes the traffic to the HTTPS API of the router.

## Example Usage

```hcl
# Port forwarding to a web server.
resource "vyos_nat_destination_rule" "web" {
  rule                   = 100
  description            = "Web server"
  inbound_interface_name = "eth0"
  protocol               = "tcp"
  destination_port       = "443"
  translation_address    = "10.0.0.80"
  translation_port       = "8443"
}

# Distribute the connections to two servers.
resource "vyos_nat_destination_rule" "mail" {
  rule                   = 110
  inbound_interface_name = "eth0"
  protocol               = "tcp"
  destination_port       = "25"
  load_balance_hash      = ["source-address"]
  load_balance_backend = {
    "10.0.0.25" = { weight = 50 }
    "10.0.0.26" = { weight = 50 }
  }
}
```

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- The interface and the firewall groups

## Notes

- Also accept the traffic in `vyos_firewall_ipv4_forward`. Use the internal address and the internal port there.
- Each NAT rule is one resource. The provider cannot see a rule that a person adds on the router. Leave space between the numbers, for example 100, 110, 120.

## Schema

### Required

- `rule` (String) Rule number for NAT. A change replaces the resource. Value: 1 to 999999.

### Optional

- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `destination_address` (String) IP address, subnet, or range.
- `destination_fqdn` (String) Fully qualified domain name. Value: a domain name.
- `destination_group_address_group` (String) Group of addresses.
- `destination_group_domain_group` (String) Group of domains.
- `destination_group_mac_group` (String) Group of MAC addresses.
- `destination_group_network_group` (String) Group of networks.
- `destination_group_port_group` (String) Group of ports.
- `destination_port` (String) Port number.
- `disable` (Boolean) Disable instance.
- `exclude` (Boolean) Exclude packets matching this rule from NAT.
- `inbound_interface_group` (String) Match interface-group.
- `inbound_interface_name` (String) Match interface. Values: an interface name, where `*` at the end matches many interfaces and `!` at the start excludes the interface or a VRF name.
- `load_balance_backend` (Map of Object) Translated IP address. Map key: an IPv4 address. See the [nested schema](#nested--load_balance_backend).
- `load_balance_hash` (Set of String) Define the parameters of the packet header to apply the hashing. Values: `source-address`, `destination-address`, `source-port`, `destination-port` or `random`. VyOS default: `random`.
- `log` (Boolean) Log packets hitting this rule.
- `packet_type` (String) Packet type. Values: `broadcast`, `host`, `multicast` or `other`.
- `protocol` (String) Protocol to NAT. VyOS default: `all`.
- `source_address` (String) IP address, subnet, or range.
- `source_fqdn` (String) Fully qualified domain name. Value: a domain name.
- `source_group_address_group` (String) Group of addresses.
- `source_group_domain_group` (String) Group of domains.
- `source_group_mac_group` (String) Group of MAC addresses.
- `source_group_network_group` (String) Group of networks.
- `source_group_port_group` (String) Group of ports.
- `source_port` (String) Port number.
- `translation_address` (String) IP address, subnet, or range.
- `translation_options_address_mapping` (String) Address mapping options. Values: `persistent` or `random`. VyOS default: `random`.
- `translation_options_port_mapping` (String) Port mapping options. Values: `random` or `none`. VyOS default: `none`.
- `translation_port` (String) Port number.
- `translation_redirect` (Object) Redirect to local host. See the [nested schema](#nested--translation_redirect).

<a id="nested--load_balance_backend"></a>
### Nested schema for `load_balance_backend.<key>`

Required:

- `weight` (String) Set probability for this output value.

<a id="nested--translation_redirect"></a>
### Nested schema for `translation_redirect`

Optional:

- `port` (String) Port number.

## Import

The ID is the value of `rule`.

```bash
tofu import vyos_nat_destination_rule.web '100'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_nat_destination_rule.web
  id = "100"
}
```

## Related documents

- [`vyos_nat_source_rule`](vyos_nat_source_rule.md)
- [`vyos_firewall_ipv4_forward`](vyos_firewall_ipv4_forward.md)
- [Guide: Internet gateway](../guides/internet-gateway.md)
