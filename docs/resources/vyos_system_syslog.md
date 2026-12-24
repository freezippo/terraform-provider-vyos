# vyos_system_syslog

<!-- cmd/gen makes this file. Do not change it. -->

System logging.

VyOS path: `system syslog`

## Import

```bash
tofu import vyos_system_syslog.example 'system syslog'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `console_facility` | map of objects | Facility for logging. Key rule: Invalid facility type. See the section below. |
| `local_facility` | map of objects | See the section below. |
| `marker_disable` | bool | Do not write marker messages. |
| `marker_interval` | number | Time between two marker messages in seconds. VyOS default: `1200`. |
| `preserve_fqdn` | bool | Write the full domain name of the host in the messages. |
| `remote` | map of objects | See the section below. |

### `console_facility.<key>`

| Attribute | Type | Description |
|---|---|---|
| `level` | string | Logging level. Rule: Invalid loglevel. VyOS default: `err`. |

### `local_facility.<key>`

| Attribute | Type | Description |
|---|---|---|
| `level` | string | Lowest severity of the messages, for example info, err or debug. VyOS default: `err`. |

### `remote.<key>`

| Attribute | Type | Description |
|---|---|---|
| `facility` | map of objects | See the section below. |
| `format_include_timezone` | bool | Write the time zone in the messages. |
| `format_octet_counted` | bool | Send the length of each message. This lets a message contain line breaks. |
| `port` | number | Port of the server. VyOS default: `514`. |
| `protocol` | string | Protocol: udp or tcp. VyOS default: `udp`. |
| `source_address` | string | Source address of the messages. |
| `tls` | object | See the section below. |
| `vrf` | string | VRF of the connection. |

### `remote.<key>.facility.<key>`

| Attribute | Type | Description |
|---|---|---|
| `level` | string | Lowest severity of the messages, for example info, err or debug. VyOS default: `err`. |

### `remote.<key>.tls`

| Attribute | Type | Description |
|---|---|---|
| `auth_mode` | string | Authentication of the server: anon, fingerprint, certvalid or name. VyOS default: `anon`. |
| `ca_certificate` | string | Name of the PKI certificate authority. |
| `certificate` | string | Name of the PKI certificate of this router. |
| `permitted_peers` | set of string | Fingerprints or names of the permitted servers. |
