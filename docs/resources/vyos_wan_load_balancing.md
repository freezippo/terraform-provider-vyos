# vyos_wan_load_balancing

<!-- cmd/gen makes this file. Do not change it. -->

Configure Wide Area Network (WAN) load-balancing.

VyOS path: `load-balancing wan`

## Import

```bash
tofu import vyos_wan_load_balancing.example 'load-balancing wan'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `disable_source_nat` | bool | Disable source NAT rules from being configured for WAN load balancing. |
| `enable_local_traffic` | bool | Enable WAN load balancing for locally sourced traffic. |
| `flush_connections` | bool | Flush connection tracking tables on connection state change. |
| `hook` | string | Script to be executed on interface status change. |
| `interface_health` | map of objects, required | Interface name. See the section below. |
| `rules` | map of objects | Rule number (1-9999). Key rule: the range 1 to 9999. See the section below. |
| `sticky_connections_inbound` | bool | Enable sticky incoming WAN connections. |

### `interface_health.<key>`

| Attribute | Type | Description |
|---|---|---|
| `failure_count` | number | Failure count. Rule: the range 1 to 10. VyOS default: `1`. |
| `nexthop` | string, required | Outbound interface nexthop address. Can be 'DHCP or IPv4 address' [REQUIRED]. Rule: the pattern ^(?:(dhcp))$ or the VyOS format ipv4-address. |
| `success_count` | number | Success count. Rule: the range 1 to 10. VyOS default: `1`. |
| `tests` | map of objects | Rule number. Key rule: the range 0 to 4294967295. See the section below. |

### `interface_health.<key>.tests.<key>`

| Attribute | Type | Description |
|---|---|---|
| `resp_time` | number | Ping response time (seconds). Rule: the range 1 to 30. VyOS default: `5`. |
| `target` | string | Health target address. Rule: the VyOS format ipv4-address. |
| `test_script` | string | Path to user-defined script. |
| `ttl_limit` | number | TTL limit (hop count). Rule: the range 1 to 254. VyOS default: `1`. |
| `type` | string | WLB test type. Rule: the pattern ^(?:(ping\|ttl\|user-defined))$. VyOS default: `ping`. |

### `rules.<key>`

| Attribute | Type | Description |
|---|---|---|
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `destination_address` | string | IP address, subnet, or range. |
| `destination_group_address_group` | string | Group of addresses. |
| `destination_group_domain_group` | string | Group of domains. |
| `destination_group_network_group` | string | Group of networks. |
| `destination_group_port_group` | string | Group of ports. |
| `destination_port` | string | Port number. |
| `exclude` | bool | Exclude packets matching this rule from WAN load balance. |
| `failover` | bool | Enable failover for packets matching this rule from WAN load balance. |
| `inbound_interface` | string | Inbound interface name (e.g., "eth0") [REQUIRED]. |
| `interfaces` | map of objects | Interface name [REQUIRED]. See the section below. |
| `limit` | object | Enable packet limit for this rule. See the section below. |
| `per_packet_balancing` | bool | Option to match traffic per-packet instead of the default, per-flow. |
| `protocol` | string | Protocol to match (protocol name, number, or "all"). VyOS default: `all`. |
| `source_address` | string | IP address, subnet, or range. |
| `source_group_address_group` | string | Group of addresses. |
| `source_group_domain_group` | string | Group of domains. |
| `source_group_network_group` | string | Group of networks. |
| `source_group_port_group` | string | Group of ports. |
| `source_port` | string | Port number. |

### `rules.<key>.interfaces.<key>`

| Attribute | Type | Description |
|---|---|---|
| `weight` | number | Load-balance weight. Rule: Weight must be between 1 and 255. VyOS default: `1`. |

### `rules.<key>.limit`

| Attribute | Type | Description |
|---|---|---|
| `burst` | number | Burst limit for matching packets. Rule: the range 0 to 4294967295. VyOS default: `5`. |
| `period` | string | Time window for rate calculation. Rule: the pattern ^(?:(hour\|minute\|second))$. VyOS default: `second`. |
| `rate` | number | Number of packets used for rate limit. Rule: the range 0 to 4294967295. VyOS default: `5`. |
| `threshold` | string | Threshold behavior for limit. Rule: the pattern ^(?:(above\|below))$. VyOS default: `below`. |
