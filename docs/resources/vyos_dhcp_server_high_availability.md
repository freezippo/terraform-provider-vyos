---
page_title: "vyos_dhcp_server_high_availability Resource"
subcategory: "Services"
description: |-
  Connects the DHCP servers of two routers.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_dhcp_server_high_availability

Connects the DHCP servers of two routers. If one router stops, the other router continues to give addresses.

VyOS path: `service dhcp-server high-availability`

## Example Usage

```hcl
# Router 1. On router 2, exchange the addresses and set status = "secondary".
resource "vyos_dhcp_server_network" "lan" {
  name = "LAN"
  subnet = {
    "10.0.0.0/24" = {
      subnet_id             = 1
      option_default_router = "10.0.0.1"
      range                 = { main = { start = "10.0.0.100", stop = "10.0.0.199" } }
    }
  }
}

resource "vyos_dhcp_server_high_availability" "main" {
  name           = "LAN-HA"
  status         = "primary"
  mode           = "active-passive"
  source_address = "10.0.0.2"
  remote         = "10.0.0.3"
  depends_on     = [vyos_dhcp_server_network.lan]
}
```

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- `vyos_dhcp_server_network`, the interface with `source_address`, and the PKI resources, if you set `certificate` and `ca_certificate`

## Notes

- A router has only one resource of this type.
- The two routers must have the same networks and ranges, the same `name` and the same `mode`. One is `primary`, the other is `secondary`.

## Schema

### Required

- `name` (String) Peer name used to identify connection. Value: a name with letters, digits, `-`, `_`, `.` and `+`.
- `remote` (String) IPv4 remote address used for connection.
- `source_address` (String) IPv4 source address used to initiate connection.
- `status` (String) High availability hierarchy. Values: `primary` or `secondary`.

### Optional

- `ca_certificate` (String) Certificate Authority in PKI configuration.
- `certificate` (String) Certificate in PKI configuration.
- `mode` (String) Configure high availability mode. Values: `active-active` or `active-passive`. VyOS default: `active-active`.

## Import

The ID is always `service dhcp-server high-availability`.

```bash
tofu import vyos_dhcp_server_high_availability.main 'service dhcp-server high-availability'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_dhcp_server_high_availability.main
  id = "service dhcp-server high-availability"
}
```

## Related documents

- [`vyos_dhcp_server_network`](vyos_dhcp_server_network.md)
- [`vyos_vrrp_group`](vyos_vrrp_group.md)
- [Guide: High availability](../guides/high-availability.md)
