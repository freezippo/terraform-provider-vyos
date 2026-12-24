---
page_title: "vyos_firewall_interface_group Resource"
subcategory: "Firewall groups"
description: |-
  Configures a list of interfaces for firewall rules.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_firewall_interface_group

Configures a list of interfaces for firewall rules.

VyOS path: `firewall group interface-group {name}`

## Example Usage

```hcl
resource "vyos_firewall_interface_group" "lan" {
  name       = "LAN"
  interfaces = ["eth1", "eth1.10", "wg0"]
}

resource "vyos_firewall_ipv4_forward" "main" {
  default_action = "drop"
  rules = {
    10 = { action = "accept", states = ["established", "related"] }
    20 = { action = "accept", inbound_interface_group = vyos_firewall_interface_group.lan.name }
  }
}
```

## Notes

- Refer to a group with its name, for example `vyos_firewall_address_group.servers.name`. VyOS rejects a rule if the group does not exist.
- VyOS rejects the removal of a group that is in use.
- To change the name while a different resource uses it, set `lifecycle { create_before_destroy = true }`. OpenTofu then makes the new object first. Set it also before you remove the object together with the reference.
- A `!` in front of the name in a rule matches all traffic that is not in the group.

## Schema

### Required

- `name` (String) Firewall interface-group. A change replaces the resource. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

### Optional

- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `includes` (Set of String) Include another interface-group.
- `interfaces` (Set of String) Interface-group member.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_firewall_interface_group.lan 'LAN'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_firewall_interface_group.lan
  id = "LAN"
}
```

## Related documents

- [`vyos_firewall_zones`](vyos_firewall_zones.md)
