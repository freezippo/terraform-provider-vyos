---
page_title: "vyos_static_arp Resource"
subcategory: "Static routing"
description: |-
  Configures static ARP entries on one interface.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_static_arp

Configures static ARP entries on one interface.

VyOS path: `protocols static arp interface {interface}`

## Example Usage

```hcl
resource "vyos_static_arp" "lan" {
  interface = "eth1"
  addresses = {
    "10.0.0.20" = { mac = "02:00:00:00:00:20", description = "Printer" }
  }
}
```

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- The interface, with an address in the same network

## Notes

- The destroy operation also removes `protocols static`, if it has no other content.
- VyOS 2026.03 does not remove the last entries from the kernel when you destroy this resource. They stay until a reboot, or until you remove them with `ip neigh del`.

## Schema

### Required

- `addresses` (Map of Object) IP address for static ARP entry. Map key: an IPv4 address. See the [nested schema](#nested--addresses).
- `interface` (String) Interface configuration. A change replaces the resource.

<a id="nested--addresses"></a>
### Nested schema for `addresses.<key>`

Required:

- `mac` (String) Media Access Control (MAC) address. Value: a MAC address.

Optional:

- `description` (String) Description. Value: a text with a maximum of 255 characters.

## Import

The ID is the value of `interface`.

```bash
tofu import vyos_static_arp.lan 'eth1'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_static_arp.lan
  id = "eth1"
}
```
