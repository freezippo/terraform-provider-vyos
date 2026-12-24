# vyos_conntrack_sync

<!-- cmd/gen makes this file. Do not change it. -->

Connection tracking synchronization.

VyOS path: `service conntrack-sync`

## Import

```bash
tofu import vyos_conntrack_sync.example 'service conntrack-sync'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `accept_protocols` | set of string | Protocols for which local conntrack entries will be synced. Rule: Allowed protocols: tcp udp icmp or sctp. |
| `disable_external_cache` | bool | Directly injects the flow-states into the in-kernel Connection Tracking System of the backup firewall. |
| `disable_syslog` | bool | Disable connection logging via Syslog. |
| `event_listen_queue_size` | string | Queue size for local conntrack events. VyOS default: `8`. |
| `expect_sync` | set of string | Protocol for which expect entries need to be synchronized. Rule: Invalid protocol. |
| `failover_mechanism_vrrp_sync_group` | string, required | VRRP sync group. |
| `ignore_addresses` | set of string | IP addresses for which local conntrack entries will not be synced. |
| `interfaces` | map of objects, required | Interface to use for syncing conntrack entries. See the section below. |
| `listen_addresses` | set of string | Local IPv4 addresses to listen on. |
| `mcast_group` | string | Multicast group to use for syncing conntrack entries. VyOS default: `225.0.0.50`. |
| `startup_resync` | bool | Order conntrackd to request a complete conntrack table resync against the other node at startup. |
| `sync_queue_size` | string | Queue size for syncing conntrack entries. VyOS default: `1`. |

### `interfaces.<key>`

| Attribute | Type | Description |
|---|---|---|
| `peer` | string | IP address of the peer to send the UDP conntrack info too. This disable multicast. |
| `port` | number | Port number used by connection. Rule: Port number must be in range 1 to 65535. |
