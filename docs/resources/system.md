---
page_title: "vyos_system Resource"
subcategory: "System"
description: |-
  Configures the host name, the domain, the DNS servers of the router itself, the time zone and static host names.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_system

Configures the host name, the domain, the DNS servers of the router itself, the time zone and static host names.

VyOS path: `system`

## Example Usage

```hcl
resource "vyos_system" "main" {
  host_name     = "router1"
  domain_name   = "example.com"
  domain_search = ["example.com", "lab.example.com"]
  name_servers  = ["10.0.0.53", "9.9.9.9"]
  time_zone     = "Europe/Berlin"

  static_host_mapping = {
    "nas.example.com" = { addresses = ["10.0.0.40"], aliases = ["nas"] }
  }
}
```

## Notes

- This resource manages only the attributes below. It ignores all other nodes of the path. The destroy operation removes only these attributes.
- A router has only one resource of this type.
- A new VyOS installation contains a host name. Import this resource first.

## Schema

### Required

- `host_name` (String) System host name (default: vyos). Value: a host name with letters, digits, `-` and `.`.

### Optional

- `domain_name` (String) System domain name. Value: a domain name.
- `domain_search` (List of String) Domain Name Server (DNS) domain completion order. Value: a domain name.
- `name_servers` (List of String) System Domain Name Servers (DNS).
- `static_host_mapping` (Map of Object) Host name for static address mapping. Map key: a host name with letters, digits, `-` and `.`. See the [nested schema](#nested--static_host_mapping).
- `time_zone` (String) Local time zone (default UTC).

<a id="nested--static_host_mapping"></a>
### Nested schema for `static_host_mapping.<key>`

Required:

- `addresses` (Set of String) IP Address. Value: an IP address.

Optional:

- `aliases` (Set of String) Alias for this address. Value: a text with a maximum of 63 characters.

## Import

The ID is always `system`.

```bash
tofu import vyos_system.main 'system'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_system.main
  id = "system"
}
```

## Related documents

- [`vyos_ntp`](ntp.md)
- [`vyos_dns_forwarding`](dns_forwarding.md)
- Data source [`vyos_system_info`](../data-sources/system_info.md)
- [Guide: Import an existing router](../guides/import-existing-router.md)
