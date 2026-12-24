# vyos_monitoring_blackbox_exporter

<!-- cmd/gen makes this file. Do not change it. -->

VyOS path: `service monitoring prometheus blackbox-exporter`

## Import

```bash
tofu import vyos_monitoring_blackbox_exporter.example 'service monitoring prometheus blackbox-exporter'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `dns_modules` | map of objects | See the section below. |
| `icmp_modules` | map of objects | See the section below. |
| `listen_addresses` | set of string | Local IP addresses to listen on. |
| `port` | number | Port of the exporter. VyOS default: `9115`. |
| `vrf` | string | VRF instance name. |

### `dns_modules.<key>`

| Attribute | Type | Description |
|---|---|---|
| `ip_protocol_fallback` | bool | Permit the other IP protocol. |
| `preferred_ip_protocol` | string | Preferred IP protocol, ipv4 or ipv6. VyOS default: `ip6`. |
| `query_name` | string, required | Name to resolve. |
| `query_type` | string | DNS record type. VyOS default: `ANY`. |
| `timeout` | number | Timeout in seconds. VyOS default: `5`. |

### `icmp_modules.<key>`

| Attribute | Type | Description |
|---|---|---|
| `ip_protocol_fallback` | bool | Permit the other IP protocol. |
| `preferred_ip_protocol` | string | Preferred IP protocol, ipv4 or ipv6. VyOS default: `ip6`. |
| `timeout` | number | Timeout in seconds. VyOS default: `5`. |
