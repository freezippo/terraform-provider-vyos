---
page_title: "vyos_large_community_list Resource"
subcategory: "Routing policy"
description: |-
  Configures a list of large BGP communities (three numbers of 32 bits).
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_large_community_list

Configures a list of large BGP communities (three numbers of 32 bits). Use it in a route map.

VyOS path: `policy large-community-list {name}`

## Example Usage

```hcl
resource "vyos_large_community_list" "region" {
  name = "REGION-EU"
  rule = {
    10 = { action = "permit", regex = "65000:1:.*" }
  }
}
```

## Notes

- To change the name while a different resource uses it, set `lifecycle { create_before_destroy = true }`. OpenTofu then makes the new object first. Set it also before you remove the object together with the reference.

## Schema

### Required

- `name` (String) Add a BGP large community list entry. A change replaces the resource. Value: a name with letters, digits, `-` and `_`.

### Optional

- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `rule` (Map of Object) Rule for this BGP extended community list. Map key: 1 to 65535. See the [nested schema](#nested--rule).

<a id="nested--rule"></a>
### Nested schema for `rule.<key>`

Required:

- `action` (String) Action to take on entries matching this rule. Values: `permit` or `deny`.
- `regex` (String) Regular expression to match against a large community list.

Optional:

- `description` (String) Description. Value: a text with a maximum of 255 characters.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_large_community_list.region 'REGION-EU'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_large_community_list.region
  id = "REGION-EU"
}
```

## Related documents

- [`vyos_route_map`](vyos_route_map.md)
