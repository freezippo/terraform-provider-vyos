---
page_title: "vyos_firewall_remote_group Resource"
subcategory: "Firewall groups"
description: |-
  Configures a group that VyOS downloads from a URL, for example a list of known attackers.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_firewall_remote_group

Configures a group that VyOS downloads from a URL, for example a list of known attackers.

VyOS path: `firewall group remote-group {name}`

## Example Usage

```hcl
# The router downloads the list at regular intervals.
resource "vyos_firewall_remote_group" "blocklist" {
  name        = "BLOCKLIST"
  description = "Known attackers"
  url         = "https://lists.example.com/blocklist.txt"
}

resource "vyos_firewall_ipv4_input" "main" {
  default_action = "accept"
  rules = {
    10 = { action = "drop", source_group_remote_group = vyos_firewall_remote_group.blocklist.name }
  }
}
```

## Notes

- The person who controls the URL controls the firewall rule. Use HTTPS and a source that you trust.
- To change the name while a different resource uses it, set `lifecycle { create_before_destroy = true }`. OpenTofu then makes the new object first. Set it also before you remove the object together with the reference.

## Schema

### Required

- `name` (String) . A change replaces the resource.
- `url` (String) Remote URL.

### Optional

- `description` (String) Description.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_firewall_remote_group.blocklist 'BLOCKLIST'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_firewall_remote_group.blocklist
  id = "BLOCKLIST"
}
```

## Related documents

- [`vyos_firewall_ipv4_input`](vyos_firewall_ipv4_input.md)
- [`vyos_firewall_domain_group`](vyos_firewall_domain_group.md)
