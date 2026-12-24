---
page_title: "vyos_conntrack_sync Resource"
subcategory: "High availability"
description: |-
  Copies the connection table to a second router.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_conntrack_sync

Copies the connection table to a second router. The connections of the users continue after a change of the VRRP master.

VyOS path: `service conntrack-sync`

## Example Usage

```hcl
# The connections continue if the second router takes the VRRP addresses.
resource "vyos_vrrp_group" "lan" {
  name      = "LAN"
  interface = "eth1"
  vrid      = 10
  addresses = { "10.0.0.1/24" = {} }
}

resource "vyos_vrrp_sync_group" "main" {
  name    = "MAIN"
  members = [vyos_vrrp_group.lan.name]
}

resource "vyos_conntrack_sync" "main" {
  failover_mechanism_vrrp_sync_group = vyos_vrrp_sync_group.main.name
  interfaces                         = { eth3 = { peer = "10.0.254.2" } } # a direct link
  accept_protocols                   = ["tcp", "udp", "icmp"]
  ignore_addresses                   = ["10.0.0.1"]
}
```

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- `vyos_vrrp_sync_group`, and the interfaces with an address

## Notes

- A router has only one resource of this type.
- Use a dedicated link between the routers. The traffic has no encryption.
- Write the virtual addresses and the addresses of the routers in `ignore_addresses`.

## Schema

### Required

- `failover_mechanism_vrrp_sync_group` (String) VRRP sync group.
- `interfaces` (Map of Object) Interface to use for syncing conntrack entries. See the [nested schema](#nested--interfaces).

### Optional

- `accept_protocols` (Set of String) Protocols for which local conntrack entries will be synced. Values: `tcp`, `udp`, `icmp`, `icmp6`, `sctp` or `dccp`.
- `disable_external_cache` (Boolean) Directly injects the flow-states into the in-kernel Connection Tracking System of the backup firewall.
- `disable_syslog` (Boolean) Disable connection logging via Syslog.
- `event_listen_queue_size` (String) Queue size for local conntrack events. VyOS default: `8`.
- `expect_sync` (Set of String) Protocol for which expect entries need to be synchronized. Values: `all`, `ftp`, `sip`, `h323`, `nfs` or `sqlnet`.
- `ignore_addresses` (Set of String) IP addresses for which local conntrack entries will not be synced.
- `listen_addresses` (Set of String) Local IPv4 addresses to listen on.
- `mcast_group` (String) Multicast group to use for syncing conntrack entries. VyOS default: `225.0.0.50`.
- `startup_resync` (Boolean) Order conntrackd to request a complete conntrack table resync against the other node at startup.
- `sync_queue_size` (String) Queue size for syncing conntrack entries. VyOS default: `1`.

<a id="nested--interfaces"></a>
### Nested schema for `interfaces.<key>`

Optional:

- `peer` (String) IP address of the peer to send the UDP conntrack info too. This disable multicast.
- `port` (Number) Port number used by connection. Value: 1 to 65535.

## Import

The ID is always `service conntrack-sync`.

```bash
tofu import vyos_conntrack_sync.main 'service conntrack-sync'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_conntrack_sync.main
  id = "service conntrack-sync"
}
```

## Related documents

- [`vyos_vrrp_sync_group`](vyos_vrrp_sync_group.md)
- [`vyos_system_conntrack`](vyos_system_conntrack.md)
- [Guide: High availability](../guides/high-availability.md)
