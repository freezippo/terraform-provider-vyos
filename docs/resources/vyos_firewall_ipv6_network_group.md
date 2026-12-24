---
page_title: "vyos_firewall_ipv6_network_group Resource"
subcategory: "Firewall groups"
description: |-
  Configures a list of IPv6 networks.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_firewall_ipv6_network_group

Configures a list of IPv6 networks.

VyOS path: `firewall group ipv6-network-group {name}`

## Example Usage

```hcl
resource "vyos_firewall_ipv6_network_group" "internal" {
  name     = "INTERNAL6"
  networks = ["2001:db8::/32", "fc00::/7"]
}
```

## Notes

- Refer to a group with its name, for example `vyos_firewall_address_group.servers.name`. VyOS rejects a rule if the group does not exist.
- VyOS rejects the removal of a group that is in use.
- To change the name while a different resource uses it, set `lifecycle { create_before_destroy = true }`. OpenTofu then makes the new object first. Set it also before you remove the object together with the reference.
- A `!` in front of the name in a rule matches all traffic that is not in the group.

## Schema

### Required

- `name` (String) Firewall ipv6-network-group. A change replaces the resource. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

### Optional

- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `includes` (Set of String) Include another ipv6-network-group.
- `networks` (Set of String) Network-group member. Value: an IPv6 network, for example `2001:db8::/32`.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_firewall_ipv6_network_group.internal 'INTERNAL6'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_firewall_ipv6_network_group.internal
  id = "INTERNAL6"
}
```

## Related documents

- [`vyos_firewall_network_group`](vyos_firewall_network_group.md)
