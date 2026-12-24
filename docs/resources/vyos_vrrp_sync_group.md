---
page_title: "vyos_vrrp_sync_group Resource"
subcategory: "High availability"
description: |-
  Joins VRRP groups.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_vrrp_sync_group

Joins VRRP groups. If one group changes to backup, all groups change, thus one router has all addresses.

VyOS path: `high-availability vrrp sync-group {name}`

## Example Usage

```hcl
# If one group changes to backup, the other group also changes.
resource "vyos_vrrp_group" "wan" {
  name      = "WAN"
  interface = "eth0"
  vrid      = 20
  priority  = 200
  addresses = { "203.0.113.2/24" = {} }
}

resource "vyos_vrrp_group" "lan" {
  name      = "LAN"
  interface = "eth1"
  vrid      = 10
  priority  = 200
  addresses = { "10.0.0.1/24" = {} }
}

resource "vyos_vrrp_sync_group" "main" {
  name    = "MAIN"
  members = [vyos_vrrp_group.wan.name, vyos_vrrp_group.lan.name]
}
```

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- The VRRP groups

## Notes

- Put the health check in the sync group. VyOS rejects a sync group if one of its members has a health check of its own.

## Schema

### Required

- `members` (Set of String) Sync group member.
- `name` (String) VRRP sync group. A change replaces the resource.

### Optional

- `health_check_failure_count` (String) Health check failure count required for transition to fault. VyOS default: `3`.
- `health_check_interval` (String) Health check execution interval in seconds. VyOS default: `60`.
- `health_check_ping` (String) ICMP ping health check. Value: an IP address.
- `health_check_script` (String) Health check script file.
- `transition_script_backup` (String) Script to run on VRRP state transition to backup.
- `transition_script_fault` (String) Script to run on VRRP state transition to fault.
- `transition_script_master` (String) Script to run on VRRP state transition to master.
- `transition_script_stop` (String) Script to run on VRRP state transition to stop.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_vrrp_sync_group.main 'MAIN'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_vrrp_sync_group.main
  id = "MAIN"
}
```

## Related documents

- [`vyos_vrrp_group`](vyos_vrrp_group.md)
- [`vyos_conntrack_sync`](vyos_conntrack_sync.md)
- [Guide: High availability](../guides/high-availability.md)
