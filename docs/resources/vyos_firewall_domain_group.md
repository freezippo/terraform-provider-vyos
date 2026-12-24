---
page_title: "vyos_firewall_domain_group Resource"
subcategory: "Firewall groups"
description: |-
  Configures a list of domain names.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_firewall_domain_group

Configures a list of domain names. VyOS finds the addresses of the names at regular intervals.

VyOS path: `firewall group domain-group {name}`

## Example Usage

```hcl
# The router resolves the names again at regular intervals.
resource "vyos_firewall_domain_group" "updates" {
  name      = "UPDATES"
  addresses = ["deb.debian.org", "security.debian.org"]
}
```

## Notes

- Refer to a group with its name, for example `vyos_firewall_address_group.servers.name`. VyOS rejects a rule if the group does not exist.
- VyOS rejects the removal of a group that is in use.
- To change the name while a different resource uses it, set `lifecycle { create_before_destroy = true }`. OpenTofu then makes the new object first. Set it also before you remove the object together with the reference.
- A `!` in front of the name in a rule matches all traffic that is not in the group.

## Schema

### Required

- `name` (String) Firewall domain-group. A change replaces the resource. Rule: Name of domain-group can only contain alphanumeric letters, hyphen, underscores and not start with numeric.

### Optional

- `addresses` (Set of String) Domain-group member. Value: a domain name.
- `description` (String) Description. Value: a text with a maximum of 255 characters.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_firewall_domain_group.updates 'UPDATES'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_firewall_domain_group.updates
  id = "UPDATES"
}
```

## Related documents

- [`vyos_firewall_remote_group`](vyos_firewall_remote_group.md)
