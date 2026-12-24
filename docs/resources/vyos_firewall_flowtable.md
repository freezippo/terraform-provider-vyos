---
page_title: "vyos_firewall_flowtable Resource"
subcategory: "Firewall"
description: |-
  Configures a flowtable.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_firewall_flowtable

Configures a flowtable. Established connections use a short path through the router and bypass most of the firewall. This makes the router faster.

VyOS path: `firewall flowtable {name}`

## Example Usage

```hcl
# Established connections between the two ports bypass most of the firewall. This makes the router faster.
resource "vyos_firewall_flowtable" "main" {
  name       = "FAST"
  interfaces = ["eth0", "eth1"]
  offload    = "software"
}

resource "vyos_firewall_ipv4_forward" "main" {
  default_action = "drop"
  rules = {
    10 = { action = "offload", offload_target = vyos_firewall_flowtable.main.name, states = ["established", "related"] }
    20 = { action = "accept", states = ["established", "related"] }
    30 = { action = "accept", inbound_interface_name = "eth1" }
  }
}
```

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- The interfaces

## Notes

- A forward rule with the action `offload` sends the connections to the flowtable.
- `offload = "hardware"` needs a network card with this function.

## Schema

### Required

- `interfaces` (Set of String) Interfaces to use this flowtable.
- `name` (String) Flowtable. A change replaces the resource. Value: a name with letters, digits, `-`, `_` and `.`.

### Optional

- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `offload` (String) Offloading method. Values: `hardware` or `software`. VyOS default: `software`.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_firewall_flowtable.main 'FAST'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_firewall_flowtable.main
  id = "FAST"
}
```

## Related documents

- [`vyos_firewall_ipv4_forward`](vyos_firewall_ipv4_forward.md)
