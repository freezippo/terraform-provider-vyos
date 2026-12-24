# vyos_monitoring_telegraf

<!-- cmd/gen makes this file. Do not change it. -->

Telegraf metric collector.

VyOS path: `service monitoring telegraf`

## Import

```bash
tofu import vyos_monitoring_telegraf.example 'service monitoring telegraf'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `influxdb` | object | Output plugin InfluxDB. See the section below. |
| `prometheus_client` | object | Output plugin Prometheus client. See the section below. |
| `sources` | set of string | Source parameters for monitoring. Rule: the pattern ^(?:(all\|hardware-utilization\|logs\|network\|system\|telegraf))$. VyOS default: `all`. |
| `vrf` | string | VRF instance name. Rule: VRF instance name must be 15 characters or less and can not be named as regular network interfaces. A name must starts from a letter. |

### `influxdb`

| Attribute | Type | Description |
|---|---|---|
| `authentication_organization` | string, required | Authentication organization for InfluxDB v2. Rule: Organization name must be alphanumeric and can contain hyphens, underscores and at symbol. |
| `authentication_token` | string, required, sensitive | Authentication token for InfluxDB v2. Rule: Token must be 88 characters long and must contain only [a-zA-Z0-9-_] and '==' characters. |
| `bucket` | string | Remote bucket. VyOS default: `main`. |
| `port` | number | Port number used by connection. Rule: Port number must be in range 1 to 65535. VyOS default: `8086`. |
| `url` | string, required | Remote URL. |

### `prometheus_client`

| Attribute | Type | Description |
|---|---|---|
| `allow_from` | set of string | Networks allowed to query this server. Rule: the VyOS format ip-prefix. |
| `authentication_password` | string, sensitive | Authentication password. |
| `authentication_username` | string | Authentication username. |
| `listen_address` | string | Local IP addresses to listen on. |
| `metric_version` | number | Metric version control mapping from Telegraf to Prometheus format. Rule: the range 1 to 2. VyOS default: `2`. |
| `port` | number | Port number used by connection. Rule: Port number must be in range 1 to 65535. VyOS default: `9273`. |
