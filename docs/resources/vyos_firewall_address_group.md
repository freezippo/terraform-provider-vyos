---
page_title: "vyos_firewall_address_group Resource"
subcategory: "Firewall groups"
description: |-
  Configures a list of IPv4 addresses and address ranges.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_firewall_address_group

Configures a list of IPv4 addresses and address ranges.

VyOS path: `firewall group address-group {name}`

## Example Usage

```hcl
resource "vyos_firewall_address_group" "servers" {
  name        = "SERVERS"
  description = "Web and mail servers"
  addresses   = ["10.0.0.80", "10.0.0.25", "10.0.0.90-10.0.0.99"]

  # If you change the name, OpenTofu makes the new group before it removes the old group.
  lifecycle { create_before_destroy = true }
}
```

## Notes

- Refer to a group with its name, for example `vyos_firewall_address_group.servers.name`. VyOS rejects a rule if the group does not exist.
- VyOS rejects the removal of a group that is in use.
- To change the name while a different resource uses it, set `lifecycle { create_before_destroy = true }`. OpenTofu then makes the new object first. Set it also before you remove the object together with the reference.
- A `!` in front of the name in a rule matches all traffic that is not in the group.

## Schema

### Required

- `name` (String) Firewall address-group. A change replaces the resource. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

### Optional

- `addresses` (Set of String) Address-group member.
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `includes` (Set of String) Include another address-group.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_firewall_address_group.servers 'SERVERS'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_firewall_address_group.servers
  id = "SERVERS"
}
```

## Related documents

- [`vyos_firewall_network_group`](vyos_firewall_network_group.md)
- [`vyos_firewall_ipv6_address_group`](vyos_firewall_ipv6_address_group.md)
