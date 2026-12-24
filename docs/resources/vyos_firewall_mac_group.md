---
page_title: "vyos_firewall_mac_group Resource"
subcategory: "Firewall groups"
description: |-
  Configures a list of MAC addresses.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_firewall_mac_group

Configures a list of MAC addresses.

VyOS path: `firewall group mac-group {name}`

## Example Usage

```hcl
resource "vyos_firewall_mac_group" "admins" {
  name          = "ADMINS"
  mac_addresses = ["02:00:00:00:00:10", "02:00:00:00:00:11"]
}
```

## Notes

- Refer to a group with its name, for example `vyos_firewall_address_group.servers.name`. VyOS rejects a rule if the group does not exist.
- VyOS rejects the removal of a group that is in use.
- To change the name while a different resource uses it, set `lifecycle { create_before_destroy = true }`. OpenTofu then makes the new object first. Set it also before you remove the object together with the reference.
- A `!` in front of the name in a rule matches all traffic that is not in the group.

## Schema

### Required

- `name` (String) Firewall mac-group. A change replaces the resource. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

### Optional

- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `includes` (Set of String) Include another mac-group.
- `mac_addresses` (Set of String) Mac-group member. Value: a MAC address.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_firewall_mac_group.admins 'ADMINS'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_firewall_mac_group.admins
  id = "ADMINS"
}
```
