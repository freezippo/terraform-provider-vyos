---
page_title: "vyos_access_list Resource"
subcategory: "Routing policy"
description: |-
  Configures a numbered IPv4 access list to filter routes.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_access_list

Configures a numbered IPv4 access list to filter routes. It does not filter the traffic, use the firewall for that.

VyOS path: `policy access-list {number}`

## Example Usage

```hcl
resource "vyos_access_list" "management" {
  number      = 10
  description = "Management networks"
  rule = {
    10 = { action = "permit", source_network = "10.0.0.0", source_inverse_mask = "0.0.0.255" }
    20 = { action = "deny", source_any = true }
  }
}
```

## Notes

- The mask is an inverse mask. For example, `0.0.0.255` is a `/24` network.
- The numbers 1 to 99 and 1300 to 1999 are standard lists, which examine only the source. The numbers 100 to 199 and 2000 to 2699 are extended lists.
- To change the name while a different resource uses it, set `lifecycle { create_before_destroy = true }`. OpenTofu then makes the new object first. Set it also before you remove the object together with the reference.

## Schema

### Required

- `number` (String) IP access-list filter. A change replaces the resource.

### Optional

- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `rule` (Map of Object) Rule for this access-list. Map key: 1 to 65535. See the [nested schema](#nested--rule).

<a id="nested--rule"></a>
### Nested schema for `rule.<key>`

Required:

- `action` (String) Action to take on entries matching this rule. Values: `permit` or `deny`.

Optional:

- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `destination_any` (Boolean) Any IP address to match.
- `destination_host` (String) Single host IP address to match. Value: an IPv4 address.
- `destination_inverse_mask` (String) Network/netmask to match (requires network be defined). Value: an IPv4 address.
- `destination_network` (String) Network/netmask to match (requires inverse-mask be defined). Value: an IPv4 address.
- `source_any` (Boolean) Any IP address to match.
- `source_host` (String) Single host IP address to match. Value: an IPv4 address.
- `source_inverse_mask` (String) Network/netmask to match (requires network be defined). Value: an IPv4 address.
- `source_network` (String) Network/netmask to match (requires inverse-mask be defined). Value: an IPv4 address.

## Import

The ID is the value of `number`.

```bash
tofu import vyos_access_list.management '10'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_access_list.management
  id = "10"
}
```

## Related documents

- [`vyos_prefix_list`](vyos_prefix_list.md)
- [`vyos_route_map`](vyos_route_map.md)
