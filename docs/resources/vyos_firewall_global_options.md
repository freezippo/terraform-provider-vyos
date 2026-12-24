# vyos_firewall_global_options

<!-- cmd/gen makes this file. Do not change it. -->

Global Options.

VyOS path: `firewall global-options`

## Import

```bash
tofu import vyos_firewall_global_options.example 'firewall global-options'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `all_ping` | string | Policy for handling of all IPv4 ICMP echo requests. Rule: the pattern ^(?:(enable\|disable))$. VyOS default: `enable`. |
| `apply_to_bridged_traffic_accept_invalid_ethernet_type` | set of string | Ethernet types of invalid packets that a bridge accepts. |
| `apply_to_bridged_traffic_ipv4` | bool | Use the IPv4 firewall rules also for bridged traffic. |
| `apply_to_bridged_traffic_ipv6` | bool | Use the IPv6 firewall rules also for bridged traffic. |
| `broadcast_ping` | string | Policy for handling broadcast IPv4 ICMP echo and timestamp requests. Rule: the pattern ^(?:(enable\|disable))$. VyOS default: `disable`. |
| `directed_broadcast` | string | Policy for handling IPv4 directed broadcast forwarding on all interfaces. Rule: the pattern ^(?:(enable\|disable))$. VyOS default: `enable`. |
| `geoip_maxmind_account_id` | string | MaxMind account. |
| `geoip_maxmind_license_key` | string, sensitive | MaxMind license key. |
| `geoip_maxmind_lite` | bool | Use the free MaxMind database. |
| `geoip_provider` | string | Source of the GeoIP database. VyOS default: `db-ip`. |
| `ip_src_route` | string | Policy for handling IPv4 packets with source route option. Rule: the pattern ^(?:(enable\|disable))$. VyOS default: `disable`. |
| `ipv6_receive_redirects` | string | Policy for handling received ICMPv6 redirect messages. Rule: the pattern ^(?:(enable\|disable))$. VyOS default: `disable`. |
| `ipv6_source_validation` | string | Policy for IPv6 source validation by reversed path, as specified in RFC3704. Rule: the pattern ^(?:(strict\|loose\|disable))$. VyOS default: `disable`. |
| `ipv6_src_route` | string | Policy for handling IPv6 packets with routing extension header. Rule: the pattern ^(?:(enable\|disable))$. VyOS default: `disable`. |
| `log_martians` | string | Policy for logging IPv4 packets with invalid addresses. Rule: the pattern ^(?:(enable\|disable))$. VyOS default: `enable`. |
| `receive_redirects` | string | Policy for handling received IPv4 ICMP redirect messages. Rule: the pattern ^(?:(enable\|disable))$. VyOS default: `disable`. |
| `resolver_cache` | bool | Retains last successful value if domain resolution fails. |
| `resolver_interval` | number | Domain resolver update interval. Rule: the range 10 to 3600. VyOS default: `300`. |
| `send_redirects` | string | Policy for sending IPv4 ICMP redirect messages. Rule: the pattern ^(?:(enable\|disable))$. VyOS default: `enable`. |
| `source_validation` | string | Policy for IPv4 source validation by reversed path, as specified in RFC3704. Rule: the pattern ^(?:(strict\|loose\|disable))$. VyOS default: `disable`. |
| `state_policy_established_action` | string | Action for packets. Rule: the pattern ^(?:(accept\|drop\|reject))$. |
| `state_policy_established_log` | bool | Log packets hitting this rule. |
| `state_policy_established_log_level` | string | Set log-level. Log must be enable. Rule: the pattern ^(?:(emerg\|alert\|crit\|err\|warn\|notice\|info\|debug))$. |
| `state_policy_invalid_action` | string | Action for packets. Rule: the pattern ^(?:(accept\|drop\|reject))$. |
| `state_policy_invalid_log` | bool | Log packets hitting this rule. |
| `state_policy_invalid_log_level` | string | Set log-level. Log must be enable. Rule: the pattern ^(?:(emerg\|alert\|crit\|err\|warn\|notice\|info\|debug))$. |
| `state_policy_related_action` | string | Action for packets. Rule: the pattern ^(?:(accept\|drop\|reject))$. |
| `state_policy_related_log` | bool | Log packets hitting this rule. |
| `state_policy_related_log_level` | string | Set log-level. Log must be enable. Rule: the pattern ^(?:(emerg\|alert\|crit\|err\|warn\|notice\|info\|debug))$. |
| `syn_cookies` | string | Policy for using TCP SYN cookies with IPv4. Rule: the pattern ^(?:(enable\|disable))$. VyOS default: `enable`. |
| `timeout_icmp` | number | ICMP timeout in seconds. Rule: the range 1 to 21474836. VyOS default: `30`. |
| `timeout_other` | number | Generic connection timeout in seconds. Rule: the range 1 to 21474836. VyOS default: `600`. |
| `timeout_tcp_close` | number | TCP CLOSE timeout in seconds. Rule: the range 1 to 21474836. VyOS default: `10`. |
| `timeout_tcp_close_wait` | number | TCP CLOSE-WAIT timeout in seconds. Rule: the range 1 to 21474836. VyOS default: `60`. |
| `timeout_tcp_established` | number | TCP ESTABLISHED timeout in seconds. Rule: the range 1 to 21474836. VyOS default: `432000`. |
| `timeout_tcp_fin_wait` | number | TCP FIN-WAIT timeout in seconds. Rule: the range 1 to 21474836. VyOS default: `120`. |
| `timeout_tcp_last_ack` | number | TCP LAST-ACK timeout in seconds. Rule: the range 1 to 21474836. VyOS default: `30`. |
| `timeout_tcp_syn_recv` | number | TCP SYN-RECEIVED timeout in seconds. Rule: the range 1 to 21474836. VyOS default: `60`. |
| `timeout_tcp_syn_sent` | number | TCP SYN-SENT timeout in seconds. Rule: the range 1 to 21474836. VyOS default: `120`. |
| `timeout_tcp_time_wait` | number | TCP TIME-WAIT timeout in seconds. Rule: the range 1 to 21474836. VyOS default: `120`. |
| `timeout_udp_other` | number | UDP generic timeout in seconds. Rule: the range 1 to 21474836. VyOS default: `30`. |
| `timeout_udp_stream` | number | UDP stream timeout in seconds. Rule: the range 1 to 21474836. VyOS default: `180`. |
| `twa_hazards_protection` | string | RFC1337 TCP TIME-WAIT assasination hazards protection. Rule: the pattern ^(?:(enable\|disable))$. VyOS default: `disable`. |
