---
page_title: "vyos_system_conntrack Resource"
subcategory: "System"
description: |-
  Configures connection tracking, for example the size of the table, the timeouts and the modules for FTP or SIP.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_system_conntrack

Configures connection tracking, for example the size of the table, the timeouts and the modules for FTP or SIP.

VyOS path: `system conntrack`

> **Warning:** OpenTofu ignores an unknown attribute name in a rule. A condition with an incorrect name has no effect, and the rule can then match too much traffic. Examine the plan.

## Example Usage

```hcl
resource "vyos_system_conntrack" "main" {
  table_size                = 524288
  hash_size                 = 65536
  modules_ftp               = true
  tcp_half_open_connections = 1024

  timeout_ipv4_rules = {
    10 = { destination_address = "10.0.0.80", protocol_tcp_established = 3600 }
  }
}
```

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- The firewall groups that a rule uses

## Notes

- A router has only one resource of this type.

## Schema

### Optional

- `expect_table_size` (Number) Size of connection tracking expect table. Value: 1 to 50000000. VyOS default: `2048`.
- `flow_accounting` (Boolean) Enable connection tracking flow accounting.
- `hash_size` (Number) Hash size for connection tracking table. Value: 1 to 50000000. VyOS default: `65536`.
- `ignore_ipv4_rules` (Map of Object) Rule number. Map key: 1 to 999999. See the [nested schema](#nested--ignore_ipv4_rules).
- `ignore_ipv6_rules` (Map of Object) Rule number. Map key: 1 to 999999. See the [nested schema](#nested--ignore_ipv6_rules).
- `log_event_destroy_icmp` (Boolean) Log the deletion of ICMP connections.
- `log_event_destroy_other` (Boolean) Log the deletion of other connections.
- `log_event_destroy_tcp` (Boolean) Log the deletion of TCP connections.
- `log_event_destroy_udp` (Boolean) Log the deletion of UDP connections.
- `log_event_new_icmp` (Boolean) Log the creation of ICMP connections.
- `log_event_new_other` (Boolean) Log the creation of other connections.
- `log_event_new_tcp` (Boolean) Log the creation of TCP connections.
- `log_event_new_udp` (Boolean) Log the creation of UDP connections.
- `log_event_update_icmp` (Boolean) Log the update of ICMP connections.
- `log_event_update_other` (Boolean) Log the update of other connections.
- `log_event_update_tcp` (Boolean) Log the update of TCP connections.
- `log_event_update_udp` (Boolean) Log the update of UDP connections.
- `log_level` (String) Log level: info or debug.
- `log_queue_size` (Number) Size of the internal message queue.
- `log_timestamp` (Boolean) Add timestamps to the logged connections.
- `modules_ftp` (Boolean) FTP connection tracking.
- `modules_h323` (Boolean) H.323 connection tracking.
- `modules_nfs` (Boolean) NFS connection tracking.
- `modules_pptp` (Boolean) PPTP connection tracking.
- `modules_rtsp` (Boolean) RTSP connection tracking.
- `modules_sip` (Boolean) SIP connection tracking.
- `modules_sqlnet` (Boolean) SQLnet connection tracking.
- `modules_tftp` (Boolean) TFTP connection tracking.
- `table_size` (Number) Size of connection tracking table. Value: 1 to 50000000. VyOS default: `262144`.
- `tcp_half_open_connections` (Number) Maximum number of TCP half-open connections. Value: 1 to 2147483647. VyOS default: `512`.
- `tcp_loose` (String) Policy to track previously established connections. Values: `enable` or `disable`. VyOS default: `enable`.
- `tcp_max_retrans` (Number) Maximum number of packets that can be retransmitted without received an ACK. Value: 1 to 255. VyOS default: `3`.
- `timeout_ipv4_rules` (Map of Object) Rule number. Map key: 1 to 999999. See the [nested schema](#nested--timeout_ipv4_rules).
- `timeout_ipv6_rules` (Map of Object) Rule number. Map key: 1 to 999999. See the [nested schema](#nested--timeout_ipv6_rules).

<a id="nested--ignore_ipv4_rules"></a>
### Nested schema for `ignore_ipv4_rules.<key>`

Optional:

- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `destination_address` (String) IP address, subnet, or range.
- `destination_group_address_group` (String) Group of addresses.
- `destination_group_domain_group` (String) Group of domains.
- `destination_group_network_group` (String) Group of networks.
- `destination_group_port_group` (String) Group of ports.
- `destination_port` (String) Port number.
- `inbound_interface` (String) Interface to ignore connections tracking on.
- `protocol` (String) Protocol.
- `source_address` (String) IP address, subnet, or range.
- `source_group_address_group` (String) Group of addresses.
- `source_group_domain_group` (String) Group of domains.
- `source_group_network_group` (String) Group of networks.
- `source_group_port_group` (String) Group of ports.
- `source_port` (String) Port number.
- `tcp_flags_ack` (Boolean) Acknowledge flag.
- `tcp_flags_cwr` (Boolean) Congestion Window Reduced flag.
- `tcp_flags_ecn` (Boolean) Explicit Congestion Notification flag.
- `tcp_flags_fin` (Boolean) Finish flag.
- `tcp_flags_not_ack` (Boolean) Acknowledge flag.
- `tcp_flags_not_cwr` (Boolean) Congestion Window Reduced flag.
- `tcp_flags_not_ecn` (Boolean) Explicit Congestion Notification flag.
- `tcp_flags_not_fin` (Boolean) Finish flag.
- `tcp_flags_not_psh` (Boolean) Push flag.
- `tcp_flags_not_rst` (Boolean) Reset flag.
- `tcp_flags_not_syn` (Boolean) Synchronise flag.
- `tcp_flags_not_urg` (Boolean) Urgent flag.
- `tcp_flags_psh` (Boolean) Push flag.
- `tcp_flags_rst` (Boolean) Reset flag.
- `tcp_flags_syn` (Boolean) Synchronise flag.
- `tcp_flags_urg` (Boolean) Urgent flag.

<a id="nested--ignore_ipv6_rules"></a>
### Nested schema for `ignore_ipv6_rules.<key>`

Optional:

- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `destination_address` (String) IP address, subnet, or range.
- `destination_group_address_group` (String) Group of addresses.
- `destination_group_network_group` (String) Group of networks.
- `destination_port` (String) Port number.
- `inbound_interface` (String) Interface to ignore connections tracking on.
- `protocol` (String) Protocol.
- `source_address` (String) IP address, subnet, or range.
- `source_group_address_group` (String) Group of addresses.
- `source_group_network_group` (String) Group of networks.
- `source_port` (String) Port number.
- `tcp_flags_ack` (Boolean) Acknowledge flag.
- `tcp_flags_cwr` (Boolean) Congestion Window Reduced flag.
- `tcp_flags_ecn` (Boolean) Explicit Congestion Notification flag.
- `tcp_flags_fin` (Boolean) Finish flag.
- `tcp_flags_not_ack` (Boolean) Acknowledge flag.
- `tcp_flags_not_cwr` (Boolean) Congestion Window Reduced flag.
- `tcp_flags_not_ecn` (Boolean) Explicit Congestion Notification flag.
- `tcp_flags_not_fin` (Boolean) Finish flag.
- `tcp_flags_not_psh` (Boolean) Push flag.
- `tcp_flags_not_rst` (Boolean) Reset flag.
- `tcp_flags_not_syn` (Boolean) Synchronise flag.
- `tcp_flags_not_urg` (Boolean) Urgent flag.
- `tcp_flags_psh` (Boolean) Push flag.
- `tcp_flags_rst` (Boolean) Reset flag.
- `tcp_flags_syn` (Boolean) Synchronise flag.
- `tcp_flags_urg` (Boolean) Urgent flag.

<a id="nested--timeout_ipv4_rules"></a>
### Nested schema for `timeout_ipv4_rules.<key>`

Optional:

- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `destination_address` (String) IP address, subnet, or range.
- `destination_port` (String) Port number.
- `inbound_interface` (String) Interface to apply custom connection timers on.
- `protocol_tcp_close` (Number) TCP CLOSE timeout in seconds. Value: 1 to 21474836.
- `protocol_tcp_close_wait` (Number) TCP CLOSE-WAIT timeout in seconds. Value: 1 to 21474836.
- `protocol_tcp_established` (Number) TCP ESTABLISHED timeout in seconds. Value: 1 to 21474836.
- `protocol_tcp_fin_wait` (Number) TCP FIN-WAIT timeout in seconds. Value: 1 to 21474836.
- `protocol_tcp_last_ack` (Number) TCP LAST-ACK timeout in seconds. Value: 1 to 21474836.
- `protocol_tcp_syn_recv` (Number) TCP SYN-RECEIVED timeout in seconds. Value: 1 to 21474836.
- `protocol_tcp_syn_sent` (Number) TCP SYN-SENT timeout in seconds. Value: 1 to 21474836.
- `protocol_tcp_time_wait` (Number) TCP TIME-WAIT timeout in seconds. Value: 1 to 21474836.
- `protocol_udp_replied` (Number) Timeout for UDP connection seen in both directions. Value: 1 to 21474836.
- `protocol_udp_unreplied` (Number) Timeout for unreplied UDP. Value: 1 to 21474836.
- `source_address` (String) IP address, subnet, or range.
- `source_port` (String) Port number.

<a id="nested--timeout_ipv6_rules"></a>
### Nested schema for `timeout_ipv6_rules.<key>`

Optional:

- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `destination_address` (String) IP address, subnet, or range.
- `destination_port` (String) Port number.
- `inbound_interface` (String) Interface to apply custom connection timers on.
- `protocol_tcp_close` (Number) TCP CLOSE timeout in seconds. Value: 1 to 21474836.
- `protocol_tcp_close_wait` (Number) TCP CLOSE-WAIT timeout in seconds. Value: 1 to 21474836.
- `protocol_tcp_established` (Number) TCP ESTABLISHED timeout in seconds. Value: 1 to 21474836.
- `protocol_tcp_fin_wait` (Number) TCP FIN-WAIT timeout in seconds. Value: 1 to 21474836.
- `protocol_tcp_last_ack` (Number) TCP LAST-ACK timeout in seconds. Value: 1 to 21474836.
- `protocol_tcp_syn_recv` (Number) TCP SYN-RECEIVED timeout in seconds. Value: 1 to 21474836.
- `protocol_tcp_syn_sent` (Number) TCP SYN-SENT timeout in seconds. Value: 1 to 21474836.
- `protocol_tcp_time_wait` (Number) TCP TIME-WAIT timeout in seconds. Value: 1 to 21474836.
- `protocol_udp_replied` (Number) Timeout for UDP connection seen in both directions. Value: 1 to 21474836.
- `protocol_udp_unreplied` (Number) Timeout for unreplied UDP. Value: 1 to 21474836.
- `source_address` (String) IP address, subnet, or range.
- `source_port` (String) Port number.

## Import

The ID is always `system conntrack`.

```bash
tofu import vyos_system_conntrack.main 'system conntrack'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_system_conntrack.main
  id = "system conntrack"
}
```

## Related documents

- [`vyos_firewall_global_options`](vyos_firewall_global_options.md)
- [`vyos_conntrack_sync`](vyos_conntrack_sync.md)
