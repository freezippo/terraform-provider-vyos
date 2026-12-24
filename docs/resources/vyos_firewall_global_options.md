---
page_title: "vyos_firewall_global_options Resource"
subcategory: "Firewall"
description: |-
  Configures the options for the full firewall, for example the state policy, ICMP redirects and the timeouts of connections.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_firewall_global_options

Configures the options for the full firewall, for example the state policy, ICMP redirects and the timeouts of connections.

VyOS path: `firewall global-options`

> **Warning:** VyOS applies `state_policy_*_action` before the rules of each chain. An action `drop` or `reject` for established connections stops the access to the router.

## Example Usage

```hcl
resource "vyos_firewall_global_options" "main" {
  all_ping                        = "enable"
  broadcast_ping                  = "disable"
  receive_redirects               = "disable"
  send_redirects                  = "disable"
  source_validation               = "loose"
  syn_cookies                     = "enable"
  state_policy_established_action = "accept"
  state_policy_related_action     = "accept"
  state_policy_invalid_action     = "drop"
}
```

## Notes

- A router has only one resource of this type.

## Schema

### Optional

- `all_ping` (String) Policy for handling of all IPv4 ICMP echo requests. Values: `enable` or `disable`. VyOS default: `enable`.
- `apply_to_bridged_traffic_accept_invalid_ethernet_type` (Set of String) Ethernet types of invalid packets that a bridge accepts.
- `apply_to_bridged_traffic_ipv4` (Boolean) Use the IPv4 firewall rules also for bridged traffic.
- `apply_to_bridged_traffic_ipv6` (Boolean) Use the IPv6 firewall rules also for bridged traffic.
- `broadcast_ping` (String) Policy for handling broadcast IPv4 ICMP echo and timestamp requests. Values: `enable` or `disable`. VyOS default: `disable`.
- `directed_broadcast` (String) Policy for handling IPv4 directed broadcast forwarding on all interfaces. Values: `enable` or `disable`. VyOS default: `enable`.
- `geoip_maxmind_account_id` (String) MaxMind account.
- `geoip_maxmind_license_key` (String, Sensitive) MaxMind license key.
- `geoip_maxmind_lite` (Boolean) Use the free MaxMind database.
- `geoip_provider` (String) Source of the GeoIP database. VyOS default: `db-ip`.
- `ip_src_route` (String) Policy for handling IPv4 packets with source route option. Values: `enable` or `disable`. VyOS default: `disable`.
- `ipv6_receive_redirects` (String) Policy for handling received ICMPv6 redirect messages. Values: `enable` or `disable`. VyOS default: `disable`.
- `ipv6_source_validation` (String) Policy for IPv6 source validation by reversed path, as specified in RFC3704. Values: `strict`, `loose` or `disable`. VyOS default: `disable`.
- `ipv6_src_route` (String) Policy for handling IPv6 packets with routing extension header. Values: `enable` or `disable`. VyOS default: `disable`.
- `log_martians` (String) Policy for logging IPv4 packets with invalid addresses. Values: `enable` or `disable`. VyOS default: `enable`.
- `receive_redirects` (String) Policy for handling received IPv4 ICMP redirect messages. Values: `enable` or `disable`. VyOS default: `disable`.
- `resolver_cache` (Boolean) Retains last successful value if domain resolution fails.
- `resolver_interval` (Number) Domain resolver update interval. Value: 10 to 3600. VyOS default: `300`.
- `send_redirects` (String) Policy for sending IPv4 ICMP redirect messages. Values: `enable` or `disable`. VyOS default: `enable`.
- `source_validation` (String) Policy for IPv4 source validation by reversed path, as specified in RFC3704. Values: `strict`, `loose` or `disable`. VyOS default: `disable`.
- `state_policy_established_action` (String) Action for packets. Values: `accept`, `drop` or `reject`.
- `state_policy_established_log` (Boolean) Log packets hitting this rule.
- `state_policy_established_log_level` (String) Set log-level. Log must be enable. Values: `emerg`, `alert`, `crit`, `err`, `warn`, `notice`, `info` or `debug`.
- `state_policy_invalid_action` (String) Action for packets. Values: `accept`, `drop` or `reject`.
- `state_policy_invalid_log` (Boolean) Log packets hitting this rule.
- `state_policy_invalid_log_level` (String) Set log-level. Log must be enable. Values: `emerg`, `alert`, `crit`, `err`, `warn`, `notice`, `info` or `debug`.
- `state_policy_related_action` (String) Action for packets. Values: `accept`, `drop` or `reject`.
- `state_policy_related_log` (Boolean) Log packets hitting this rule.
- `state_policy_related_log_level` (String) Set log-level. Log must be enable. Values: `emerg`, `alert`, `crit`, `err`, `warn`, `notice`, `info` or `debug`.
- `syn_cookies` (String) Policy for using TCP SYN cookies with IPv4. Values: `enable` or `disable`. VyOS default: `enable`.
- `timeout_icmp` (Number) ICMP timeout in seconds. Value: 1 to 21474836. VyOS default: `30`.
- `timeout_other` (Number) Generic connection timeout in seconds. Value: 1 to 21474836. VyOS default: `600`.
- `timeout_tcp_close` (Number) TCP CLOSE timeout in seconds. Value: 1 to 21474836. VyOS default: `10`.
- `timeout_tcp_close_wait` (Number) TCP CLOSE-WAIT timeout in seconds. Value: 1 to 21474836. VyOS default: `60`.
- `timeout_tcp_established` (Number) TCP ESTABLISHED timeout in seconds. Value: 1 to 21474836. VyOS default: `432000`.
- `timeout_tcp_fin_wait` (Number) TCP FIN-WAIT timeout in seconds. Value: 1 to 21474836. VyOS default: `120`.
- `timeout_tcp_last_ack` (Number) TCP LAST-ACK timeout in seconds. Value: 1 to 21474836. VyOS default: `30`.
- `timeout_tcp_syn_recv` (Number) TCP SYN-RECEIVED timeout in seconds. Value: 1 to 21474836. VyOS default: `60`.
- `timeout_tcp_syn_sent` (Number) TCP SYN-SENT timeout in seconds. Value: 1 to 21474836. VyOS default: `120`.
- `timeout_tcp_time_wait` (Number) TCP TIME-WAIT timeout in seconds. Value: 1 to 21474836. VyOS default: `120`.
- `timeout_udp_other` (Number) UDP generic timeout in seconds. Value: 1 to 21474836. VyOS default: `30`.
- `timeout_udp_stream` (Number) UDP stream timeout in seconds. Value: 1 to 21474836. VyOS default: `180`.
- `twa_hazards_protection` (String) RFC1337 TCP TIME-WAIT assasination hazards protection. Values: `enable` or `disable`. VyOS default: `disable`.

## Import

The ID is always `firewall global-options`.

```bash
tofu import vyos_firewall_global_options.main 'firewall global-options'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_firewall_global_options.main
  id = "firewall global-options"
}
```

## Related documents

- [`vyos_firewall_ipv4_input`](vyos_firewall_ipv4_input.md)
- [`vyos_system_conntrack`](vyos_system_conntrack.md)
