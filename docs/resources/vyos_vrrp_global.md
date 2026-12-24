---
page_title: "vyos_vrrp_global Resource"
subcategory: "High availability"
description: |-
  Configures the general parameters of VRRP, for example the version, the start delay and gratuitous ARP.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_vrrp_global

Configures the general parameters of VRRP, for example the version, the start delay and gratuitous ARP.

VyOS path: `high-availability`

> **Warning:** With `disable = true`, all VRRP groups and virtual servers stop. The destroy operation starts them again, and the router can then take the virtual addresses.

## Example Usage

```hcl
resource "vyos_vrrp_global" "main" {
  vrrp_global_parameters_version             = 3
  vrrp_global_parameters_startup_delay       = 30
  vrrp_global_parameters_garp_master_delay   = 5
  vrrp_global_parameters_garp_master_refresh = 60
}
```

## Notes

- This resource manages only the attributes below. It ignores all other nodes of the path. The destroy operation removes only these attributes.
- A router has only one resource of this type.

## Schema

### Optional

- `disable` (Boolean) Disable instance.
- `vrrp_global_parameters_garp_interval` (String) Interval between Gratuitous ARP. VyOS default: `0`.
- `vrrp_global_parameters_garp_master_delay` (Number) Delay for second set of gratuitous ARPs after transition to master. Value: 1 to 1000. VyOS default: `5`.
- `vrrp_global_parameters_garp_master_refresh` (Number) Minimum time interval for refreshing gratuitous ARPs while beeing master. Value: 1 to 255. VyOS default: `5`.
- `vrrp_global_parameters_garp_master_refresh_repeat` (Number) Number of gratuitous ARP messages to send at a time while beeing master. Value: 1 to 255. VyOS default: `1`.
- `vrrp_global_parameters_garp_master_repeat` (Number) Number of gratuitous ARP messages to send at a time after transition to master. Value: 1 to 255. VyOS default: `5`.
- `vrrp_global_parameters_startup_delay` (Number) Time VRRP startup process (in seconds). Value: 1 to 600.
- `vrrp_global_parameters_version` (Number) Default VRRP version to use, IPv6 always uses VRRP version 3. Value: 2 to 3.
- `vrrp_snmp` (Boolean) Enable SNMP.

## Import

The ID is always `high-availability`.

```bash
tofu import vyos_vrrp_global.main 'high-availability'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_vrrp_global.main
  id = "high-availability"
}
```

## Related documents

- [`vyos_vrrp_group`](vyos_vrrp_group.md)
- [`vyos_virtual_server`](vyos_virtual_server.md)
