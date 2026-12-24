---
page_title: "vyos_firewall_dynamic_address_group Resource"
subcategory: "Firewall groups"
description: |-
  Configures an IPv4 group that the firewall fills itself.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_firewall_dynamic_address_group

Configures an IPv4 group that the firewall fills itself. A rule with `add_address_to_group_*` adds the address of the traffic, for example for port knocking.

VyOS path: `firewall group dynamic-group address-group {name}`

## Example Usage

```hcl
# Port knocking: a connection to port 2222 opens SSH for 5 minutes.
resource "vyos_firewall_dynamic_address_group" "knock" {
  name        = "KNOCK"
  description = "The firewall fills this group"
}

resource "vyos_firewall_ipv4_input" "main" {
  default_action = "accept"
  rules = {
    10 = {
      action                                            = "drop"
      protocol                                          = "tcp"
      destination_port                                  = "2222"
      add_address_to_group_source_address_address_group = vyos_firewall_dynamic_address_group.knock.name
      add_address_to_group_source_address_timeout       = "5m"
    }
    20 = {
      action                             = "accept"
      protocol                           = "tcp"
      destination_port                   = "22"
      source_group_dynamic_address_group = vyos_firewall_dynamic_address_group.knock.name
    }
    30 = { action = "drop", protocol = "tcp", destination_port = "22" }
  }
}
```

## Notes

- OpenTofu does not know the addresses in the group.
- To change the name while a different resource uses it, set `lifecycle { create_before_destroy = true }`. OpenTofu then makes the new object first. Set it also before you remove the object together with the reference.

## Schema

### Required

- `name` (String) Firewall dynamic address group. A change replaces the resource. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

### Optional

- `description` (String) Description. Value: a text with a maximum of 255 characters.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_firewall_dynamic_address_group.knock 'KNOCK'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_firewall_dynamic_address_group.knock
  id = "KNOCK"
}
```

## Related documents

- [`vyos_firewall_ipv4_input`](vyos_firewall_ipv4_input.md)
- [`vyos_firewall_ipv6_dynamic_address_group`](vyos_firewall_ipv6_dynamic_address_group.md)
