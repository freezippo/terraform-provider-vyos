---
page_title: "vyos_system_sysctl Resource"
subcategory: "System"
description: |-
  Sets kernel parameters.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_system_sysctl

Sets kernel parameters.

VyOS path: `system sysctl`

## Example Usage

```hcl
resource "vyos_system_sysctl" "main" {
  parameters = {
    "net.core.rmem_max"                 = { value = "16777216" }
    "net.ipv4.neigh.default.gc_thresh3" = { value = "8192" }
  }
}
```

## Notes

- A router has only one resource of this type.
- If you remove a parameter, the kernel keeps the last value until the subsequent reboot.
- If the kernel rejects a value, VyOS gives no error. Examine the value on the router.

## Schema

### Required

- `parameters` (Map of Object) Sysctl key name. See the [nested schema](#nested--parameters).

<a id="nested--parameters"></a>
### Nested schema for `parameters.<key>`

Required:

- `value` (String) Sysctl configuration value.

## Import

The ID is always `system sysctl`.

```bash
tofu import vyos_system_sysctl.main 'system sysctl'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_system_sysctl.main
  id = "system sysctl"
}
```

## Related documents

- [`vyos_system_option`](vyos_system_option.md)
- [`vyos_system_conntrack`](vyos_system_conntrack.md)
