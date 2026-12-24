---
page_title: "vyos_nat_static_rule Resource"
subcategory: "NAT"
description: |-
  Connects one public address to one internal address in the two directions (1:1 NAT).
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_nat_static_rule

Connects one public address to one internal address in the two directions (1:1 NAT).

VyOS path: `nat static rule {rule}`

## Example Usage

```hcl
# 1:1 NAT between a public address and a server.
resource "vyos_nat_static_rule" "server" {
  rule                = 10
  description         = "Server with its own public address"
  inbound_interface   = "eth0"
  destination_address = "203.0.113.10"
  translation_address = "10.0.0.10"
}
```

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- The interface

## Notes

- The router must reply to ARP requests for the public address. Add the address to the interface, or ask the provider to route it to the router.
- Each NAT rule is one resource. The provider cannot see a rule that a person adds on the router. Leave space between the numbers, for example 100, 110, 120.

## Schema

### Required

- `destination_address` (String) IP address, prefix. Values: an IPv4 address or an IPv4 network, for example `192.0.2.0/24`.
- `inbound_interface` (String) Inbound interface of NAT traffic.
- `rule` (String) Rule number for NAT. A change replaces the resource.
- `translation_address` (String) IP address, prefix. Values: an IPv4 address or an IPv4 network, for example `192.0.2.0/24`.

### Optional

- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `log` (Boolean) Log packets hitting this rule.

## Import

The ID is the value of `rule`.

```bash
tofu import vyos_nat_static_rule.server '10'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_nat_static_rule.server
  id = "10"
}
```

## Related documents

- [`vyos_nat_source_rule`](vyos_nat_source_rule.md)
- [`vyos_nat_destination_rule`](vyos_nat_destination_rule.md)
