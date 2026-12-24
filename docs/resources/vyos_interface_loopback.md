---
page_title: "vyos_interface_loopback Resource"
subcategory: "Interfaces"
description: |-
  Adds addresses to the loopback interface `lo`.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_interface_loopback

Adds addresses to the loopback interface `lo`. The addresses `127.0.0.1` and `::1` always exist.

VyOS path: `interfaces loopback {name}`

## Example Usage

```hcl
resource "vyos_interface_loopback" "lo" {
  name        = "lo"
  description = "Router ID"
  addresses   = ["10.255.255.1/32"]
}
```

## Notes

- VyOS makes this entry itself. Import it, if it has a configuration. The destroy operation removes the content of the entry, and the entry stays.

## Schema

### Required

- `name` (String) Loopback Interface. A change replaces the resource. Rule: Loopback interface must be named lo.

### Optional

- `addresses` (Set of String) IP address. Value: an address with a prefix length, for example `192.0.2.1/24`.
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `ip_source_validation` (String) Source validation by reversed path (RFC3704). Values: `strict`, `loose` or `disable`.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_interface_loopback.lo 'lo'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_interface_loopback.lo
  id = "lo"
}
```

## Related documents

- [`vyos_interface_dummy`](vyos_interface_dummy.md)
