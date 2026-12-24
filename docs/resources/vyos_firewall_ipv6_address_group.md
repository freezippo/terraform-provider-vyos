---
page_title: "vyos_firewall_ipv6_address_group Resource"
subcategory: "Firewall groups"
description: |-
  Configures a list of IPv6 addresses and address ranges.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_firewall_ipv6_address_group

Configures a list of IPv6 addresses and address ranges.

VyOS path: `firewall group ipv6-address-group {name}`

## Example Usage

```hcl
resource "vyos_firewall_ipv6_address_group" "servers" {
  name      = "SERVERS6"
  addresses = ["2001:db8:0:1::80", "2001:db8:0:1::100-2001:db8:0:1::1ff"]
}
```

## Notes

- Refer to a group with its name, for example `vyos_firewall_address_group.servers.name`. VyOS rejects a rule if the group does not exist.
- VyOS rejects the removal of a group that is in use.
- To change the name while a different resource uses it, set `lifecycle { create_before_destroy = true }`. OpenTofu then makes the new object first. Set it also before you remove the object together with the reference.
- A `!` in front of the name in a rule matches all traffic that is not in the group.

## Schema

### Required

- `name` (String) Firewall ipv6-address-group. A change replaces the resource. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

### Optional

- `addresses` (Set of String) Address-group member.
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `includes` (Set of String) Include another ipv6-address-group.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_firewall_ipv6_address_group.servers 'SERVERS6'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_firewall_ipv6_address_group.servers
  id = "SERVERS6"
}
```

## Related documents

- [`vyos_firewall_address_group`](vyos_firewall_address_group.md)
