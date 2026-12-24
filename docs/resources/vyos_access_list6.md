---
page_title: "vyos_access_list6 Resource"
subcategory: "Routing policy"
description: |-
  Configures an IPv6 access list to filter routes.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_access_list6

Configures an IPv6 access list to filter routes. It does not filter the traffic, use the firewall for that.

VyOS path: `policy access-list6 {name}`

## Example Usage

```hcl
resource "vyos_access_list6" "management" {
  name = "MANAGEMENT6"
  rule = {
    10 = { action = "permit", source_network = "2001:db8:0:1::/64" }
    20 = { action = "deny", source_any = true }
  }
}
```

## Notes

- To change the name while a different resource uses it, set `lifecycle { create_before_destroy = true }`. OpenTofu then makes the new object first. Set it also before you remove the object together with the reference.

## Schema

### Required

- `name` (String) IPv6 access-list filter. A change replaces the resource.

### Optional

- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `rule` (Map of Object) Rule for this access-list6. Map key: 1 to 65535. See the [nested schema](#nested--rule).

<a id="nested--rule"></a>
### Nested schema for `rule.<key>`

Required:

- `action` (String) Action to take on entries matching this rule. Values: `permit` or `deny`.

Optional:

- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `source_any` (Boolean) Any IP address to match.
- `source_exact_match` (Boolean) Exact match of the network prefixes.
- `source_network` (String) Network/netmask to match. Value: an IPv6 network, for example `2001:db8::/32`.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_access_list6.management 'MANAGEMENT6'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_access_list6.management
  id = "MANAGEMENT6"
}
```

## Related documents

- [`vyos_prefix_list6`](vyos_prefix_list6.md)
- [`vyos_route_map`](vyos_route_map.md)
