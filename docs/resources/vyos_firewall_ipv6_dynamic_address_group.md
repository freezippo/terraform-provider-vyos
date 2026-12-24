---
page_title: "vyos_firewall_ipv6_dynamic_address_group Resource"
subcategory: "Firewall groups"
description: |-
  Configures an IPv6 group that the firewall fills itself.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_firewall_ipv6_dynamic_address_group

Configures an IPv6 group that the firewall fills itself. A rule with `add_address_to_group_*` adds the address of the traffic.

VyOS path: `firewall group dynamic-group ipv6-address-group {name}`

## Example Usage

```hcl
resource "vyos_firewall_ipv6_dynamic_address_group" "scanners" {
  name = "SCANNERS6"
}

# Block a source for 1 hour after a connection to the telnet port.
resource "vyos_firewall_ipv6_input" "main" {
  default_action = "accept"
  rules = {
    10 = { action = "drop", source_group_dynamic_address_group = vyos_firewall_ipv6_dynamic_address_group.scanners.name }
    20 = {
      action                                            = "drop"
      protocol                                          = "tcp"
      destination_port                                  = "23"
      add_address_to_group_source_address_address_group = vyos_firewall_ipv6_dynamic_address_group.scanners.name
      add_address_to_group_source_address_timeout       = "1h"
    }
  }
}
```

## Notes

- OpenTofu does not know the addresses in the group.
- To change the name while a different resource uses it, set `lifecycle { create_before_destroy = true }`. OpenTofu then makes the new object first. Set it also before you remove the object together with the reference.

## Schema

### Required

- `name` (String) Firewall dynamic IPv6 address group. A change replaces the resource. Value: a name with letters, digits, `-`, `_` and `.`.

### Optional

- `description` (String) Description. Value: a text with a maximum of 255 characters.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_firewall_ipv6_dynamic_address_group.scanners 'SCANNERS6'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_firewall_ipv6_dynamic_address_group.scanners
  id = "SCANNERS6"
}
```

## Related documents

- [`vyos_firewall_ipv6_input`](vyos_firewall_ipv6_input.md)
- [`vyos_firewall_dynamic_address_group`](vyos_firewall_dynamic_address_group.md)
