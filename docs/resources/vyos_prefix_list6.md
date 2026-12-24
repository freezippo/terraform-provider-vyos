---
page_title: "vyos_prefix_list6 Resource"
subcategory: "Routing policy"
description: |-
  Configures a list of IPv6 prefixes to filter routes.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_prefix_list6

Configures a list of IPv6 prefixes to filter routes. Use it in a route map or directly in a BGP neighbor.

VyOS path: `policy prefix-list6 {name}`

## Example Usage

```hcl
resource "vyos_prefix_list6" "own" {
  name = "OWN6"
  rule = {
    10 = { action = "permit", prefix = "2001:db8::/32", le = 48 }
  }
}
```

## Notes

- Without `ge` and `le`, the rule matches only the exact prefix.
- A prefix that matches no rule is denied.
- To change the name while a different resource uses it, set `lifecycle { create_before_destroy = true }`. OpenTofu then makes the new object first. Set it also before you remove the object together with the reference.

## Schema

### Required

- `name` (String) IPv6 prefix-list filter. A change replaces the resource. Value: a name with letters, digits, `-` and `_`.

### Optional

- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `rule` (Map of Object) Rule for this prefix-list6. Map key: 1 to 65535. See the [nested schema](#nested--rule).

<a id="nested--rule"></a>
### Nested schema for `rule.<key>`

Required:

- `action` (String) Action to take on entries matching this rule. Values: `permit` or `deny`.
- `prefix` (String) Prefix to match. Value: an IPv6 network, for example `2001:db8::/32`.

Optional:

- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `ge` (Number) Prefix length to match a netmask greater than or equal to it. Value: 0 to 128.
- `le` (Number) Prefix length to match a netmask less than or equal to it. Value: 0 to 128.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_prefix_list6.own 'OWN6'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_prefix_list6.own
  id = "OWN6"
}
```

## Related documents

- [`vyos_prefix_list`](vyos_prefix_list.md)
- [`vyos_route_map`](vyos_route_map.md)
