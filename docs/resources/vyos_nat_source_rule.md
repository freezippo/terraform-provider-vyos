---
page_title: "vyos_nat_source_rule Resource"
subcategory: "NAT"
description: |-
  Changes the source address of the traffic.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_nat_source_rule

Changes the source address of the traffic. Use it to connect a LAN with private addresses to the internet.

VyOS path: `nat source rule {rule}`

## Example Usage

```hcl
# The LAN uses the address of the WAN port.
resource "vyos_nat_source_rule" "lan" {
  rule                    = 100
  description             = "LAN to the internet"
  outbound_interface_name = "eth0"
  source_address          = "10.0.0.0/16"
  translation_address     = "masquerade"
}

# No NAT for the traffic to the other site. The smaller number has priority.
resource "vyos_nat_source_rule" "vpn" {
  rule                    = 50
  description             = "No NAT into the VPN"
  outbound_interface_name = "eth0"
  destination_address     = "10.1.0.0/16"
  exclude                 = true
}
```

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- The interface and the firewall groups

## Notes

- For a WAN port with a dynamic address, use `translation_address = "masquerade"`.
- To exclude traffic from NAT, for example into a VPN, write a rule with a smaller number and `exclude = true`.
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
- `load_balance_backend` (Map of Object) Translated IP address. Map key: an IPv4 address. See the [nested schema](#nested--load_balance_backend).
- `load_balance_hash` (Set of String) Define the parameters of the packet header to apply the hashing. Values: `source-address`, `destination-address`, `source-port`, `destination-port` or `random`. VyOS default: `random`.
- `log` (Boolean) Log packets hitting this rule.
- `outbound_interface_group` (String) Match interface-group.
- `outbound_interface_name` (String) Match interface. Values: an interface name, where `*` at the end matches many interfaces and `!` at the start excludes the interface or a VRF name.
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

<a id="nested--load_balance_backend"></a>
### Nested schema for `load_balance_backend.<key>`

Required:

- `weight` (String) Set probability for this output value.

## Import

The ID is the value of `rule`.

```bash
tofu import vyos_nat_source_rule.lan '100'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_nat_source_rule.lan
  id = "100"
}
```

## Related documents

- [`vyos_nat_destination_rule`](vyos_nat_destination_rule.md)
- [Guide: Internet gateway](../guides/internet-gateway.md)
