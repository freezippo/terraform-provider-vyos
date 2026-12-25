---
page_title: "vyos_config Resource"
subcategory: "Other configuration"
description: |-
  Manages any VyOS path as JSON.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_config

Manages any VyOS path as JSON. Use it for a path that has no typed resource. The provider examines the structure, but not the values.

> **Warning:** This resource removes each node below the path that is not in `config`. Use the longest possible path.

> **Warning:** `config` is not sensitive. If it contains a secret, write `sensitive(jsonencode({ ... }))`. The secret is always in the state.

## Example Usage

```hcl
# LLDP has no typed resource.
resource "vyos_config" "lldp" {
  path = ["service", "lldp"]
  config = jsonencode({
    interface            = { eth1 = {}, eth2 = {} }
    "management-address" = "10.0.0.1"
  })
}
```

## Notes

- Write `{}` for a node without a value. Do not write `true`.
- To find the structure, run `show configuration json` on the router.
- The sequence of the values in a list is not important.
- Do not manage one path with two resources. The provider cannot always find this mistake.
- If VyOS changes a value during the commit, OpenTofu shows an error. For example, write `encrypted-password` and not `plaintext-password`.

## Schema

### Required

- `config` (String) Configuration below the path, as JSON. Use jsonencode. Write {} for a node without a value, and a list for a node with many values.
- `path` (List of String) VyOS path, for example ["service", "lldp"]. It must have 2 items or more. A change replaces the resource.

## Import

The ID is the path with spaces. If an item contains a space, use a JSON list.

```bash
tofu import vyos_config.lldp 'service lldp'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_config.lldp
  id = "service lldp"
}
```

## Related documents

- Data source [`vyos_config`](../data-sources/config.md)
- [Guide: Import an existing router](../guides/import-existing-router.md)
