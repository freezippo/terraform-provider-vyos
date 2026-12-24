---
page_title: "vyos_rpki Resource"
subcategory: "Dynamic routing"
description: |-
  Connects the router to RPKI validators.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_rpki

Connects the router to RPKI validators. A route map can then reject BGP routes with an incorrect origin.

VyOS path: `protocols rpki`

## Example Usage

```hcl
# Two RPKI validators. Use match_rpki in a route map to reject incorrect routes.
resource "vyos_rpki" "main" {
  cache = {
    "10.0.0.30" = { port = 3323, preference = 1 }
    "10.0.0.31" = { port = 3323, preference = 2 }
  }
  polling_period = 300
}

resource "vyos_route_map" "import" {
  name = "IMPORT"
  rule = {
    10 = { action = "deny", match_rpki = "invalid" }
    20 = { action = "permit" }
  }
}
```

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- `vyos_pki_openssh`, if you use SSH

## Notes

- A router has only one resource of this type.
- RPKI alone does not reject routes. Use `match_rpki` in a `vyos_route_map`, and use the route map in the BGP neighbor.

## Schema

### Required

- `cache` (Map of Object) RPKI cache server address. Map key: an IP address or a domain name. See the [nested schema](#nested--cache).

### Optional

- `expire_interval` (Number) Interval to wait before expiring the cache. Value: 600 to 172800. VyOS default: `7200`.
- `polling_period` (Number) Cache polling interval. Value: 1 to 86400. VyOS default: `300`.
- `retry_interval` (Number) Retry interval to connect to the cache server. Value: 1 to 7200. VyOS default: `600`.

<a id="nested--cache"></a>
### Nested schema for `cache.<key>`

Required:

- `port` (Number) Port number used by connection. Value: 1 to 65535.
- `preference` (Number) Preference of the cache server. Value: 1 to 255.

Optional:

- `source_address` (String) IPv4 address used to initiate connection.
- `ssh_key` (String) OpenSSH key in PKI configuration.
- `ssh_username` (String) Username used for authentication. Value: a text with a maximum of 128 ASCII characters.

## Import

The ID is always `protocols rpki`.

```bash
tofu import vyos_rpki.main 'protocols rpki'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_rpki.main
  id = "protocols rpki"
}
```

## Related documents

- [`vyos_route_map`](vyos_route_map.md)
- [`vyos_pki_openssh`](vyos_pki_openssh.md)
- [Guide: BGP with two providers](../guides/bgp-edge.md)
