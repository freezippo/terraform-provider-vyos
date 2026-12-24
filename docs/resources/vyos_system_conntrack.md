# vyos_system_conntrack

<!-- cmd/gen makes this file. Do not change it. -->

Connection Tracking Engine Options.

VyOS path: `system conntrack`

## Import

```bash
tofu import vyos_system_conntrack.example 'system conntrack'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `expect_table_size` | number | Size of connection tracking expect table. Rule: the range 1 to 50000000. VyOS default: `2048`. |
| `flow_accounting` | bool | Enable connection tracking flow accounting. |
| `hash_size` | number | Hash size for connection tracking table. Rule: the range 1 to 50000000. VyOS default: `65536`. |
| `ignore_ipv4_rules` | map of objects | Rule number. Key rule: Ignore rule number must be between 1 and 999999. See the section below. |
| `ignore_ipv6_rules` | map of objects | Rule number. Key rule: Ignore rule number must be between 1 and 999999. See the section below. |
| `log_event_destroy_icmp` | bool | Log the deletion of ICMP connections. |
| `log_event_destroy_other` | bool | Log the deletion of other connections. |
| `log_event_destroy_tcp` | bool | Log the deletion of TCP connections. |
| `log_event_destroy_udp` | bool | Log the deletion of UDP connections. |
| `log_event_new_icmp` | bool | Log the creation of ICMP connections. |
| `log_event_new_other` | bool | Log the creation of other connections. |
| `log_event_new_tcp` | bool | Log the creation of TCP connections. |
| `log_event_new_udp` | bool | Log the creation of UDP connections. |
| `log_event_update_icmp` | bool | Log the update of ICMP connections. |
| `log_event_update_other` | bool | Log the update of other connections. |
| `log_event_update_tcp` | bool | Log the update of TCP connections. |
| `log_event_update_udp` | bool | Log the update of UDP connections. |
| `log_level` | string | Log level: info or debug. |
| `log_queue_size` | number | Size of the internal message queue. |
| `log_timestamp` | bool | Add timestamps to the logged connections. |
| `modules_ftp` | bool | FTP connection tracking. |
| `modules_h323` | bool | H.323 connection tracking. |
| `modules_nfs` | bool | NFS connection tracking. |
| `modules_pptp` | bool | PPTP connection tracking. |
| `modules_rtsp` | bool | RTSP connection tracking. |
| `modules_sip` | bool | SIP connection tracking. |
| `modules_sqlnet` | bool | SQLnet connection tracking. |
| `modules_tftp` | bool | TFTP connection tracking. |
| `table_size` | number | Size of connection tracking table. Rule: the range 1 to 50000000. VyOS default: `262144`. |
| `tcp_half_open_connections` | number | Maximum number of TCP half-open connections. Rule: the range 1 to 2147483647. VyOS default: `512`. |
| `tcp_loose` | string | Policy to track previously established connections. Rule: the pattern ^(?:(enable\|disable))$. VyOS default: `enable`. |
| `tcp_max_retrans` | number | Maximum number of packets that can be retransmitted without received an ACK. Rule: the range 1 to 255. VyOS default: `3`. |
| `timeout_ipv4_rules` | map of objects | Rule number. Key rule: Timeout rule number must be between 1 and 999999. See the section below. |
| `timeout_ipv6_rules` | map of objects | Rule number. Key rule: Timeout rule number must be between 1 and 999999. See the section below. |

### `ignore_ipv4_rules.<key>`

| Attribute | Type | Description |
|---|---|---|
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `destination_address` | string | IP address, subnet, or range. |
| `destination_group_address_group` | string | Group of addresses. |
| `destination_group_domain_group` | string | Group of domains. |
| `destination_group_network_group` | string | Group of networks. |
| `destination_group_port_group` | string | Group of ports. |
| `destination_port` | string | Port number. |
| `inbound_interface` | string | Interface to ignore connections tracking on. |
| `protocol` | string | Protocol. |
| `source_address` | string | IP address, subnet, or range. |
| `source_group_address_group` | string | Group of addresses. |
| `source_group_domain_group` | string | Group of domains. |
| `source_group_network_group` | string | Group of networks. |
| `source_group_port_group` | string | Group of ports. |
| `source_port` | string | Port number. |
| `tcp_flags_ack` | bool | Acknowledge flag. |
| `tcp_flags_cwr` | bool | Congestion Window Reduced flag. |
| `tcp_flags_ecn` | bool | Explicit Congestion Notification flag. |
| `tcp_flags_fin` | bool | Finish flag. |
| `tcp_flags_not_ack` | bool | Acknowledge flag. |
| `tcp_flags_not_cwr` | bool | Congestion Window Reduced flag. |
| `tcp_flags_not_ecn` | bool | Explicit Congestion Notification flag. |
| `tcp_flags_not_fin` | bool | Finish flag. |
| `tcp_flags_not_psh` | bool | Push flag. |
| `tcp_flags_not_rst` | bool | Reset flag. |
| `tcp_flags_not_syn` | bool | Synchronise flag. |
| `tcp_flags_not_urg` | bool | Urgent flag. |
| `tcp_flags_psh` | bool | Push flag. |
| `tcp_flags_rst` | bool | Reset flag. |
| `tcp_flags_syn` | bool | Synchronise flag. |
| `tcp_flags_urg` | bool | Urgent flag. |

### `ignore_ipv6_rules.<key>`

| Attribute | Type | Description |
|---|---|---|
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `destination_address` | string | IP address, subnet, or range. |
| `destination_group_address_group` | string | Group of addresses. |
| `destination_group_network_group` | string | Group of networks. |
| `destination_port` | string | Port number. |
| `inbound_interface` | string | Interface to ignore connections tracking on. |
| `protocol` | string | Protocol. |
| `source_address` | string | IP address, subnet, or range. |
| `source_group_address_group` | string | Group of addresses. |
| `source_group_network_group` | string | Group of networks. |
| `source_port` | string | Port number. |
| `tcp_flags_ack` | bool | Acknowledge flag. |
| `tcp_flags_cwr` | bool | Congestion Window Reduced flag. |
| `tcp_flags_ecn` | bool | Explicit Congestion Notification flag. |
| `tcp_flags_fin` | bool | Finish flag. |
| `tcp_flags_not_ack` | bool | Acknowledge flag. |
| `tcp_flags_not_cwr` | bool | Congestion Window Reduced flag. |
| `tcp_flags_not_ecn` | bool | Explicit Congestion Notification flag. |
| `tcp_flags_not_fin` | bool | Finish flag. |
| `tcp_flags_not_psh` | bool | Push flag. |
| `tcp_flags_not_rst` | bool | Reset flag. |
| `tcp_flags_not_syn` | bool | Synchronise flag. |
| `tcp_flags_not_urg` | bool | Urgent flag. |
| `tcp_flags_psh` | bool | Push flag. |
| `tcp_flags_rst` | bool | Reset flag. |
| `tcp_flags_syn` | bool | Synchronise flag. |
| `tcp_flags_urg` | bool | Urgent flag. |

### `timeout_ipv4_rules.<key>`

| Attribute | Type | Description |
|---|---|---|
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `destination_address` | string | IP address, subnet, or range. |
| `destination_port` | string | Port number. |
| `inbound_interface` | string | Interface to apply custom connection timers on. |
| `protocol_tcp_close` | number | TCP CLOSE timeout in seconds. Rule: the range 1 to 21474836. |
| `protocol_tcp_close_wait` | number | TCP CLOSE-WAIT timeout in seconds. Rule: the range 1 to 21474836. |
| `protocol_tcp_established` | number | TCP ESTABLISHED timeout in seconds. Rule: the range 1 to 21474836. |
| `protocol_tcp_fin_wait` | number | TCP FIN-WAIT timeout in seconds. Rule: the range 1 to 21474836. |
| `protocol_tcp_last_ack` | number | TCP LAST-ACK timeout in seconds. Rule: the range 1 to 21474836. |
| `protocol_tcp_syn_recv` | number | TCP SYN-RECEIVED timeout in seconds. Rule: the range 1 to 21474836. |
| `protocol_tcp_syn_sent` | number | TCP SYN-SENT timeout in seconds. Rule: the range 1 to 21474836. |
| `protocol_tcp_time_wait` | number | TCP TIME-WAIT timeout in seconds. Rule: the range 1 to 21474836. |
| `protocol_udp_replied` | number | Timeout for UDP connection seen in both directions. Rule: the range 1 to 21474836. |
| `protocol_udp_unreplied` | number | Timeout for unreplied UDP. Rule: the range 1 to 21474836. |
| `source_address` | string | IP address, subnet, or range. |
| `source_port` | string | Port number. |

### `timeout_ipv6_rules.<key>`

| Attribute | Type | Description |
|---|---|---|
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `destination_address` | string | IP address, subnet, or range. |
| `destination_port` | string | Port number. |
| `inbound_interface` | string | Interface to apply custom connection timers on. |
| `protocol_tcp_close` | number | TCP CLOSE timeout in seconds. Rule: the range 1 to 21474836. |
| `protocol_tcp_close_wait` | number | TCP CLOSE-WAIT timeout in seconds. Rule: the range 1 to 21474836. |
| `protocol_tcp_established` | number | TCP ESTABLISHED timeout in seconds. Rule: the range 1 to 21474836. |
| `protocol_tcp_fin_wait` | number | TCP FIN-WAIT timeout in seconds. Rule: the range 1 to 21474836. |
| `protocol_tcp_last_ack` | number | TCP LAST-ACK timeout in seconds. Rule: the range 1 to 21474836. |
| `protocol_tcp_syn_recv` | number | TCP SYN-RECEIVED timeout in seconds. Rule: the range 1 to 21474836. |
| `protocol_tcp_syn_sent` | number | TCP SYN-SENT timeout in seconds. Rule: the range 1 to 21474836. |
| `protocol_tcp_time_wait` | number | TCP TIME-WAIT timeout in seconds. Rule: the range 1 to 21474836. |
| `protocol_udp_replied` | number | Timeout for UDP connection seen in both directions. Rule: the range 1 to 21474836. |
| `protocol_udp_unreplied` | number | Timeout for unreplied UDP. Rule: the range 1 to 21474836. |
| `source_address` | string | IP address, subnet, or range. |
| `source_port` | string | Port number. |
