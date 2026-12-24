---
page_title: "vyos_prefix_list Resource"
subcategory: "Routing policy"
description: |-
  Configures a list of IPv4 prefixes to filter routes.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_prefix_list

Configures a list of IPv4 prefixes to filter routes. Use it in a route map or directly in a BGP neighbor.

VyOS path: `policy prefix-list {name}`

## Example Usage

```hcl
resource "vyos_prefix_list" "import" {
  name        = "IMPORT"
  description = "Accept prefixes from /8 to /24, but no private networks"
  rule = {
    10 = { action = "deny", prefix = "10.0.0.0/8", le = 32 }
    20 = { action = "permit", prefix = "0.0.0.0/0", ge = 8, le = 24 }
  }
}
```

## Notes

- Without `ge` and `le`, the rule matches only the exact prefix.
- A prefix that matches no rule is denied.
- To change the name while a different resource uses it, set `lifecycle { create_before_destroy = true }`. OpenTofu then makes the new object first. Set it also before you remove the object together with the reference.

## Schema

### Required

- `name` (String) IP prefix-list filter. A change replaces the resource. Value: a name with letters, digits, `-` and `_`.

### Optional

- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `rule` (Map of Object) Rule for this prefix-list. Map key: 1 to 65535. See the [nested schema](#nested--rule).

<a id="nested--rule"></a>
### Nested schema for `rule.<key>`

Required:

- `action` (String) Action to take on entries matching this rule. Values: `permit` or `deny`.
- `prefix` (String) Prefix to match. Value: an IPv4 network, for example `192.0.2.0/24`.

Optional:

- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `ge` (Number) Prefix length to match a netmask greater than or equal to it. Value: 0 to 32.
- `le` (Number) Prefix length to match a netmask less than or equal to it. Value: 0 to 32.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_prefix_list.import 'IMPORT'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_prefix_list.import
  id = "IMPORT"
}
```

## Related documents

- [`vyos_prefix_list6`](vyos_prefix_list6.md)
- [`vyos_route_map`](vyos_route_map.md)
- [`vyos_bgp_neighbor`](vyos_bgp_neighbor.md)
