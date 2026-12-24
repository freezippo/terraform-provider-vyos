---
page_title: "vyos_vrrp_group Resource"
subcategory: "High availability"
description: |-
  Configures one VRRP group.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_vrrp_group

Configures one VRRP group. Two routers share an address, and the router with the highest priority has it. If this router stops, the other router takes the address.

VyOS path: `high-availability vrrp group {name}`

## Example Usage

```hcl
# Router 1. On router 2, use the same vrid and addresses, but a lower priority.
resource "vyos_vrrp_group" "lan" {
  name              = "LAN"
  interface         = "eth1"
  vrid              = 10
  priority          = 200
  addresses         = { "10.0.0.1/24" = {} }
  peer_addresses    = ["10.0.0.3"]
  track_interfaces  = ["eth0"]
  health_check_ping = "203.0.113.1"
}
```

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- The interface, with an address of its own

## Notes

- The destroy operation also removes `high-availability`, if it has no other content.
- The two routers must have the same `vrid` and the same `addresses`. The `vrid` must be different for each group in the same network.
- By default, a router with a higher priority takes the address back when it returns. To prevent this, set `no_preempt = true`.
- To remove a group that is a member of a sync group, set `lifecycle { create_before_destroy = true }` in the group and apply, before the removal. As an alternative, change `members` first and remove the group in a second apply.
- `create_before_destroy` cannot change the name of a group, because VyOS rejects two groups with the same VRID on one interface. Remove the old group first.

## Schema

### Required

- `addresses` (Map of Object) Virtual IP address. Map key: an address with a prefix length, for example `192.0.2.1/24` or an IP address. See the [nested schema](#nested--addresses).
- `interface` (String) Interface to use.
- `name` (String) VRRP group. A change replaces the resource.
- `vrid` (Number) Virtual router identifier. Value: 1 to 255.

### Optional

- `advertise_interval` (Number) Advertise interval. Value: 1 to 255. VyOS default: `1`.
- `authentication_password` (String, Sensitive) VRRP password. Value: a text with a maximum of 8 characters.
- `authentication_type` (String) Authentication type. Values: `plaintext-password` or `ah`.
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `disable` (Boolean) Disable instance.
- `excluded_addresses` (Map of Object) Virtual address (If you need additional IPv4 and IPv6 in same group). Map key: an address with a prefix length, for example `192.0.2.1/24` or an IP address. See the [nested schema](#nested--excluded_addresses).
- `garp_interval` (String) Interval between Gratuitous ARP. VyOS default: `0`.
- `garp_master_delay` (Number) Delay for second set of gratuitous ARPs after transition to master. Value: 1 to 1000. VyOS default: `5`.
- `garp_master_refresh` (Number) Minimum time interval for refreshing gratuitous ARPs while beeing master. Value: 1 to 255. VyOS default: `5`.
- `garp_master_refresh_repeat` (Number) Number of gratuitous ARP messages to send at a time while beeing master. Value: 1 to 255. VyOS default: `1`.
- `garp_master_repeat` (Number) Number of gratuitous ARP messages to send at a time after transition to master. Value: 1 to 255. VyOS default: `5`.
- `health_check_failure_count` (String) Health check failure count required for transition to fault. VyOS default: `3`.
- `health_check_interval` (String) Health check execution interval in seconds. VyOS default: `60`.
- `health_check_ping` (String) ICMP ping health check. Value: an IP address.
- `health_check_script` (String) Health check script file.
- `hello_source_address` (String) VRRP hello source address. Value: an IP address.
- `no_preempt` (Boolean) Disable master preemption.
- `peer_addresses` (Set of String) Unicast VRRP peer address. Value: an IP address.
- `preempt_delay` (Number) Preempt delay (in seconds). Value: 0 to 1000. VyOS default: `0`.
- `priority` (Number) Router priority. Value: 1 to 255. VyOS default: `100`.
- `rfc3768_compatibility` (Boolean) Use VRRP virtual MAC address as per RFC3768.
- `track_exclude_vrrp_interface` (Boolean) Disable track state of main interface.
- `track_interfaces` (Set of String) Interface name state check.
- `transition_script_backup` (String) Script to run on VRRP state transition to backup.
- `transition_script_fault` (String) Script to run on VRRP state transition to fault.
- `transition_script_master` (String) Script to run on VRRP state transition to master.
- `transition_script_stop` (String) Script to run on VRRP state transition to stop.

<a id="nested--addresses"></a>
### Nested schema for `addresses.<key>`

Optional:

- `interface` (String) Interface to use.

<a id="nested--excluded_addresses"></a>
### Nested schema for `excluded_addresses.<key>`

Optional:

- `interface` (String) Interface to use.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_vrrp_group.lan 'LAN'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_vrrp_group.lan
  id = "LAN"
}
```

## Related documents

- [`vyos_vrrp_sync_group`](vyos_vrrp_sync_group.md)
- [`vyos_vrrp_global`](vyos_vrrp_global.md)
- [`vyos_conntrack_sync`](vyos_conntrack_sync.md)
- [Guide: High availability](../guides/high-availability.md)
