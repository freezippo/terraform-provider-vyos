---
page_title: "vyos_policy_local_route6 Resource"
subcategory: "Routing policy"
description: |-
  Configures policy-based routing for IPv6 traffic from the router itself.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_policy_local_route6

Configures policy-based routing for IPv6 traffic from the router itself.

VyOS path: `policy local-route6`

## Example Usage

```hcl
resource "vyos_static_table" "isp2" {
  table   = 100
  routes6 = { "::/0" = { next_hop = { "2001:db8:2::1" = {} } } }
}

resource "vyos_policy_local_route6" "main" {
  rules = {
    10 = { source_addresses = ["2001:db8:2::2"], set_table = vyos_static_table.isp2.table }
  }
}
```

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- `vyos_static_table`

## Notes

- A router has only one resource of this type.
- VyOS examines the rules from the smallest to the largest number and stops at the first match. Leave space between the numbers, for example 10, 20, 30.

## Schema

### Required

- `rules` (Map of Object) IPv6 policy local-route rule set number. Map key: 1 to 32765. See the [nested schema](#nested--rules).

<a id="nested--rules"></a>
### Nested schema for `rules.<key>`

Optional:

- `destination_addresses` (Set of String) IPv6 address or prefix. Values: an IPv6 address or an IPv6 network, for example `2001:db8::/32`.
- `destination_port` (Number) Port number used by connection. Value: 1 to 65535.
- `fwmark` (Number) Match fwmark value. Value: 1 to 2147483647.
- `inbound_interface` (String) Inbound Interface.
- `protocol` (String) Protocol to match (protocol name or number).
- `set_table` (String) Routing table to forward packet with.
- `set_vrf` (String) VRF to forward packet with.
- `source_addresses` (Set of String) IPv6 address or prefix. Values: an IPv6 address or an IPv6 network, for example `2001:db8::/32`.
- `source_port` (Number) Port number used by connection. Value: 1 to 65535.

## Import

The ID is always `policy local-route6`.

```bash
tofu import vyos_policy_local_route6.main 'policy local-route6'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_policy_local_route6.main
  id = "policy local-route6"
}
```

## Related documents

- [`vyos_static_table`](vyos_static_table.md)
- [`vyos_policy_local_route`](vyos_policy_local_route.md)
